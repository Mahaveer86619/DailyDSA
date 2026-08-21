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
	"dailydsa/internal/execution"
	"dailydsa/internal/mode"
	"dailydsa/internal/problem"
	"dailydsa/internal/storage"
	"dailydsa/internal/storage/repository"
)

// Config is the app's runtime configuration (paths, BYOK provider settings).
// Loaded from a local config file/env, never committed.
type Config struct {
	DBPath string
}

// App holds the constructed services for one run of the program.
type App struct {
	Config Config
	DB     *sql.DB

	Problems problem.Repository
	Attempts attempt.Service

	// Execution is the sandboxed runner RunSubmission dispatches into. Left
	// nil until internal/execution grows a concrete implementation (it
	// currently ships interfaces only — see its package doc); RunSubmission
	// degrades to ErrExecutionNotImplemented rather than every caller
	// needing its own nil-check.
	Execution execution.Runner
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

	return &App{
		Config:   cfg,
		DB:       db,
		Problems: problems,
		Attempts: attempt.NewService(attemptRepo),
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

// RunSubmission is the single call site the "run" trigger dispatches into,
// no matter which mode is active — a mode's Policy only changes what test
// coverage/limits get used (via policy.Coverage), never whether or when a
// run happens. That decision belongs entirely to the caller: internal/tui
// only invokes this from a tea.Cmd, on an explicit keybinding, so it never
// runs eagerly and never blocks the UI goroutine.
func (a *App) RunSubmission(ctx context.Context, p *problem.Problem, policy mode.Policy, language, source string) ([]execution.RunResult, error) {
	if a.Execution == nil {
		return nil, ErrExecutionNotImplemented
	}
	// Real wiring once a Runner exists: build a execution.Generator from
	// policy.Coverage (+ the problem's Constraints) and p's Contract for
	// language, then run it. Left as the seam for that.
	_ = p
	_ = language
	return a.Execution.RunAll(ctx, source, nil)
}
