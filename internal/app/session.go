package app

import (
	"context"
	"time"

	"dailydsa/internal/mode"
	"dailydsa/internal/problem"
)

// Session is one practice sitting: a mode plus the sequence of problems
// attempted within it. Distinct from attempt.Attempt (one problem's solve)
// the way a chess session is distinct from one game.
type Session struct {
	ID        int64
	Mode      mode.Policy
	StartedAt time.Time
	EndedAt   time.Time
}

// StartSession begins a new session under the given mode name ("Arena",
// "Blitz", "Refine", "Dojo").
func (a *App) StartSession(ctx context.Context, modeName string) (*Session, error) {
	policy, ok := mode.Get(modeName)
	if !ok {
		policy = mode.Arena() // default to the closest-to-interview-conditions mode
	}
	// Persisting sessions to the `sessions` table is a small follow-up once
	// the TUI actually drives one; for now this returns an in-memory handle
	// callers can attach attempts to via App.Attempts.
	return &Session{Mode: policy, StartedAt: time.Now().UTC()}, nil
}

// NextProblem is the "assisted order" entry point: pick one problem to work
// on next. This is a placeholder — real weighting (Skill Map progress plus
// a spaced-repetition-style pull toward stale topics, see
// problem.Selector) lands once attempt history exists to weigh against; for
// now it just returns the first fetched, unattempted-feeling problem.
func (a *App) NextProblem(ctx context.Context) (*problem.Problem, error) {
	list, err := a.Problems.List(ctx, problem.Filter{FetchedOnly: true, Limit: 1})
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, nil
	}
	return list[0], nil
}
