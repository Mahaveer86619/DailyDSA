package app

// Command is a top-level action the TUI/CLI can dispatch, independent of
// which view triggered it (keybinding, command palette, CLI flag). Kept as
// plain string constants for now rather than a framework — internal/tui
// wires these to bubbletea messages once the TUI exists.
type Command string

const (
	CmdNextProblem Command = "next"    // assisted-order: serve the next problem
	CmdStartArena  Command = "arena"   // start an Arena Mode session
	CmdStartBlitz  Command = "blitz"   // start a Blitz Mode session
	CmdStartRefine Command = "refine"  // start a Refine Mode session on a past attempt
	CmdStartDojo   Command = "dojo"    // start a Dojo Mode walkthrough
	CmdPlan        Command = "plan"    // Timeframe Planner
	CmdHistory     Command = "history" // open the History log / Grind Grid
)
