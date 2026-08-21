package language

import (
	"context"
	"fmt"
)

// stub is a placeholder Language for a name the user can already pick as a
// preference (Java, C++) but that has no real harness/build/run wiring yet.
// Every method returns a clear "not implemented" error rather than silently
// producing something broken — callers (internal/app.RunSubmission) are
// expected to surface that as-is rather than special-casing it.
type stub struct {
	name string
	ext  string
}

var _ Language = stub{}

func (s stub) Name() string    { return s.name }
func (s stub) FileExt() string { return s.ext }

func (s stub) Harness(Contract, string) (string, error) {
	return "", fmt.Errorf("language: %s harness not implemented yet", s.name)
}

func (s stub) BuildCmd(context.Context, string) ([]string, error) {
	return nil, fmt.Errorf("language: %s build not implemented yet", s.name)
}

func (s stub) RunCmd(context.Context, string) ([]string, error) {
	return nil, fmt.Errorf("language: %s run not implemented yet", s.name)
}
