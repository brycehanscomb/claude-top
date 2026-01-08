package tmux

import (
	"os"
	"os/exec"
)

// SelectPane switches to the specified tmux pane
func SelectPane(pane string) error {
	// Use switch-client to handle panes in different windows/sessions
	cmd := exec.Command("tmux", "switch-client", "-t", pane)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// InTmux returns true if running inside a tmux session
func InTmux() bool {
	return os.Getenv("TMUX") != ""
}
