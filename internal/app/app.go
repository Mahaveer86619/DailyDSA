// Package app wires the domain packages (problem, attempt, coach, execution,
// mode) into one runnable application: opens the local DB, constructs the
// repositories/services, and hands the result to the TUI or a CLI command.
// It is intentionally the only package allowed to import "everything" —
// domain packages never import app.
package app

import (
	"context"
	"database/sql"
	"fmt"

	"dailydsa/internal/attempt"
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
