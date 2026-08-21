package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"dailydsa/internal/mode"
	"dailydsa/internal/problem"
	"dailydsa/internal/tui/styles"
)

// RunState tracks the run-trigger's async lifecycle so Solve never blocks:
// idle until the user explicitly asks for a run, "pending" purely as a
// status line while internal/app.RunSubmission executes off the UI
// goroutine, then "done" once the result lands.
type RunState int

const (
	RunIdle RunState = iota
	RunPending
	RunDone
)

// Solve is the Contract + Solve Pane screen for one mode session. Entered
// the instant a mode is picked on Home; Problem is nil only in the rare
// cold-start case where the background prefetch for this mode hasn't
// landed yet (internal/tui.Model backfills it the moment it does).
type Solve struct {
	ModeName string
	Policy   mode.Policy
	Problem  *problem.Problem

	Run    RunState
	Result string // last run's summary line, "" until a run finishes
	RunErr error
}

func NewSolve(modeName string, policy mode.Policy, p *problem.Problem) Solve {
	return Solve{ModeName: modeName, Policy: policy, Problem: p}
}

func (s Solve) View(width, height int) string {
	var b strings.Builder

	b.WriteString(styles.Banner.Render(s.ModeName+" Mode") + "\n\n")

	if s.Problem == nil {
		b.WriteString(styles.StatusPending.Render("fetching your next problem…") + "\n\n")
		b.WriteString(styles.Hint.Render("esc back to modes · q quit"))
		return frame(width, b.String())
	}

	b.WriteString(fmt.Sprintf("%s  ·  %s  ·  %s\n\n", s.Problem.Title, s.Problem.Topic, s.Problem.Difficulty))
	b.WriteString(policySummary(s.Policy) + "\n\n")

	if s.Problem.Fetched() {
		b.WriteString(styles.Blurb.Render(truncate(s.Problem.StatementMD, 600)) + "\n\n")
	} else {
		b.WriteString(styles.StatusError.Render("statement unavailable ("+s.Problem.Note+")") + "\n\n")
	}

	b.WriteString(styles.Hint.Render("Solve Pane — coming next; ctrl+r runs your submission once the sandbox lands") + "\n\n")

	switch s.Run {
	case RunPending:
		b.WriteString(styles.StatusPending.Render("running…"))
	case RunDone:
		if s.RunErr != nil {
			b.WriteString(styles.StatusError.Render(s.RunErr.Error()))
		} else {
			b.WriteString(styles.StatusReady.Render(s.Result))
		}
	}
	b.WriteString("\n\n" + styles.Hint.Render("ctrl+r run · esc back to modes · q quit"))

	return frame(width, b.String())
}

func frame(width int, content string) string {
	style := lipgloss.NewStyle().Padding(1, 2)
	if width > 0 {
		style = style.Width(width)
	}
	return style.Render(content)
}

func policySummary(p mode.Policy) string {
	timer := "no timer"
	if p.Timer.Enabled {
		dir := "↓"
		if p.Timer.CountsUp {
			dir = "↑"
		}
		timer = fmt.Sprintf("timer %s %s", dir, p.Timer.Duration)
	}
	hints := "hints: cheap"
	if !p.Hints.Cheap {
		hints = "hints: flagged"
	}
	coverage := "examples only"
	switch {
	case p.Coverage.IncludeStressSize:
		coverage = "examples + edge + stress ramp"
	case p.Coverage.IncludeEdgeCases:
		coverage = "examples + edge cases"
	}
	return styles.Hint.Render(fmt.Sprintf("%s   %s   tests: %s", timer, hints, coverage))
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
