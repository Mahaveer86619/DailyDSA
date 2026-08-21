// Package execution runs a user's submitted Contract implementation against
// generated test cases in a sandboxed subprocess, and fits an empirical
// complexity curve from the timing ramp. Nothing in here is implemented yet
// (v1 MVP scope is naive: run examples + edge cases for pass/fail, ramp fit
// comes right after per DailyDSA.md's MVP Slice) — these are the seams the
// rest of the app codes against.
package execution

import "context"

// Runner ties a Sandbox, a Generator, and a curve fitter together into the
// single call sites internal/attempt.Service needs: run everything, get
// back per-test results plus a best-effort complexity readout.
type Runner interface {
	RunAll(ctx context.Context, source string, gen Generator) ([]RunResult, error)
	FitComplexity(ctx context.Context, source string, sizes []int) (FitResult, error)
}
