package execution

// TestCase is one generated input/expected-output pair fed to the Contract
// function under test.
type TestCase struct {
	Index    int
	Input    []any
	Expected any
	// N is the nominal input size this case was generated at, used to build
	// the complexity-fitting ramp (see constraints.go). Zero for hand-picked
	// example/edge cases that aren't part of the ramp.
	N int
}

// Generator produces test cases for a problem: example cases from the
// statement, edge cases (empty, single-element, all-equal, ...), and a ramp
// of increasing N for empirical complexity fitting.
type Generator interface {
	Examples() []TestCase
	EdgeCases() []TestCase
	Ramp(sizes []int) []TestCase
}
