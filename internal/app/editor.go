package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"dailydsa/internal/language"
	"dailydsa/internal/mode"
	"dailydsa/internal/problem"
)

// ScratchPath returns the local file the Solve Pane edits directly for
// (p, languageName) — stable across launches so reopening a problem
// resumes exactly where the user left off, no separate "resume" row
// needed anywhere.
func (a *App) ScratchPath(p *problem.Problem, languageName string) string {
	ext := ".txt"
	if lang, ok := a.Languages.Get(languageName); ok {
		ext = lang.FileExt()
	}
	dir := a.Config.ScratchDir
	if dir == "" {
		dir = "data/scratch"
	}
	return filepath.Join(dir, fmt.Sprintf("%d_%s%s", p.ID, languageName, ext))
}

// EnsureScratchFile makes sure ScratchPath(p, languageName) exists, seeding
// it on first touch with the problem statement as a comment header — so
// rereading the question never means leaving the editor, just scrolling up
// — plus a minimal starter stub. An existing file (in-progress code, or a
// past clean solve) is left untouched; this only ever seeds once.
func (a *App) EnsureScratchFile(p *problem.Problem, policy mode.Policy, languageName string) (string, error) {
	path := a.ScratchPath(p, languageName)
	if _, err := os.Stat(path); err == nil {
		return path, nil
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("app: stat scratch file: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", fmt.Errorf("app: create scratch dir: %w", err)
	}
	if err := os.WriteFile(path, []byte(starterTemplate(p, languageName)), 0o644); err != nil {
		return "", fmt.Errorf("app: write scratch file: %w", err)
	}
	return path, nil
}

// ReadScratchFile is a thin os.ReadFile wrapper so callers (internal/tui)
// don't need their own file-not-found special-casing.
func (a *App) ReadScratchFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("app: read scratch file: %w", err)
	}
	return string(data), nil
}

// starterTemplate embeds the problem statement as a comment block above a
// minimal function stub for languageName. Deliberately not the real,
// locked Contract signature from DailyDSA.md (internal/language.Contract)
// — no per-language Contract is seeded into the problem bank yet — so this
// is honestly a placeholder stub, not the final "one locked signature"
// experience, until that seed data exists.
func starterTemplate(p *problem.Problem, languageName string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "// %s  ·  %s  ·  %s\n", p.Title, p.Topic, p.Difficulty)
	fmt.Fprintf(&b, "// %s\n", p.LeetCodeURL)
	b.WriteString("//\n")
	for _, line := range strings.Split(strings.TrimSpace(p.StatementMD), "\n") {
		fmt.Fprintf(&b, "// %s\n", line)
	}
	b.WriteString("\n")
	b.WriteString(stubBody(languageName))
	return b.String()
}

func stubBody(languageName string) string {
	switch languageName {
	case language.Java:
		return "class Solution {\n    // TODO: implement\n}\n"
	case language.Cpp:
		return "class Solution {\npublic:\n    // TODO: implement\n};\n"
	default: // Go, and any future name that hasn't grown its own stub yet
		return "package main\n\n// TODO: implement\nfunc solve() {\n\n}\n"
	}
}
