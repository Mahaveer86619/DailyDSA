// Package app wires the domain packages (problem, attempt, coach, execution,
// mode) into one runnable application: opens the local DB, constructs the
// repositories/services, and hands the result to the TUI or a CLI command.
// It is intentionally the only package allowed to import "everything" —
// domain packages never import app.
package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"dailydsa/internal/attempt"
	"dailydsa/internal/coach"
	"dailydsa/internal/config"
	"dailydsa/internal/execution"
	"dailydsa/internal/language"
	"dailydsa/internal/mode"
	"dailydsa/internal/problem"
	"dailydsa/internal/settings"
	"dailydsa/internal/storage"
	"dailydsa/internal/storage/repository"
)

// Config is the app's runtime configuration (paths, BYOK provider settings).
// Loaded from a local config file/env, never committed.
type Config struct {
	DBPath string

	// ScratchDir holds the Solve Pane's per-(problem, language) working
	// files (see editor.go) — defaults to "data/scratch" when empty.
	ScratchDir string

	// ConfigDir is where a local .env is looked up for BYOK provider keys
	// (see internal/config) — defaults to "." (the process's working
	// directory, i.e. the repo root for `make run`/`go run ./cmd/dailydsa`).
	ConfigDir string
}

// App holds the constructed services for one run of the program.
type App struct {
	Config Config
	DB     *sql.DB

	Problems problem.Repository
	Attempts attempt.Service
	Settings settings.Repository

	// Languages is every language name a user can pick as a preference
	// (internal/language.Names); only Go has a real, non-stub
	// implementation behind it so far — see internal/language/registry.go.
	Languages language.Registry

	// Execution is the sandboxed runner RunSubmission dispatches into. Left
	// nil until internal/execution grows a concrete implementation (it
	// currently ships interfaces only — see its package doc); RunSubmission
	// degrades to ErrExecutionNotImplemented rather than every caller
	// needing its own nil-check.
	Execution execution.Runner

	// AI is the BYOK provider behind Coach nudges and the Dojo course
	// planner (see dojo.go). nil when no provider key is configured —
	// callers degrade to ErrAIProviderNotConfigured rather than crashing.
	AI coach.Provider
}

// New opens the database, runs migrations, and wires up services. Callers
// (cmd/dailydsa, tests) must call Close when done.
func New(ctx context.Context, cfg Config) (*App, error) {
	db, err := storage.Open(ctx, cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("app: open storage: %w", err)
	}

	problems := repository.NewProblemStore(db)
	attemptRepo := repository.NewAttemptStore(db)
	settingsStore := repository.NewSettingsStore(db)

	configDir := cfg.ConfigDir
	if configDir == "" {
		configDir = "."
	}
	aiCfg := config.Load(configDir)

	var provider coach.Provider
	if aiCfg.APIKey != "" {
		provider = coach.NewGeminiProvider(coach.Config{
			Provider: aiCfg.Provider,
			APIKey:   aiCfg.APIKey,
			Model:    aiCfg.Model,
		})
	}

	return &App{
		Config:    cfg,
		DB:        db,
		Problems:  problems,
		Attempts:  attempt.NewService(attemptRepo),
		Settings:  settingsStore,
		Languages: language.Default(),
		AI:        provider,
	}, nil
}

func (a *App) Close() error {
	return a.DB.Close()
}

// ErrExecutionNotImplemented is what RunSubmission returns while
// internal/execution has no concrete Runner wired in (see New / the
// Execution field). Surfaced as a normal error rather than a panic so the
// TUI's run-trigger can show it as a plain status line.
var ErrExecutionNotImplemented = errors.New("app: execution sandbox not implemented yet")

// ErrAIProviderNotConfigured is returned by anything that needs a.AI (the
// Dojo course planner today; Coach nudges once those are wired) when no
// BYOK provider key is set — see internal/config / .env.example.
var ErrAIProviderNotConfigured = errors.New("app: no AI provider configured (set GEMINI_API_KEY)")

// RunSubmission is the single call site the "run" trigger dispatches into,
// no matter which mode is active — a mode's Policy only changes what test
// coverage/limits get used (via policy.Coverage), never whether or when a
// run happens. That decision belongs entirely to the caller: internal/tui
// only invokes this from a tea.Cmd, on an explicit keybinding, so it never
// runs eagerly and never blocks the UI goroutine.
func (a *App) RunSubmission(ctx context.Context, p *problem.Problem, policy mode.Policy, languageName, source string) ([]execution.RunResult, error) {
	if a.Execution == nil {
		return nil, ErrExecutionNotImplemented
	}
	lang, ok := a.Languages.Get(languageName)
	if !ok {
		return nil, fmt.Errorf("app: unknown language %q", languageName)
	}
	if !language.Implemented(languageName) {
		return nil, fmt.Errorf("app: %s: not implemented yet", languageName)
	}
	// Real wiring once a Runner exists: build an execution.Generator from
	// policy.Coverage (+ the problem's Constraints) and p's Contract, hand
	// both to lang.Harness, then run it. Left as the seam for that.
	_ = p
	_ = lang
	return a.Execution.RunAll(ctx, source, nil)
}
