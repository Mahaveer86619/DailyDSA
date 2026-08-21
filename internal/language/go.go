package language

import (
	"context"
	"fmt"
)

// GoLanguage is the v1 Language implementation: the app's own daily-driver
// language, so `go build`/`go run` in a scratch module is the whole toolchain
// story — no extra runtime to install.
type GoLanguage struct{}

var _ Language = GoLanguage{}

func (GoLanguage) Name() string    { return "go" }
func (GoLanguage) FileExt() string { return ".go" }

// Harness stitches the Contract's package/signature and the user's
// submission into one compilable file. The real implementation needs a
// small stdin-JSON -> args -> stdout-JSON shim per problem; this is a
// placeholder that just concatenates, enough to prove the seam compiles.
func (GoLanguage) Harness(contract Contract, submission string) (string, error) {
	if contract.FuncName == "" {
		return "", fmt.Errorf("language: contract missing FuncName")
	}
	return fmt.Sprintf("package main\n\n%s\n", submission), nil
}

func (GoLanguage) BuildCmd(ctx context.Context, workDir string) ([]string, error) {
	return []string{"go", "build", "-o", "solution", "."}, nil
}

func (GoLanguage) RunCmd(ctx context.Context, workDir string) ([]string, error) {
	return []string{"./solution"}, nil
}
