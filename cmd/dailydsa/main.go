// Command dailydsa is the TUI entrypoint — the app the user opens every
// morning. Currently a minimal placeholder (see internal/tui) while the
// domain packages and seed pipeline are built out first.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"dailydsa/internal/tui"
)

func main() {
	if _, err := tea.NewProgram(tui.New()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "dailydsa:", err)
		os.Exit(1)
	}
}
