# claude-top

Real-time TUI for monitoring Claude Code sessions.

![claude-top screenshot](docs/screenshot.png)

## Overview

`claude-top` provides an htop-style interface for viewing active Claude Code sessions tracked by the [claude-tracker](https://github.com/brycehanscomb/claude-tracker) daemon. It displays session state, project name, directory, duration, and mode with live updates.

## Features

- **Real-time monitoring** - 1-second refresh rate (configurable)
- **State visualization** - Color-coded icons for each session state
- **Tmux integration** - Jump directly to a session's tmux pane
- **Stable sorting** - Sessions stay in place as states change
- **Keyboard navigation** - vim-style bindings

## Installation

### From Source

```bash
go install github.com/user/claude-top@latest
```

### From Binary

Download the latest release from the [releases page](https://github.com/user/claude-top/releases).

## Requirements

- [claude-tracker](https://github.com/user/claude-tracker) daemon running
- Go 1.21+ (for building from source)

## Usage

```bash
# Start monitoring (daemon must be running)
claude-top

# Use custom socket path
claude-top --socket /path/to/socket.sock

# Faster refresh rate (500ms)
claude-top --refresh 500

# Show version
claude-top version

# Show help
claude-top --help
```

## Keyboard Controls

| Key | Action |
|-----|--------|
| `↑` / `k` | Move cursor up |
| `↓` / `j` | Move cursor down |
| `g` | Jump to top |
| `G` | Jump to bottom |
| `Enter` | Jump to session's tmux pane |
| `q` / `Ctrl+C` | Quit |

## Session States

| Icon | State | Meaning |
|------|-------|---------|
| ● | thinking | Claude is processing |
| ▶ | tool_running | A tool is executing |
| ◐ | waiting_for_response | Awaiting user input |
| ⏸ | waiting_for_approval | Permission dialog shown |
| ? | waiting_for_clarification | Claude needs more info |
| … | idle | Session is idle |

## Shell Completion

Generate shell completion scripts for tab completion:

### Bash

```bash
# Add to ~/.bashrc or run once:
claude-top completion bash > /etc/bash_completion.d/claude-top
# Or on macOS with Homebrew:
claude-top completion bash > $(brew --prefix)/etc/bash_completion.d/claude-top
```

### Zsh

```bash
# Ensure completion is enabled:
echo "autoload -U compinit; compinit" >> ~/.zshrc

# Generate completion:
claude-top completion zsh > "${fpath[1]}/_claude-top"
```

### Fish

```bash
claude-top completion fish > ~/.config/fish/completions/claude-top.fish
```

## Configuration

`claude-top` uses command-line flags only (no config file).

| Flag | Default | Description |
|------|---------|-------------|
| `--socket` | `~/.claude-tracker/claude-tracker.sock` | Path to daemon socket |
| `--refresh` | `1000` | Refresh interval in ms |

## Troubleshooting

### "Cannot connect to claude-tracker daemon"

The claude-tracker daemon isn't running. Start it with:

```bash
claude-tracker daemon
```

### "No tmux pane for this session"

The selected session is running in "hooks_only" mode (not inside tmux), so there's no pane to jump to.

### Sessions not appearing

1. Check the daemon is running: `claude-tracker status`
2. Verify Claude Code hooks are configured in `~/.claude/settings.json`
3. Check socket path matches between claude-tracker and claude-top

## Development

```bash
# Clone
git clone https://github.com/user/claude-top
cd claude-top

# Build
go build -o claude-top

# Test
go test ./...

# Run
./claude-top
```

## License

MIT
