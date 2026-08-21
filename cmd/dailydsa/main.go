// Command dailydsa is the TUI entrypoint — the app the user opens every
// morning. Home (the ASCII banner + horizontal mode picker) renders
// immediately on launch; see internal/tui's package doc for how the
// background prefetch and run-trigger are wired.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"dailydsa/internal/app"
	"dailydsa/internal/tui"
)

func main() {
	dbPath := flag.String("db", "data/dailydsa.db", "path to the local SQLite database")
	flag.Parse()

	ctx := context.Background()
	a, err := app.New(ctx, app.Config{DBPath: *dbPath})
	if err != nil {
		fmt.Fprintln(os.Stderr, "dailydsa:", err)
		os.Exit(1)
	}
	defer a.Close()

	if _, err := tea.NewProgram(tui.New(a), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "dailydsa:", err)
		os.Exit(1)
	}
}
