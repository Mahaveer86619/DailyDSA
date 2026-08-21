package coach

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// GeminiProvider is a Provider backed by Google's Gemini API
// (generateContent) — BYOK, one HTTP call per Complete, no SDK dependency.
// See internal/config for how the API key/model are resolved.
type GeminiProvider struct {
	apiKey string
	model  string
	client *http.Client
}

var _ Provider = (*GeminiProvider)(nil)

// NewGeminiProvider builds a GeminiProvider from cfg; model defaults to a
// fast, cheap Gemini model if cfg.Model is empty.
func NewGeminiProvider(cfg Config) *GeminiProvider {
	model := cfg.Model
	if model == "" {
		model = "gemini-3.7-flash"
	}
	return &GeminiProvider{
		apiKey: cfg.APIKey,
		model:  model,
		client: &http.Client{Timeout: 45 * time.Second},
	}
}

func (p *GeminiProvider) Name() string { return "gemini" }

type geminiRequest struct {
	Contents []geminiContent `json:"contents"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiResponse struct {
	Candidates []struct {
		Content geminiContent `json:"content"`
	} `json:"candidates"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Complete sends systemAndUserPrompt as a single user turn. Gemini follows
// embedded instructions well enough that Provider's one-string interface
// doesn't need a dedicated system-instruction field for this first pass.
func (p *GeminiProvider) Complete(ctx context.Context, systemAndUserPrompt string) (string, error) {
	if p.apiKey == "" {
		return "", fmt.Errorf("coach: gemini: no API key configured (set GEMINI_API_KEY)")
	}

	body, err := json.Marshal(geminiRequest{
		Contents: []geminiContent{{Parts: []geminiPart{{Text: systemAndUserPrompt}}}},
	})
	if err != nil {
		return "", fmt.Errorf("coach: gemini: encode request: %w", err)
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", p.model, p.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("coach: gemini: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("coach: gemini: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("coach: gemini: read response: %w", err)
	}

	var parsed geminiResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", fmt.Errorf("coach: gemini: decode response (status %s): %w", resp.Status, err)
	}
	if parsed.Error != nil {
		return "", fmt.Errorf("coach: gemini: %s", parsed.Error.Message)
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("coach: gemini: empty response (status %s)", resp.Status)
	}
	return parsed.Candidates[0].Content.Parts[0].Text, nil
}
