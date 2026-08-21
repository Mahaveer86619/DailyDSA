package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"dailydsa/internal/app"
	"dailydsa/internal/mode"
	"dailydsa/internal/problem"
)

// These are rendering/state-machine smoke tests, not a full Bubble Tea
// harness — Init() (the background prefetch) needs a real *app.App, so it
// isn't exercised here. What matters for the Home/Solve wiring is covered:
// the picker moves, enter switches screens without waiting on anything,
// and View() never panics on a nil prefetch cache.

func sized(m Model, w, h int) Model {
	updated, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return updated.(Model)
}

func TestHomeRendersAllModes(t *testing.T) {
	m := sized(New(nil), 100, 30)
	out := m.View()
	for _, name := range []string{"Blitz", "Arena", "Refine", "Dojo"} {
		if !strings.Contains(out, name) {
			t.Errorf("home view missing mode %q:\n%s", name, out)
		}
	}
}

func TestArrowKeysMoveSelection(t *testing.T) {
	m := New(nil)
	if m.home.Picker.Selected != 0 {
		t.Fatalf("expected initial selection 0, got %d", m.home.Picker.Selected)
	}
	updated, _ := m.updateHome(tea.KeyMsg{Type: tea.KeyRight})
	m = updated.(Model)
	if m.home.Picker.Selected != 1 {
		t.Fatalf("expected selection 1 after right, got %d", m.home.Picker.Selected)
	}
	updated, _ = m.updateHome(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("h")})
	m = updated.(Model)
	if m.home.Picker.Selected != 0 {
		t.Fatalf("expected selection 0 after 'h', got %d", m.home.Picker.Selected)
	}
}

func TestEnterStartsSolvingImmediately(t *testing.T) {
	m := sized(New(nil), 100, 30) // no prefetch has landed — must not block
	m.home.Picker = m.home.Picker.Select(1)

	updated, cmd := m.updateHome(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	if m.screen != screenSolve {
		t.Fatalf("expected screenSolve, got %v", m.screen)
	}
	if cmd != nil {
		t.Fatalf("expected no async cmd from starting to solve (no wait, no run triggered), got one")
	}
	if !strings.Contains(m.View(), "fetching") {
		t.Errorf("expected the un-prefetched Solve screen to say it's fetching, got:\n%s", m.View())
	}

	// esc goes back to Home without needing a fresh prefetch.
	updated, _ = m.updateSolve(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)
	if m.screen != screenHome {
		t.Fatalf("expected screenHome after esc, got %v", m.screen)
	}
}

func TestPrefetchBackfillsAnAlreadyOpenSolveScreen(t *testing.T) {
	m := sized(New(nil), 100, 30)
	m.home.Picker = m.home.Picker.Select(1) // Arena
	updated, _ := m.updateHome(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)
	if m.solve.Problem != nil {
		t.Fatal("expected no problem before prefetch lands")
	}

	policy, _ := mode.Get(m.solve.ModeName)
	updated, _ = m.Update(prefetchMsg{
		mode: m.solve.ModeName,
		session: &app.PreparedSession{
			Mode:    policy,
			Problem: &problem.Problem{ID: 1, Title: "Two Sum"},
		},
	})
	m = updated.(Model)
	if m.solve.Problem == nil {
		t.Fatal("expected prefetch to backfill the already-open Solve screen")
	}
}
