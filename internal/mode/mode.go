// Package mode implements the four practice modes (Arena, Blitz, Refine,
// Dojo). Each Mode is a policy bundle — timer behavior, hint cost/visibility,
// test coverage — not its own execution engine; internal/execution and
// internal/coach stay mode-agnostic and just take these policies as input.
package mode

import "time"

// Timer describes how the chess-clock-styled timer behaves for a mode.
type Timer struct {
	Enabled  bool
	CountsUp bool          // Dojo/Refine: count up or hidden, not down
	Duration time.Duration // 0 when uncapped
}

// HintPolicy controls how nudges are costed/flagged for a mode.
type HintPolicy struct {
	Cheap      bool // Blitz: hints are cheap, not a clean-solve concern
	FlagIfUsed bool // Arena: every hint used is flagged in the history log
	MaxLevel   int  // highest NudgeLevel available before an explicit override
}

// TestCoverage controls how wide the generated test suite is for a mode.
type TestCoverage struct {
	IncludeEdgeCases  bool
	IncludeStressSize bool // large-n ramp cases, not just examples
}

// Policy is the full bundle a Mode contributes to a Session.
type Policy struct {
	Name     string
	Timer    Timer
	Hints    HintPolicy
	Coverage TestCoverage
}

// Mode names, used as internal/attempt.Attempt.Mode values.
const (
	NameArena  = "Arena"
	NameBlitz  = "Blitz"
	NameRefine = "Refine"
	NameDojo   = "Dojo"
)

// Get returns the Policy for a mode name.
func Get(name string) (Policy, bool) {
	switch name {
	case NameArena:
		return Arena(), true
	case NameBlitz:
		return Blitz(), true
	case NameRefine:
		return Refine(), true
	case NameDojo:
		return Dojo(), true
	default:
		return Policy{}, false
	}
}
