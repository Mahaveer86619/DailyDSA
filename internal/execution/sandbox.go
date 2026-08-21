package execution

import "context"

// Sandbox runs untrusted user submissions in an isolated subprocess: no
// network, bounded CPU/wall-clock/memory, output captured rather than
// inherited. One Sandbox is created per (language, submission) pair by the
// Runner.
type Sandbox interface {
	// Prepare compiles/stages the submission (e.g. `go build`) and returns
	// an error if it doesn't even compile — callers should surface that as
	// a distinct "build failed" result rather than a failed test case.
	Prepare(ctx context.Context, source string) error

	// Execute runs the prepared submission against one TestCase's input and
	// returns its result. Safe to call repeatedly (e.g. across a ramp)
	// after a single Prepare.
	Execute(ctx context.Context, tc TestCase, limits Limits) (RunResult, error)

	Close() error
}

// Limits bounds one Execute call.
type Limits struct {
	WallClockMS int
	MemoryMB    int
}

// DefaultLimits are conservative bounds suitable for Blitz/Arena-sized
// inputs; Refine Mode's tightened constraints override these per-attempt.
var DefaultLimits = Limits{WallClockMS: 2000, MemoryMB: 256}
