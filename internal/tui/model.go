// Package tui is the Bubble Tea application. Not implemented yet — the MVP
// slice (DailyDSA.md "MVP Slice (Phase 1)") ships Arena Mode only, driven
// straight off internal/app, before views/ grows beyond a single solve
// screen. views/, components/, and styles/ are placeholders for that build-out.
package tui

import tea "github.com/charmbracelet/bubbletea"

// Model is the root Bubble Tea model. Currently a placeholder that just
// reports it isn't ready yet, so cmd/dailydsa has a real (if minimal) TUI
// to launch while the actual views are built.
type Model struct {
	ready bool
}

func New() Model { return Model{} }

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) View() string {
	return "DailyDSA — TUI not implemented yet. Run `go run ./cmd/seed` to seed the problem bank. Press q to quit.\n"
}
