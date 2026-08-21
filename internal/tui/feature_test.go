package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"dailydsa/internal/app"
	"dailydsa/internal/language"
)

// realTestApp opens a throwaway copy of the seeded DB, same discipline as
// internal/app's own tests — these must never touch data/dailydsa.db.
func realTestApp(t *testing.T) *app.App {
	t.Helper()
	src, err := os.ReadFile("../../data/dailydsa.db")
	if err != nil {
		t.Fatalf("read seeded db: %v", err)
	}
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	if err := os.WriteFile(dbPath, src, 0o644); err != nil {
		t.Fatalf("copy seeded db: %v", err)
	}
	a, err := app.New(context.Background(), app.Config{DBPath: dbPath, ScratchDir: filepath.Join(dir, "scratch")})
	if err != nil {
		t.Fatalf("open app: %v", err)
	}
	t.Cleanup(func() { a.Close() })
	return a
}

func TestLanguageKeyCyclesAndPersistsInBackground(t *testing.T) {
	m := sized(New(nil), 100, 30)
	if m.language != language.Go {
		t.Fatalf("initial language = %q, want %q", m.language, language.Go)
	}

	updated, cmd := m.updateHome(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("L")})
	m = updated.(Model)
	if m.language != language.Java {
		t.Fatalf("language after L = %q, want %q", m.language, language.Java)
	}
	if !strings.Contains(m.View(), "java") {
		t.Errorf("home footer didn't update to show java:\n%s", m.View())
	}
	// saveLanguageCmd would hit a.Settings with a nil app — Update never
	// calls the cmd itself, so this just checks one was actually returned.
	if cmd == nil {
		t.Fatal("expected L to return a save cmd")
	}
}

func TestSelectingDojoWithNoPlanOpensIntake(t *testing.T) {
	m := sized(New(nil), 100, 30)
	m.home.Picker = m.home.Picker.Select(3) // Dojo (Blitz, Arena, Refine, Dojo)
	if m.home.Picker.Current().Mode != "Dojo" {
		t.Fatalf("expected Dojo at index 3, got %s", m.home.Picker.Current().Mode)
	}

	updated, _ := m.updateHome(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if m.screen != screenDojoIntake {
		t.Fatalf("expected screenDojoIntake, got %v", m.screen)
	}
	if !strings.Contains(m.View(), "timeframe") {
		t.Errorf("expected the ask-timeframe prompt, got:\n%s", m.View())
	}
}

func TestDojoIntakeSkipGoesStraightToSolve(t *testing.T) {
	m := sized(New(nil), 100, 30)
	m.home.Picker = m.home.Picker.Select(3) // Dojo
	updated, _ := m.updateHome(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	updated, _ = m.updateDojoIntake(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	m = updated.(Model)
	if m.screen != screenSolve {
		t.Fatalf("expected screenSolve after skipping the timeframe, got %v", m.screen)
	}
	if m.solve.DojoDay != 0 {
		t.Errorf("expected the plain (non-plan) Dojo flow, got DojoDay=%d", m.solve.DojoDay)
	}
}

func TestDojoIntakeFormValidatesAndSubmits(t *testing.T) {
	m := sized(New(nil), 100, 30)
	m.home.Picker = m.home.Picker.Select(3) // Dojo
	updated, _ := m.updateHome(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	updated, _ = m.updateDojoIntake(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	m = updated.(Model)

	// Submitting blank Days is invalid.
	updated, cmd := m.updateDojoIntake(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if m.dojoIntake.Err == "" {
		t.Fatal("expected a validation error for blank days")
	}
	if cmd != nil {
		t.Fatal("expected no plan cmd for an invalid form")
	}

	// Type "14" into the focused Days field, then submit.
	for _, r := range "14" {
		updated, _ = m.updateDojoIntake(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}
	updated, cmd = m.updateDojoIntake(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("expected a plan cmd once Days is valid")
	}
}

func TestEditorTriggerSeedsScratchFileAndReturnsExecCmd(t *testing.T) {
	a := realTestApp(t)
	m := sized(New(a), 100, 30)

	ps, err := a.PrepareSession(context.Background(), "Arena")
	if err != nil || ps.Problem == nil {
		t.Fatalf("prepare session: %v", err)
	}
	updated, _ := m.Update(prefetchMsg{mode: "Arena", session: ps})
	m = updated.(Model)

	m.home.Picker = m.home.Picker.Select(1) // Arena
	updatedTM, _ := m.updateHome(tea.KeyMsg{Type: tea.KeyEnter})
	m = updatedTM.(Model)
	if m.solve.Problem == nil {
		t.Fatal("expected the prefetched problem to be in place before opening the editor")
	}

	updatedTM, cmd := m.updateSolve(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("e")})
	m = updatedTM.(Model)
	if m.solve.EditorErr != nil {
		t.Fatalf("openEditor error: %v", m.solve.EditorErr)
	}
	if cmd == nil {
		t.Fatal("expected 'e' to return a tea.ExecProcess cmd")
	}
	if m.solve.EditorPath == "" {
		t.Fatal("expected EditorPath to be set")
	}
	if _, err := os.Stat(m.solve.EditorPath); err != nil {
		t.Fatalf("expected scratch file to exist on disk: %v", err)
	}
}
