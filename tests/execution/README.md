# tests/execution

Integration tests for `internal/execution` (Sandbox/Runner/complexity
fitting) once there's a concrete implementation to test against — right now
that package is interfaces only (see `internal/execution/runner.go`).

Expected shape once it lands: build a real `language.GoLanguage` harness
around a known-good and a known-bad submission, run it through a `Sandbox`,
and assert both the pass/fail results and that `FitComplexity` reports the
right class for a submission with an obvious, deliberately-planted growth
rate (e.g. an O(n^2) loop over an O(n) problem).
