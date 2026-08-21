package styles

import (
	"github.com/charmbracelet/lipgloss"

	"dailydsa/internal/mode"
)

// Palette. Kept small on purpose — one accent, one muted tone for
// secondary text, plus a per-mode accent so the horizontal picker on Home
// reads as four distinct choices rather than four identical pills.
var (
	Accent = lipgloss.Color("#5FD7A7")
	Muted  = lipgloss.Color("#6C7086")
	Fg     = lipgloss.Color("#E6E6E6")
	Bg     = lipgloss.Color("#1E1E2E")

	warn = lipgloss.Color("#F5C359")
	bad  = lipgloss.Color("#E86671")
)

// modeAccent gives each mode its own selected-highlight color, loosely
// matching its chess framing: amber warm-up, red-hot full game, violet
// study, blue calm theory.
var modeAccent = map[string]lipgloss.Color{
	mode.NameBlitz:  warn,
	mode.NameArena:  bad,
	mode.NameRefine: lipgloss.Color("#B48EAD"),
	mode.NameDojo:   lipgloss.Color("#5FAFE4"),
}

var (
	Banner  = lipgloss.NewStyle().Foreground(Accent).Bold(true)
	Tagline = lipgloss.NewStyle().Foreground(Muted).Italic(true)

	ModeIdle = lipgloss.NewStyle().Foreground(Muted).Padding(0, 2)
	Blurb    = lipgloss.NewStyle().Foreground(Fg)
	Hint     = lipgloss.NewStyle().Foreground(Muted)

	StatusPending = lipgloss.NewStyle().Foreground(warn)
	StatusReady   = lipgloss.NewStyle().Foreground(Accent)
	StatusError   = lipgloss.NewStyle().Foreground(bad)
)

// ModeSelectedFor is the highlighted-pill style for one mode's picker cell,
// colored by modeAccent so the four options stay visually distinct.
func ModeSelectedFor(modeName string) lipgloss.Style {
	c, ok := modeAccent[modeName]
	if !ok {
		c = Accent
	}
	return lipgloss.NewStyle().Foreground(Bg).Background(c).Bold(true).Padding(0, 2)
}
