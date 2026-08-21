// Package coach implements the AI hint system: a strict nudge-ladder coach
// that is never allowed to hand over solution code or state the approach
// outright, only steer the user toward reasoning it out themselves. BYOK —
// the user supplies their own provider key (internal/coach/provider.go).
package coach

import (
	"context"

	"dailydsa/internal/attempt"
)

// Context is everything the Coach is allowed to see when producing a nudge:
// the problem statement, the user's current code, the nudge level being
// requested, and relevant history for personalization ("you hit this same
// wall in sliding-window problems twice this month").
type Context struct {
	StatementMD   string
	UserCode      string
	Level         attempt.NudgeLevel
	RecentHistory []HistoryNote
}

// HistoryNote is one piece of personalization context pulled from past
// attempts — deliberately small and pre-summarized rather than raw attempt
// rows, so prompt construction doesn't leak unrelated solution code.
type HistoryNote struct {
	Topic string
	Note  string // e.g. "hit this wall in sliding-window problems twice this month"
}

// Coach produces one nudge for a given Context. Implementations must enforce
// the system prompt's no-solution rule regardless of provider — see prompt.go.
type Coach interface {
	Nudge(ctx context.Context, c Context) (string, error)
}
