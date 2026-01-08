package tmux

import (
	"os"
	"os/exec"
)

// SelectPane switches to the specified tmux pane
func SelectPane(pane string) error {
	cmd := exec.Command("tmux", "select-pane", "-t", pane)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// InTmux returns true if running inside a tmux session
func InTmux() bool {
	return os.Getenv("TMUX") != ""
}
