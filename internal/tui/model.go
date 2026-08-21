// Package tui is the Bubble Tea application. Home (internal/tui/views)
// shows the ASCII banner and horizontal mode picker the instant the
// program starts — no splash to dismiss first — while Model kicks off a
// background prefetch per mode in Init so picking one never waits on a DB
// read. Actual running/compiling of a submission only happens on the
// explicit run keybinding inside the Solve screen (see updateSolve/runCmd)
// — never eagerly, never on every keystroke.
package tui

import (
	"context"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"dailydsa/internal/app"
	"dailydsa/internal/mode"
	"dailydsa/internal/problem"
	"dailydsa/internal/tui/components"
	"dailydsa/internal/tui/views"
)

type screen int

const (
	screenHome screen = iota
	screenSolve
)

// prefetched is one mode's background-prepared session, cached the moment
// its prefetchMsg lands so startSolving never has to wait.
type prefetched struct {
	session *app.PreparedSession
	err     error
}

// Model is the root Bubble Tea model. It owns screen routing and the
// prefetch cache; each screen (views.Home / views.Solve) owns its own
// rendering state.
type Model struct {
	app *app.App

	screen screen
	width  int
	height int

	home  views.Home
	solve views.Solve

	prefetch map[string]prefetched // keyed by mode.Name*
}

// New wires a Model to the app's constructed services. a may be nil only
// in tests that don't exercise prefetch/run.
func New(a *app.App) Model {
	return Model{
		app:      a,
		screen:   screenHome,
		home:     views.NewHome(),
		prefetch: make(map[string]prefetched, len(components.Modes)),
	}
}

func (m Model) Init() tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(components.Modes))
	for _, item := range components.Modes {
		cmds = append(cmds, prefetchCmd(m.app, item.Mode))
	}
	return tea.Batch(cmds...)
}

// --- messages ---

// prefetchMsg carries one mode's background-prepared session back to
// Update. One is fired per mode from Init so all four resolve concurrently
// instead of the app waiting on them one at a time.
type prefetchMsg struct {
	mode    string
	session *app.PreparedSession
	err     error
}

// runResultMsg carries a run-trigger's result back to Update. summary is
// pre-formatted so views.Solve doesn't need to know execution.RunResult's
// shape.
type runResultMsg struct {
	mode    string
	summary string
	err     error
}

func prefetchCmd(a *app.App, modeName string) tea.Cmd {
	return func() tea.Msg {
		session, err := a.PrepareSession(context.Background(), modeName)
		return prefetchMsg{mode: modeName, session: session, err: err}
	}
}

func runCmd(a *app.App, modeName string, policy mode.Policy, p *problem.Problem) tea.Cmd {
	return func() tea.Msg {
		// language/source are placeholders until the Solve Pane (an actual
		// editor buffer) exists; the seam below — App.RunSubmission, off
		// the UI goroutine, on an explicit trigger — is what a real buffer
		// plugs straight into.
		results, err := a.RunSubmission(context.Background(), p, policy, "go", "")
		if err != nil {
			return runResultMsg{mode: modeName, err: err}
		}
		passed := 0
		for _, r := range results {
			if r.Passed {
				passed++
			}
		}
		return runResultMsg{mode: modeName, summary: fmt.Sprintf("%d/%d tests passed", passed, len(results))}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case prefetchMsg:
		return m.applyPrefetch(msg), nil

	case runResultMsg:
		if m.screen == screenSolve && m.solve.ModeName == msg.mode {
			m.solve.Run = views.RunDone
			m.solve.Result = msg.summary
			m.solve.RunErr = msg.err
		}
		return m, nil

	case tea.KeyMsg:
		switch m.screen {
		case screenHome:
			return m.updateHome(msg)
		case screenSolve:
			return m.updateSolve(msg)
		}
	}
	return m, nil
}

// applyPrefetch records one mode's resolved (or failed) background fetch.
// If the user already jumped into that mode's Solve screen before it
// landed, backfill the problem now instead of leaving "fetching…" on
// screen forever.
func (m Model) applyPrefetch(msg prefetchMsg) Model {
	status := components.StatusReady
	if msg.err != nil {
		status = components.StatusError
	}
	m.home.Statuses[msg.mode] = status
	m.prefetch[msg.mode] = prefetched{session: msg.session, err: msg.err}

	if m.screen == screenSolve && m.solve.ModeName == msg.mode && m.solve.Problem == nil && msg.session != nil {
		m.solve.Problem = msg.session.Problem
	}
	return m
}

func (m Model) updateHome(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "left", "h":
		m.home.Picker = m.home.Picker.Prev()
	case "right", "l":
		m.home.Picker = m.home.Picker.Next()
	case "1", "2", "3", "4":
		m.home.Picker = m.home.Picker.Select(int(msg.String()[0] - '1'))
	case "enter", " ":
		m.startSolving(m.home.Picker.Current().Mode)
	}
	return m, nil
}

// startSolving switches to the Solve screen using whatever the background
// prefetch already has ready for modeName — the common case, since
// prefetch started the instant the program launched. If it genuinely
// hasn't landed yet, Solve shows a brief inline "fetching…" and
// applyPrefetch backfills it the moment the same in-flight cmd resolves.
func (m *Model) startSolving(modeName string) {
	policy, ok := mode.Get(modeName)
	if !ok {
		policy = mode.Arena()
	}
	var p *problem.Problem
	if pre, ok := m.prefetch[modeName]; ok && pre.session != nil {
		policy = pre.session.Mode
		p = pre.session.Problem
	}
	m.solve = views.NewSolve(modeName, policy, p)
	m.screen = screenSolve
}

func (m Model) updateSolve(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.screen = screenHome
		return m, nil
	case "ctrl+r":
		if m.solve.Problem == nil || m.solve.Run == views.RunPending {
			return m, nil
		}
		m.solve.Run = views.RunPending
		return m, runCmd(m.app, m.solve.ModeName, m.solve.Policy, m.solve.Problem)
	}
	return m, nil
}

func (m Model) View() string {
	switch m.screen {
	case screenSolve:
		return m.solve.View(m.width, m.height)
	default:
		return m.home.View(m.width, m.height)
	}
}
