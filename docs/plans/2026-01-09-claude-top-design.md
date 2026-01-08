# claude-top Design

A real-time TUI for monitoring Claude Code sessions tracked by claude-tracker.

## Overview

**claude-top** is a standalone Go binary providing an htop-style interface for viewing active Claude Code sessions. It connects to the claude-tracker daemon via Unix socket and displays session state, project info, and timing data with 1-second refresh.

## Display

### Main View Layout

```
┌─ claude-top ───────────────────────────────────────────────────────────────┐
│                                                                            │
│  STATE                  PROJECT           DIRECTORY          DURATION MODE │
│▸ ● thinking             claude-tracker    ~/Dev/claude-tra…  45m 22s  tmux │
│  ◐ waiting_for_response my-website        ~/Dev/my-website   1h 12m   tmux │
│  ▶ tool_running         api-server        ~/Work/api-server  23m 05s  hook │
│  ⏸ waiting_for_approval data-pipeline     ~/Dev/data-pipe…   2h 01m   tmux │
│                                                                            │
│                                                                            │
│                                                                            │
├────────────────────────────────────────────────────────────────────────────┤
│  4 active  │  thinking: 1  tool: 1  waiting: 2       ↑↓ select  ⏎ jump  q quit │
└────────────────────────────────────────────────────────────────────────────┘
```

### State Icons & Colors

| State | Icon | Color |
|-------|------|-------|
| thinking | ● | cyan (animated pulse) |
| tool_running | ▶ | yellow |
| waiting_for_response | ◐ | green |
| waiting_for_approval | ⏸ | red/orange |
| waiting_for_clarification | ? | magenta |
| idle | … | dim gray |

Selected row highlighted with `▸` cursor and background color. Columns auto-size to terminal width, truncating directory paths as needed.

## Architecture

```
┌─────────────────┐       HTTP/Unix Socket       ┌──────────────────────┐
│   claude-top    │  ──────────────────────────▶ │  claude-tracker      │
│                 │    GET /sessions?active=true │  daemon              │
│  ┌───────────┐  │  ◀────────────────────────── │                      │
│  │ Model     │  │         JSON response        └──────────────────────┘
│  │ - sessions│  │
│  │ - cursor  │  │
│  └───────────┘  │
│       │         │
│       ▼         │
│  ┌───────────┐  │
│  │ View      │  │
│  │ (render)  │  │
│  └───────────┘  │
└─────────────────┘
```

### Bubble Tea Flow

1. **Init** - Start ticker (1s interval), make initial API call
2. **Update** - On tick: fetch sessions, update model. On keypress: handle navigation/actions
3. **View** - Render table from model state

### Session Struct

```go
type Session struct {
    ID             string    `json:"id"`
    State          string    `json:"state"`
    ProjectName    string    `json:"project_name"`
    WorkingDir     string    `json:"working_dir"`
    Mode           string    `json:"mode"`
    TmuxPane       string    `json:"tmux_pane"`
    StartedAt      time.Time `json:"started_at"`
    StateUpdatedAt time.Time `json:"state_updated_at"`
}
```

## Interactions

### Navigation

- `↑` / `k` - Move cursor up
- `↓` / `j` - Move cursor down
- `g` - Jump to top
- `G` - Jump to bottom

### Actions

- `Enter` - Jump to selected session's tmux pane (runs `tmux select-pane -t <pane>`)
- `q` / `Ctrl+C` - Quit

### Jump-to-pane Behavior

- Only works if session has a `tmux_pane` value (mode is "tmux")
- If session is "hooks_only" mode, show brief message: "No tmux pane for this session"
- After jumping, claude-top exits

### Error States

- **Daemon not running:** Full-screen message "claude-tracker daemon not running. Start with: claude-tracker daemon"
- **Connection lost:** Show error in footer, keep retrying every tick
- **No sessions:** Show "No active sessions" centered in the table area

### Sorting

Sessions sorted by `started_at` ascending (oldest session at top). This keeps the list stable - sessions stay in the same position regardless of state changes. New sessions appear at the bottom.

## CLI Interface

### Usage

```bash
claude-top [flags]
```

### Flags

```
--socket PATH    Path to claude-tracker socket
                 (default: ~/.claude-tracker/claude-tracker.sock)

--refresh MS     Refresh interval in milliseconds
                 (default: 1000)

--version        Print version and exit

--help           Print help and exit
```

### Exit Codes

- `0` - Normal exit (quit or jumped to pane)
- `1` - Error (couldn't connect, invalid flags)

## Project Structure

```
claude-top/
├── main.go              # Entry point, CLI parsing
├── internal/
│   ├── client/
│   │   └── client.go    # Unix socket HTTP client
│   ├── model/
│   │   └── session.go   # Session struct
│   └── ui/
│       ├── app.go       # Bubble Tea model/update/view
│       ├── table.go     # Table rendering logic
│       └── styles.go    # Lip Gloss styles
├── go.mod
├── go.sum
└── README.md
```

## Dependencies

```
github.com/charmbracelet/bubbletea   # TUI framework
github.com/charmbracelet/lipgloss    # Styling
github.com/charmbracelet/bubbles     # Table, spinner components
github.com/spf13/pflag               # CLI flags
```

## Out of Scope (v1)

- Configurable sorting/columns
- Session filtering
- Historical/ended sessions view
- Config file
