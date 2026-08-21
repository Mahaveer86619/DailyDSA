package views

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"dailydsa/internal/problem"
	"dailydsa/internal/tui/styles"
)

// DojoIntakeStage is where the user is in setting up (or skipping) a
// personalized Dojo course.
type DojoIntakeStage int

const (
	DojoAskTimeframe DojoIntakeStage = iota // "want a timeframe? y/n"
	DojoCollecting                          // filling in days/minutes/target
	DojoPlanning                            // AI call in flight
	DojoPlanFailed                          // AI call failed
)

// DojoIntake is the screen shown the first time a course-less Dojo Mode is
// picked (and again once a plan finishes): ask whether the student has a
// deadline to work backward from, and if so, turn it into a day-by-day
// plan via internal/app.PlanDojoCourse.
type DojoIntake struct {
	Stage DojoIntakeStage

	Days    textinput.Model
	Minutes textinput.Model
	Target  textinput.Model
	Focus   int // index into {Days, Minutes, Target}

	Err string // validation error, or the plan-failure message
}

func NewDojoIntake() DojoIntake {
	days := textinput.New()
	days.Placeholder = "e.g. 30"
	days.CharLimit = 4
	days.Width = 10
	days.Focus()

	minutes := textinput.New()
	minutes.Placeholder = "optional, e.g. 45"
	minutes.CharLimit = 4
	minutes.Width = 10

	target := textinput.New()
	target.Placeholder = `optional, e.g. "Google interview" or "weak on DP"`
	target.CharLimit = 80
	target.Width = 40

	return DojoIntake{Days: days, Minutes: minutes, Target: target}
}

// FocusField moves keyboard focus to input i (0=Days, 1=Minutes, 2=Target).
func (d DojoIntake) FocusField(i int) DojoIntake {
	d.Days.Blur()
	d.Minutes.Blur()
	d.Target.Blur()
	d.Focus = ((i % 3) + 3) % 3
	switch d.Focus {
	case 0:
		d.Days.Focus()
	case 1:
		d.Minutes.Focus()
	case 2:
		d.Target.Focus()
	}
	return d
}

func (d DojoIntake) NextField() DojoIntake { return d.FocusField(d.Focus + 1) }
func (d DojoIntake) PrevField() DojoIntake { return d.FocusField(d.Focus - 1) }

// UpdateFocused forwards msg to whichever input currently has focus — the
// only way keystrokes reach a textinput.Model.
func (d DojoIntake) UpdateFocused(msg tea.Msg) (DojoIntake, tea.Cmd) {
	var cmd tea.Cmd
	switch d.Focus {
	case 0:
		d.Days, cmd = d.Days.Update(msg)
	case 1:
		d.Minutes, cmd = d.Minutes.Update(msg)
	case 2:
		d.Target, cmd = d.Target.Update(msg)
	}
	return d, cmd
}

// ParseRequest validates the form and builds the PlanRequest
// internal/app.PlanDojoCourse takes. Days is required and must be
// positive; Minutes/Target are optional.
func (d DojoIntake) ParseRequest() (problem.PlanRequest, error) {
	days, err := strconv.Atoi(strings.TrimSpace(d.Days.Value()))
	if err != nil || days <= 0 {
		return problem.PlanRequest{}, fmt.Errorf("enter a positive number of days")
	}
	minutes := 0
	if v := strings.TrimSpace(d.Minutes.Value()); v != "" {
		minutes, err = strconv.Atoi(v)
		if err != nil || minutes < 0 {
			return problem.PlanRequest{}, fmt.Errorf("minutes/day must be a number")
		}
	}
	return problem.PlanRequest{Days: days, MinutesPerDay: minutes, Target: strings.TrimSpace(d.Target.Value())}, nil
}

func (d DojoIntake) View(width, height int) string {
	var b strings.Builder
	b.WriteString(styles.Banner.Render("Dojo Mode") + "\n\n")

	switch d.Stage {
	case DojoAskTimeframe:
		if d.Err != "" {
			b.WriteString(styles.StatusReady.Render(d.Err) + "\n\n")
		}
		b.WriteString(styles.Blurb.Render("Set a target timeframe for your Dojo course?") + "\n\n")
		b.WriteString(styles.Hint.Render("y plan with AI · n just give me today's topic · esc back to modes"))

	case DojoCollecting:
		b.WriteString(styles.Blurb.Render("Days to complete the course:") + "\n  " + d.Days.View() + "\n\n")
		b.WriteString(styles.Blurb.Render("Minutes per day (optional):") + "\n  " + d.Minutes.View() + "\n\n")
		b.WriteString(styles.Blurb.Render("Target (optional):") + "\n  " + d.Target.View() + "\n\n")
		if d.Err != "" {
			b.WriteString(styles.StatusError.Render(d.Err) + "\n\n")
		}
		b.WriteString(styles.Hint.Render("tab/shift+tab move · enter submit · esc back to modes"))

	case DojoPlanning:
		b.WriteString(styles.StatusPending.Render("planning your course with AI…") + "\n\n")
		b.WriteString(styles.Hint.Render("esc to stop waiting and continue without a plan"))

	case DojoPlanFailed:
		b.WriteString(styles.StatusError.Render(d.Err) + "\n\n")
		b.WriteString(styles.Hint.Render("any key to continue Dojo without a plan · esc back to modes"))
	}

	return frame(width, b.String())
}
