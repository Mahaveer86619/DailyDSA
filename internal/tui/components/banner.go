package components

import (
	"github.com/charmbracelet/lipgloss"

	"dailydsa/internal/tui/styles"
)

// Wordmark is the block-letter "DAILYDSA" ASCII banner shown at the top of
// the Home screen — the first thing the user sees on launch, no splash
// screen to dismiss first. It's a plain literal rather than generated at
// runtime; see scripts/ if it ever needs regenerating from the pixel font.

const Wordmark = `
/$$$$$$$            /$$ /$$                 /$$$$$$$   /$$$$$$   /$$$$$$ 
| $$__  $$          |__/| $$                | $$__  $$ /$$__  $$ /$$__  $$
| $$  \ $$  /$$$$$$  /$$| $$ /$$   /$$      | $$  \ $$| $$  \__/| $$  \ $$
| $$  | $$ |____  $$| $$| $$| $$  | $$      | $$  | $$|  $$$$$$ | $$$$$$$$
| $$  | $$  /$$$$$$$| $$| $$| $$  | $$      | $$  | $$ \____  $$| $$__  $$
| $$  | $$ /$$__  $$| $$| $$| $$  | $$      | $$  | $$ /$$  \ $$| $$  | $$
| $$$$$$$/|  $$$$$$$| $$| $$|  $$$$$$$      | $$$$$$$/|  $$$$$$/| $$  | $$
|_______/  \_______/|__/|__/ \____  $$      |_______/  \______/ |__/  |__/
                            /$$  | $$                                    
                           |  $$$$$$/                                    
                            \______/                                     
`

// Banner renders the wordmark plus a tagline, centered to width. width <= 0
// (not yet known from a WindowSizeMsg) skips centering rather than guessing.
func Banner(width int) string {
	block := lipgloss.JoinVertical(lipgloss.Center,
		styles.Banner.Render(Wordmark),
		styles.Tagline.Render("terminal-native DSA practice"),
	)
	if width <= 0 {
		return block
	}
	return lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(block)
}
