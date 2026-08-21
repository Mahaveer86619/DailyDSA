package coach

import "context"

// Provider is a thin BYOK LLM client boundary — one implementation per API
// (Anthropic, OpenAI, ...). Coach implementations call Complete with the
// prompt built by Build; DailyDSA never bills or proxies usage, the user's
// own key/config picks the Provider at startup.
type Provider interface {
	Name() string
	Complete(ctx context.Context, systemAndUserPrompt string) (string, error)
}

// Config is the user-supplied provider selection, read from local config
// (never committed, never synced) — see internal/app.
type Config struct {
	Provider string // "anthropic" | "openai" | ...
	APIKey   string
	Model    string
}
