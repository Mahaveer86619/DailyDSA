// Package config resolves BYOK provider settings (API keys, model choice)
// from the process environment, optionally topped up from a local `.env`
// file — never from committed config, per DailyDSA.md's "BYOK & Privacy"
// section. This is deliberately separate from internal/settings, which
// persists ordinary app state (language preference, the active Dojo plan)
// in the SQLite `settings` table: a secret has no business sitting next to
// state a user might reasonably back up, sync, or paste into a bug report.
package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// AI is the resolved BYOK AI provider configuration. Empty APIKey means no
// provider is configured — callers (internal/app) surface that as a plain
// "set GEMINI_API_KEY" error rather than crashing.
type AI struct {
	Provider string // "gemini" for now — one BYOK provider to start
	APIKey   string
	Model    string
}

// Load resolves AI from the process environment, after loading any `.env`
// file directly under dir into the environment for variables not already
// set — real environment variables always win over the file, same
// precedence most `.env` tooling uses.
func Load(dir string) AI {
	loadDotEnv(filepath.Join(dir, ".env"))
	return AI{
		Provider: envOr("DAILYDSA_AI_PROVIDER", "gemini"),
		APIKey:   os.Getenv("GEMINI_API_KEY"),
		Model:    envOr("DAILYDSA_AI_MODEL", "gemini-2.0-flash"),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// loadDotEnv is a minimal KEY=VALUE parser — no quoting/escaping/export
// support, just enough for a local secrets file. Missing file is not an
// error; a malformed line is skipped rather than failing the whole load.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key == "" {
			continue
		}
		if _, already := os.LookupEnv(key); !already {
			os.Setenv(key, value)
		}
	}
}
