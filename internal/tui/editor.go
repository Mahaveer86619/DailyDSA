package tui

import (
	"os"
	"os/exec"
)

// editorCmd resolves which terminal editor gets the terminal handed to for
// the Solve Pane: Neovim first (the intended "neovim mode" experience),
// then $EDITOR, then plain vim. Whichever it picks runs via
// tea.ExecProcess (see model.go's openEditor), which suspends the Bubble
// Tea program and hands it the real terminal — full, real editor
// keybindings, not a reimplementation of them.
func editorCmd(path string) *exec.Cmd {
	bin := "nvim"
	if _, err := exec.LookPath(bin); err != nil {
		if e := os.Getenv("EDITOR"); e != "" {
			bin = e
		} else if _, err := exec.LookPath("vim"); err == nil {
			bin = "vim"
		}
	}
	return exec.Command(bin, path)
}
