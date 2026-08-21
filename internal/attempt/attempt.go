// Package attempt models one solve session against a Problem: the submitted
// code, which mode it ran under, hints taken, per-test-case results, and the
// empirical complexity readout. This is the "history log" — the ground
// truth behind the Grind Grid and Milestones.
package attempt

import "time"

// ComplexityClass is a coarse asymptotic bucket, fit empirically by running
// the submission across an input-size ramp (see internal/execution).
type ComplexityClass string

const (
	ClassO1      ComplexityClass = "O(1)"
	ClassOLogN   ComplexityClass = "O(log n)"
	ClassON      ComplexityClass = "O(n)"
	ClassONLogN  ComplexityClass = "O(n log n)"
	ClassON2     ComplexityClass = "O(n^2)"
	ClassON3     ComplexityClass = "O(n^3)"
	ClassO2N     ComplexityClass = "O(2^n)"
	ClassUnknown ComplexityClass = "unknown" // e.g. n bounded too small to fit meaningfully
)

// ComplexityReadout is the fitted growth curve vs. the problem's known-best
// tier, e.g. "yours O(n^2) time / O(1) space, best known O(n) time / O(n) space".
type ComplexityReadout struct {
	TimeClass      ComplexityClass
	SpaceClass     ComplexityClass
	Confidence     float64 // 0..1, fit quality against the ramp
	BestKnownTime  ComplexityClass
	BestKnownSpace ComplexityClass
}

// NudgeLevel is the Coach's 4-rung hint ladder (see internal/coach).
type NudgeLevel int

const (
	NudgeClarifying    NudgeLevel = 1 // question about the problem itself
	NudgeCategory      NudgeLevel = 2 // nudge toward data structure/category
	NudgeApproachShape NudgeLevel = 3 // pseudocode-level nudge
	NudgeNearAnswer    NudgeLevel = 4 // heavily obfuscated, last resort
)

// HintEvent is one Coach interaction during an attempt, timestamped so hint
// depth is part of the history, not just a count.
type HintEvent struct {
	ID        int64
	AttemptID int64
	Level     NudgeLevel
	Prompt    string // what the user asked / the trigger
	Response  string // the Coach's nudge text
	CreatedAt time.Time
}

// TestCaseResult is one generated test case's outcome for an attempt.
type TestCaseResult struct {
	ID         int64
	AttemptID  int64
	TestIndex  int
	Input      string // serialized input
	Expected   string
	Actual     string
	Passed     bool
	DurationMs float64
}

// Attempt is one solve session: a Problem, a Mode, a language, and the
// outcome. CleanSolve is true only when Passed and no hints were used —
// this is what Arena Mode's history log distinguishes from a hinted solve.
type Attempt struct {
	ID          int64
	ProblemID   int64
	Mode        string // "Blitz" | "Arena" | "Refine" | "Dojo"
	Language    string
	Code        string
	StartedAt   time.Time
	FinishedAt  time.Time
	DurationSec int
	Passed      bool
	CleanSolve  bool
	Hints       []HintEvent
	TestResults []TestCaseResult
	Complexity  ComplexityReadout
	CreatedAt   time.Time
}
