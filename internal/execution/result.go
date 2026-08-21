package execution

import "time"

// RunResult is the outcome of executing one TestCase against a submission.
type RunResult struct {
	TestIndex  int
	Passed     bool
	Actual     any
	Duration   time.Duration
	MemoryKB   int64 // 0 if the language/runtime doesn't expose it
	StderrTail string
	TimedOut   bool
}

// Sample is one (N, duration) observation, the raw input to the complexity
// curve fit.
type Sample struct {
	N        int
	Duration time.Duration
}

// FitResult is the growth-curve fit across a ramp of Samples: best-matching
// complexity class plus a confidence score, never presented as a guaranteed
// answer (see DailyDSA.md "Complexity Readout").
type FitResult struct {
	Class      string // matches attempt.ComplexityClass values
	Confidence float64
	Samples    []Sample
}
