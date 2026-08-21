package components

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"

	"dailydsa/internal/mode"
	"dailydsa/internal/tui/styles"
)

// ModeItem is one selectable entry in the horizontal mode picker.
type ModeItem struct {
	Mode  string // mode.NameArena etc. — also the key into a prefetch/status map
	Icon  string
	Blurb string
}

// Modes is the fixed, ordered set of practice modes shown on Home. Order
// mirrors the chess framing in DailyDSA.md: warm-up -> full game -> study
// -> theory.
var Modes = []ModeItem{
	{Mode: mode.NameBlitz, Icon: "⚡", Blurb: "Quick, hint-forward warm-up — pace, not punishment."},
	{Mode: mode.NameArena, Icon: "🏟", Blurb: "The full timed game — wide test coverage, hints flagged."},
	{Mode: mode.NameRefine, Icon: "♟", Blurb: "Revisit a past solve. Beat your own complexity."},
	{Mode: mode.NameDojo, Icon: "🧘", Blurb: "No timer — learn the pattern before you play it."},
}

// Status is the background prefetch's readiness for one mode, shown as a
// small dot next to it so picking a mode never feels like it just kicked
// off fresh work.
type Status int

const (
	StatusPending Status = iota
	StatusReady
	StatusError
)

// ModePicker is a horizontal, always-interactive selector: no submenu to
// step into first — arrow keys move the highlight, enter starts solving
// immediately with whatever the background prefetch already has ready.
type ModePicker struct {
	Selected int
}

func NewModePicker() ModePicker { return ModePicker{} }

func (p ModePicker) Current() ModeItem { return Modes[p.Selected] }

func (p ModePicker) Next() ModePicker {
	p.Selected = (p.Selected + 1) % len(Modes)
	return p
}

func (p ModePicker) Prev() ModePicker {
	p.Selected = (p.Selected - 1 + len(Modes)) % len(Modes)
	return p
}

func (p ModePicker) Select(i int) ModePicker {
	if i >= 0 && i < len(Modes) {
		p.Selected = i
	}
	return p
}

// Render draws the horizontal strip, the highlighted mode's blurb, and the
// keybinding hint line, all centered to width.
func (p ModePicker) Render(width int, statuses map[string]Status) string {
	cells := make([]string, len(Modes))
	for i, m := range Modes {
		label := fmt.Sprintf("%s %s %s", m.Icon, m.Mode, dot(statuses[m.Mode]))
		style := styles.ModeIdle
		if i == p.Selected {
			style = styles.ModeSelectedFor(m.Mode)
		}
		cells[i] = style.Render(label)
	}
	row := lipgloss.JoinHorizontal(lipgloss.Top, cells...)
	blurb := styles.Blurb.Render(p.Current().Blurb)
	hint := styles.Hint.Render("← → select · 1-4 jump · enter start solving · q quit")

	block := lipgloss.JoinVertical(lipgloss.Center, row, "", blurb, "", hint)
	if width <= 0 {
		return block
	}
	return lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(block)
}

func dot(s Status) string {
	switch s {
	case StatusReady:
		return styles.StatusReady.Render("●")
	case StatusError:
		return styles.StatusError.Render("●")
	default:
		return styles.StatusPending.Render("○")
	}
}
