package views

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"

	"dailydsa/internal/tui/components"
	"dailydsa/internal/tui/styles"
)

// Home is the launch screen: ASCII banner + horizontal mode picker, and
// nothing else. It is the only screen shown at startup — there is no
// separate splash to dismiss first — and it never blocks on the background
// prefetch; Statuses is filled in from internal/tui.Model as each mode's
// prefetch resolves, purely as a readiness dot, not a gate on interaction.
type Home struct {
	Picker   components.ModePicker
	Statuses map[string]components.Status

	// Language is the current preference (internal/language.Names),
	// shown as a small footer so it's visible without a separate settings
	// screen; internal/tui's "L" keybinding cycles and persists it.
	Language string
}

func NewHome() Home {
	statuses := make(map[string]components.Status, len(components.Modes))
	for _, m := range components.Modes {
		statuses[m.Mode] = components.StatusPending
	}
	return Home{Picker: components.NewModePicker(), Statuses: statuses}
}

func (h Home) View(width, height int) string {
	content := lipgloss.JoinVertical(lipgloss.Center,
		components.Banner(width),
		"",
		h.Picker.Render(width, h.Statuses),
		"",
		styles.Hint.Render(fmt.Sprintf("language: %s  ·  L to change", h.Language)),
	)
	if width <= 0 || height <= 0 {
		return content
	}
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, content)
}
