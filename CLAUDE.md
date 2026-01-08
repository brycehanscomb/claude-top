# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`claude-top` is a real-time TUI (terminal user interface) for monitoring Claude Code sessions. It provides an htop-style interface displaying session state, project name, directory, duration, and mode with live updates. It connects to a `claude-tracker` daemon via Unix socket.

## Build & Development Commands

```bash
# Build
go build -o claude-top

# Run tests
go test ./...

# Run single test
go test ./internal/ui -run TestModelUpdate

# Run with verbose output
go test -v ./...

# Run the application
./claude-top
```

## Architecture

```
main.go              # Entry point, sets version and calls cmd.Execute()
cmd/
  root.go            # Cobra CLI setup, flags (--socket, --refresh), launches TUI
  completion.go      # Shell completion command (bash/zsh/fish/powershell)
internal/
  client/            # HTTP-over-Unix-socket client to claude-tracker daemon
  model/             # Session data model and sorting
  ui/                # Bubble Tea TUI (app.go: Model/Update/View, styles.go: lipgloss styling)
  tmux/              # Tmux pane selection for "jump to session" feature
```

### Key Patterns

- **Bubble Tea architecture**: The UI follows the Elm architecture with `Model`, `Init`, `Update`, and `View` methods in `internal/ui/app.go`
- **Unix socket communication**: Client uses HTTP over Unix domain socket (not TCP) to fetch sessions from the daemon
- **Message types**: `tickMsg` for refresh, `sessionsMsg` for data updates, `clearMessageMsg` for temporary notifications

### Dependencies

- `github.com/charmbracelet/bubbletea` - TUI framework
- `github.com/charmbracelet/lipgloss` - Terminal styling
- `github.com/charmbracelet/bubbles` - TUI components
- `github.com/spf13/cobra` - CLI framework

## Session States

The UI displays color-coded icons for session states: `thinking`, `tool_running`, `waiting_for_response`, `waiting_for_approval`, `waiting_for_clarification`, `waiting_for_input`, `idle`. State styling is defined in `internal/ui/styles.go`.
