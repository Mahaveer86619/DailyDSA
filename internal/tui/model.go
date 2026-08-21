// Package tui is the Bubble Tea application. Home (internal/tui/views)
// shows the ASCII banner and horizontal mode picker the instant the
// program starts — no splash to dismiss first — while Model kicks off a
// background prefetch per mode in Init so picking one never waits on a DB
// read. Actual running/compiling of a submission only happens on the
// explicit run keybinding inside the Solve screen (see updateSolve/runCmd)
// — never eagerly, never on every keystroke. Editing itself happens in a
// real external editor (Neovim by default — see editor.go) handed the
// terminal via tea.ExecProcess, not a reimplemented editor widget.
package tui

import (
	"context"
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"dailydsa/internal/app"
	"dailydsa/internal/language"
	"dailydsa/internal/mode"
	"dailydsa/internal/problem"
	"dailydsa/internal/tui/components"
	"dailydsa/internal/tui/views"
)

type screen int

const (
	screenHome screen = iota
	screenSolve
	screenDojoIntake
)

// prefetched is one mode's background-prepared session, cached the moment
// its prefetchMsg lands so startSolving never has to wait.
type prefetched struct {
	session *app.PreparedSession
	err     error
}

// Model is the root Bubble Tea model. It owns screen routing and the
// prefetch/preference caches; each screen (views.Home / views.Solve /
// views.DojoIntake) owns its own rendering state.
type Model struct {
	app *app.App

	screen screen
	width  int
	height int

	home       views.Home
	solve      views.Solve
	dojoIntake views.DojoIntake

	language string           // internal/language.Names value, see Init/languagePrefCmd
	dojoPlan *app.DojoPlan    // nil until loaded or generated — see dojoPlanLoadCmd/PlanDojoCourse
	prefetch map[string]prefetched // keyed by mode.Name*
}

// New wires a Model to the app's constructed services. a may be nil only
// in tests that don't exercise prefetch/run.
func New(a *app.App) Model {
	home := views.NewHome()
	home.Language = language.Go
	return Model{
		app:      a,
		screen:   screenHome,
		home:     home,
		language: language.Go,
		prefetch: make(map[string]prefetched, len(components.Modes)),
	}
}

func (m Model) Init() tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(components.Modes)+2)
	for _, item := range components.Modes {
		cmds = append(cmds, prefetchCmd(m.app, item.Mode))
	}
	cmds = append(cmds, languagePrefCmd(m.app), dojoPlanLoadCmd(m.app))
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

// languageMsg carries the persisted language preference back at startup.
type languageMsg struct{ name string }

// editorFinishedMsg fires when tea.ExecProcess's editor process exits —
// see openEditor.
type editorFinishedMsg struct{ err error }

// dojoPlanLoadedMsg carries the previously-saved Dojo plan (if any) back
// at startup.
type dojoPlanLoadedMsg struct{ plan *app.DojoPlan }

// dojoPlannedMsg carries a freshly AI-generated Dojo plan (or why that
// failed) back from planDojoCmd.
type dojoPlannedMsg struct {
	plan *app.DojoPlan
	err  error
}

// dojoProblemMsg carries one Dojo-plan day's resolved Problem back from
// loadDojoProblemCmd.
type dojoProblemMsg struct {
	problem *problem.Problem
	err     error
}

func prefetchCmd(a *app.App, modeName string) tea.Cmd {
	return func() tea.Msg {
		session, err := a.PrepareSession(context.Background(), modeName)
		return prefetchMsg{mode: modeName, session: session, err: err}
	}
}

func languagePrefCmd(a *app.App) tea.Cmd {
	return func() tea.Msg {
		return languageMsg{name: a.LanguagePreference(context.Background())}
	}
}

func saveLanguageCmd(a *app.App, name string) tea.Cmd {
	return func() tea.Msg {
		_ = a.SetLanguagePreference(context.Background(), name) // best-effort; a failed save just falls back to "go" next launch
		return nil
	}
}

func dojoPlanLoadCmd(a *app.App) tea.Cmd {
	return func() tea.Msg {
		plan, ok, err := a.LoadDojoPlan(context.Background())
		if err != nil || !ok {
			return dojoPlanLoadedMsg{}
		}
		return dojoPlanLoadedMsg{plan: plan}
	}
}

