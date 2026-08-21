// Package language defines the Contract abstraction: the one locked function
// signature a problem exposes per language, and how to build/run a user's
// submission against it. v1 supports Go only (the MVP's single "daily
// driver" language per DailyDSA.md); more languages are additive Language
// implementations, not a redesign.
package language

import "context"

// Contract is the locked signature for one problem in one language: exact
// parameter types and return type, matching LeetCode's own per-language
// starter snippet. The user may add as many helper functions/types as they
// want, but this signature must stay intact since the test harness calls it
// directly.
type Contract struct {
	ProblemID int64
	Language  string
	FuncName  string
	Signature string // e.g. "func twoSum(nums []int, target int) []int"
	Template  string // full starter file: package/imports + Signature + empty body
}

// Language knows how to build a runnable harness around a Contract and a
// user's submitted body, for a given internal/execution.Sandbox to execute.
type Language interface {
	Name() string
	FileExt() string

	// Harness wraps the user's submitted code plus a Contract into a
	// complete, compilable program that reads one test case's input from
	// stdin (or args) and writes the result to stdout, for the Sandbox to
	// invoke per test case.
	Harness(contract Contract, submission string) (string, error)

	// BuildCmd/RunCmd return the shell command (argv) to compile and to
	// execute the harness, respectively. Empty BuildCmd means the language
	// doesn't need a separate compile step (e.g. an interpreted language).
	BuildCmd(ctx context.Context, workDir string) ([]string, error)
	RunCmd(ctx context.Context, workDir string) ([]string, error)
}

// Registry looks up a Language by name (e.g. "go"). Kept as a plain map
// rather than an interface since the set of supported languages is a
// compile-time decision.
type Registry map[string]Language

func (r Registry) Get(name string) (Language, bool) {
	l, ok := r[name]
	return l, ok
}
