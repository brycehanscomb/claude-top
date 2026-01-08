package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"github.com/user/claude-top/internal/client"
	"github.com/user/claude-top/internal/ui"
)

var (
	version = "dev"

	socketPath string
	refreshMs  int
)

func defaultSocketPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claude-tracker", "claude-tracker.sock")
}

var rootCmd = &cobra.Command{
	Use:   "claude-top",
	Short: "Real-time TUI for monitoring Claude Code sessions",
	Long: `claude-top provides an htop-style interface for viewing active Claude Code
sessions tracked by the claude-tracker daemon.

It displays session state, project name, directory, duration, and mode,
with live updates and the ability to jump directly to a session's tmux pane.`,
	Example: `  # Start monitoring
  claude-top

  # Use custom socket path
  claude-top --socket /tmp/my-tracker.sock

  # Faster refresh rate
  claude-top --refresh 500`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := client.New(socketPath)

		m := ui.NewModel(c)
		if refreshMs != 1000 {
			m = m.WithRefresh(time.Duration(refreshMs) * time.Millisecond)
		}

		p := tea.NewProgram(m, tea.WithAltScreen())
		_, err := p.Run()
		return err
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("claude-top %s\n", version)
	},
}

func init() {
	rootCmd.Flags().StringVar(&socketPath, "socket", defaultSocketPath(),
		"Path to claude-tracker Unix socket")
	rootCmd.Flags().IntVar(&refreshMs, "refresh", 1000,
		"Refresh interval in milliseconds")

	rootCmd.AddCommand(versionCmd)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func SetVersion(v string) {
	version = v
}