func planDojoCmd(a *app.App, req problem.PlanRequest) tea.Cmd {
	return func() tea.Msg {
		plan, err := a.PlanDojoCourse(context.Background(), req)
		return dojoPlannedMsg{plan: plan, err: err}
	}
}

func loadDojoProblemCmd(a *app.App, item problem.PlanItem) tea.Cmd {
	return func() tea.Msg {
		p, err := a.Problems.GetByID(context.Background(), item.ProblemID)
		return dojoProblemMsg{problem: p, err: err}
	}
}

func runCmd(a *app.App, modeName string, policy mode.Policy, p *problem.Problem, languageName, editorPath string) tea.Cmd {
	return func() tea.Msg {
		var source string
		if editorPath != "" {
			source, _ = a.ReadScratchFile(editorPath) // best-effort; RunSubmission degrades gracefully regardless
		}
		results, err := a.RunSubmission(context.Background(), p, policy, languageName, source)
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

	case languageMsg:
		m.language = msg.name
		m.home.Language = msg.name
		return m, nil

	case dojoPlanLoadedMsg:
		if msg.plan != nil {
			m.dojoPlan = msg.plan
		}
		return m, nil

	case dojoPlannedMsg:
		if msg.err != nil {
			if m.screen == screenDojoIntake {
				m.dojoIntake.Stage = views.DojoPlanFailed
				m.dojoIntake.Err = msg.err.Error()
			}
			return m, nil
		}
		m.dojoPlan = msg.plan
		if m.screen == screenDojoIntake {
			return m.enterDojoToday()
		}
		return m, nil

	case dojoProblemMsg:
		if m.screen == screenSolve && m.solve.DojoDay > 0 && m.solve.Problem == nil {
			m.solve.Problem = msg.problem
		}
		return m, nil

	case editorFinishedMsg:
		if m.screen != screenSolve {
			return m, nil
		}
		if msg.err != nil {
			m.solve.EditorErr = msg.err
			return m, nil
		}
		code, err := m.app.ReadScratchFile(m.solve.EditorPath)
		if err != nil {
			m.solve.EditorErr = err
			return m, nil
		}
		m.solve.Code = code
		m.solve.SavedAt = time.Now()
		m.solve.EditorErr = nil
		return m, nil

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
		case screenDojoIntake:
			return m.updateDojoIntake(msg)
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

	if m.screen == screenSolve && m.solve.ModeName == msg.mode && m.solve.DojoDay == 0 && m.solve.Problem == nil && msg.session != nil {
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
	case "L":
		m.language = nextLanguage(m.language)
		m.home.Language = m.language
		return m, saveLanguageCmd(m.app, m.language)
	case "enter", " ":
		chosen := m.home.Picker.Current().Mode
		if chosen == mode.NameDojo {
			return m.enterDojo()
		}
		m.startSolving(chosen)
	}
	return m, nil
}

func nextLanguage(current string) string {
	for i, n := range language.Names {
		if n == current {
			return language.Names[(i+1)%len(language.Names)]
		}
	}
	return language.Names[0]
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
	m.solve = views.NewSolve(modeName, policy, p, m.language)
	m.screen = screenSolve
}

func (m Model) updateSolve(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.screen = screenHome
		return m, nil
	case "e", "enter":
		if m.solve.Problem == nil {
			return m, nil
		}
		return m.openEditor()
	case "ctrl+r":
		if m.solve.Problem == nil || m.solve.Run == views.RunPending {
			return m, nil
		}
		if m.solve.EditorPath == "" {
			path, err := m.app.EnsureScratchFile(m.solve.Problem, m.solve.Policy, m.solve.Language)
			if err != nil {
				m.solve.EditorErr = err
				return m, nil
			}
			m.solve.EditorPath = path
		}
		m.solve.Run = views.RunPending
		return m, runCmd(m.app, m.solve.ModeName, m.solve.Policy, m.solve.Problem, m.solve.Language, m.solve.EditorPath)
	}
	return m, nil
}

// openEditor ensures the scratch file exists, then hands the terminal to
// editorCmd's chosen editor via tea.ExecProcess — this suspends the Bubble
// Tea program (so real Neovim keybindings work exactly as they would
// outside the TUI) and resumes it on exit, at which point Update's
// editorFinishedMsg case re-reads the file.
func (m Model) openEditor() (tea.Model, tea.Cmd) {
	path, err := m.app.EnsureScratchFile(m.solve.Problem, m.solve.Policy, m.solve.Language)
	if err != nil {
		m.solve.EditorErr = err
		return m, nil
	}
	m.solve.EditorPath = path
	cmd := editorCmd(path)
	return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
		return editorFinishedMsg{err: err}
	})
}

// enterDojo routes the Dojo pick: resume an in-progress plan's "today" if
// one exists, otherwise ask whether to set up a new one (also re-asked
// once a plan finishes).
func (m Model) enterDojo() (tea.Model, tea.Cmd) {
	if m.dojoPlan != nil {
		_, items, finished := m.dojoPlan.Today()
		if !finished && len(items) > 0 {
			return m.enterDojoToday()
		}
	}
	m.dojoIntake = views.NewDojoIntake()
	if m.dojoPlan != nil {
		m.dojoIntake.Err = "🎉 you finished your last Dojo plan — set up a new one?"
	}
	m.screen = screenDojoIntake
	return m, nil
}

// enterDojoToday resolves the current plan's "today" and opens Solve on
// its first problem, loaded asynchronously (see loadDojoProblemCmd) the
// same way the ordinary prefetch-driven flow shows "fetching…" until a
// problem lands.
func (m Model) enterDojoToday() (tea.Model, tea.Cmd) {
	day, items, finished := m.dojoPlan.Today()
	if finished || len(items) == 0 {
		m.startSolving(mode.NameDojo) // no problems scheduled today — fall back to the plain flow rather than stall
		return m, nil
	}
	policy, _ := mode.Get(mode.NameDojo)
	m.solve = views.NewSolve(mode.NameDojo, policy, nil, m.language)
	m.solve.DojoDay = day
	m.solve.DojoTotal = m.dojoPlan.TotalDays()
	m.solve.DojoExtra = len(items) - 1
	m.screen = screenSolve
	return m, loadDojoProblemCmd(m.app, items[0])
}

func (m Model) updateDojoIntake(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.dojoIntake.Stage {
	case views.DojoAskTimeframe:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "esc":
			m.screen = screenHome
		case "y":
			m.dojoIntake.Stage = views.DojoCollecting
			m.dojoIntake.Err = ""
		case "n":
			m.startSolving(mode.NameDojo)
		}
		return m, nil

	case views.DojoCollecting:
		switch msg.String() {
		case "esc":
			m.screen = screenHome
			return m, nil
		case "tab":
			m.dojoIntake = m.dojoIntake.NextField()
			return m, nil
		case "shift+tab":
			m.dojoIntake = m.dojoIntake.PrevField()
			return m, nil
		case "enter":
			req, err := m.dojoIntake.ParseRequest()
			if err != nil {
				m.dojoIntake.Err = err.Error()
				return m, nil
			}
			m.dojoIntake.Stage = views.DojoPlanning
			m.dojoIntake.Err = ""
			return m, planDojoCmd(m.app, req)
		}
		var cmd tea.Cmd
		m.dojoIntake, cmd = m.dojoIntake.UpdateFocused(msg)
		return m, cmd

	case views.DojoPlanning:
		if msg.String() == "esc" {
			m.screen = screenHome // the in-flight planDojoCmd still finishes and saves; see dojoPlannedMsg
		}
		return m, nil

	case views.DojoPlanFailed:
		if msg.String() == "esc" {
			m.screen = screenHome
			return m, nil
		}
		m.startSolving(mode.NameDojo)
		return m, nil
	}
	return m, nil
}

func (m Model) View() string {
	switch m.screen {
	case screenSolve:
		return m.solve.View(m.width, m.height)
	case screenDojoIntake:
		return m.dojoIntake.View(m.width, m.height)
	default:
		return m.home.View(m.width, m.height)
	}
}
