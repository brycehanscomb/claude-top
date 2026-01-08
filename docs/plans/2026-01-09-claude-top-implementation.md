# claude-top Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a real-time TUI for monitoring Claude Code sessions via claude-tracker daemon.

**Architecture:** Bubble Tea TUI polling a Unix socket HTTP API every 1s. Model holds sessions + cursor state, View renders table with state icons, Update handles ticks and keypresses.

**Tech Stack:** Go 1.21+, Bubble Tea, Lip Gloss, Bubbles (table), Cobra (CLI + completions)

---

### Task 1: Project Scaffolding

**Files:**
- Create: `go.mod`
- Create: `main.go`

**Step 1: Initialize Go module**

Run:
```bash
cd ~/Dev/claude-top && go mod init github.com/user/claude-top
```

**Step 2: Create minimal main.go**

```go
package main

import "fmt"

func main() {
	fmt.Println("claude-top")
}
```

**Step 3: Verify it compiles and runs**

Run: `go build -o claude-top && ./claude-top`
Expected: Prints "claude-top"

**Step 4: Commit**

```bash
git add go.mod main.go
git commit -m "chore: initialize Go module with minimal main"
```

---

### Task 2: Session Model

**Files:**
- Create: `internal/model/session.go`
- Create: `internal/model/session_test.go`

**Step 1: Write test for session parsing**

```go
package model

import (
	"encoding/json"
	"testing"
	"time"
)

func TestSessionUnmarshal(t *testing.T) {
	data := `{
		"id": "sess_abc123",
		"state": "thinking",
		"project_name": "my-project",
		"working_dir": "/home/user/my-project",
		"mode": "tmux",
		"tmux_pane": "%5",
		"started_at": "2026-01-09T10:00:00Z",
		"state_updated_at": "2026-01-09T10:05:00Z"
	}`

	var s Session
	err := json.Unmarshal([]byte(data), &s)
	if err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if s.ID != "sess_abc123" {
		t.Errorf("ID = %q, want %q", s.ID, "sess_abc123")
	}
	if s.State != "thinking" {
		t.Errorf("State = %q, want %q", s.State, "thinking")
	}
	if s.ProjectName != "my-project" {
		t.Errorf("ProjectName = %q, want %q", s.ProjectName, "my-project")
	}
	if s.TmuxPane != "%5" {
		t.Errorf("TmuxPane = %q, want %q", s.TmuxPane, "%5")
	}
}

func TestSessionDuration(t *testing.T) {
	s := Session{
		StartedAt: time.Now().Add(-1 * time.Hour),
	}
	d := s.Duration()
	if d < 59*time.Minute || d > 61*time.Minute {
		t.Errorf("Duration = %v, want ~1h", d)
	}
}

func TestSessionsSortByStartedAt(t *testing.T) {
	now := time.Now()
	sessions := []Session{
		{ID: "c", StartedAt: now.Add(-1 * time.Hour)},
		{ID: "a", StartedAt: now.Add(-3 * time.Hour)},
		{ID: "b", StartedAt: now.Add(-2 * time.Hour)},
	}

	SortByStartedAt(sessions)

	if sessions[0].ID != "a" || sessions[1].ID != "b" || sessions[2].ID != "c" {
		t.Errorf("sort order wrong: got %s, %s, %s", sessions[0].ID, sessions[1].ID, sessions[2].ID)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/model/...`
Expected: FAIL - package/types not defined

**Step 3: Implement session model**

```go
package model

import (
	"sort"
	"time"
)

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

func (s Session) Duration() time.Duration {
	return time.Since(s.StartedAt)
}

func (s Session) HasTmuxPane() bool {
	return s.TmuxPane != ""
}

func SortByStartedAt(sessions []Session) {
	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].StartedAt.Before(sessions[j].StartedAt)
	})
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/model/...`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/model/
git commit -m "feat: add Session model with JSON parsing and sorting"
```

---

### Task 3: Unix Socket HTTP Client

**Files:**
- Create: `internal/client/client.go`
- Create: `internal/client/client_test.go`

**Step 1: Write test for client**

```go
package client

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/user/claude-top/internal/model"
)

func TestClientFetchSessions(t *testing.T) {
	// Create temp socket
	tmpDir, err := os.MkdirTemp("", "claude-top-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	socketPath := filepath.Join(tmpDir, "test.sock")

	// Start mock server
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	mockSessions := []model.Session{
		{ID: "sess_1", State: "thinking", ProjectName: "proj1"},
		{ID: "sess_2", State: "idle", ProjectName: "proj2"},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/sessions", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("active") != "true" {
			t.Error("expected active=true query param")
		}
		json.NewEncoder(w).Encode(mockSessions)
	})

	server := &http.Server{Handler: mux}
	go server.Serve(listener)
	defer server.Close()

	// Test client
	c := New(socketPath)
	sessions, err := c.FetchActiveSessions()
	if err != nil {
		t.Fatalf("FetchActiveSessions failed: %v", err)
	}

	if len(sessions) != 2 {
		t.Errorf("got %d sessions, want 2", len(sessions))
	}
	if sessions[0].ID != "sess_1" {
		t.Errorf("first session ID = %q, want %q", sessions[0].ID, "sess_1")
	}
}

func TestClientConnectionError(t *testing.T) {
	c := New("/nonexistent/socket.sock")
	_, err := c.FetchActiveSessions()
	if err == nil {
		t.Error("expected error for nonexistent socket")
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/client/...`
Expected: FAIL - package not defined

**Step 3: Implement client**

```go
package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/user/claude-top/internal/model"
)

type Client struct {
	socketPath string
	httpClient *http.Client
}

func New(socketPath string) *Client {
	return &Client{
		socketPath: socketPath,
		httpClient: &http.Client{
			Transport: &http.Transport{
				DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
					var d net.Dialer
					return d.DialContext(ctx, "unix", socketPath)
				},
			},
			Timeout: 5 * time.Second,
		},
	}
}

func (c *Client) FetchActiveSessions() ([]model.Session, error) {
	resp, err := c.httpClient.Get("http://localhost/sessions?active=true")
	if err != nil {
		return nil, fmt.Errorf("failed to connect to daemon: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	var sessions []model.Session
	if err := json.NewDecoder(resp.Body).Decode(&sessions); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return sessions, nil
}

func (c *Client) SocketPath() string {
	return c.socketPath
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/client/...`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/client/
git commit -m "feat: add Unix socket HTTP client for claude-tracker API"
```

---

### Task 4: UI Styles

**Files:**
- Create: `internal/ui/styles.go`

**Step 1: Add Lip Gloss dependency**

Run: `go get github.com/charmbracelet/lipgloss`

**Step 2: Create styles**

```go
package ui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	ColorThinking     = lipgloss.Color("86")  // Cyan
	ColorToolRunning  = lipgloss.Color("220") // Yellow
	ColorWaiting      = lipgloss.Color("78")  // Green
	ColorApproval     = lipgloss.Color("196") // Red
	ColorClarify      = lipgloss.Color("213") // Magenta
	ColorIdle         = lipgloss.Color("240") // Gray
	ColorSelected     = lipgloss.Color("62")  // Purple background
	ColorHeader       = lipgloss.Color("63")  // Purple
	ColorDim          = lipgloss.Color("240") // Dim gray

	// Styles
	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorHeader).
			PaddingLeft(1)

	SelectedRowStyle = lipgloss.NewStyle().
				Background(ColorSelected).
				Foreground(lipgloss.Color("255"))

	NormalRowStyle = lipgloss.NewStyle().
			PaddingLeft(1)

	FooterStyle = lipgloss.NewStyle().
			Foreground(ColorDim).
			BorderTop(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(ColorDim)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	HelpStyle = lipgloss.NewStyle().
			Foreground(ColorDim)
)

// StateIcon returns the icon and color for a session state
func StateIcon(state string) (icon string, color lipgloss.Color) {
	switch state {
	case "thinking":
		return "●", ColorThinking
	case "tool_running":
		return "▶", ColorToolRunning
	case "waiting_for_response":
		return "◐", ColorWaiting
	case "waiting_for_approval":
		return "⏸", ColorApproval
	case "waiting_for_clarification", "waiting_for_elicitation":
		return "?", ColorClarify
	case "waiting_for_input":
		return "…", ColorWaiting
	case "idle":
		return "…", ColorIdle
	default:
		return "○", ColorDim
	}
}
```

**Step 3: Commit**

```bash
git add internal/ui/styles.go go.mod go.sum
git commit -m "feat: add Lip Gloss styles and state icons"
```

---

### Task 5: Bubble Tea App Model

**Files:**
- Create: `internal/ui/app.go`
- Create: `internal/ui/app_test.go`

**Step 1: Add Bubble Tea dependencies**

Run: `go get github.com/charmbracelet/bubbletea github.com/charmbracelet/bubbles`

**Step 2: Write test for model**

```go
package ui

import (
	"testing"
	"time"

	"github.com/user/claude-top/internal/model"
)

func TestModelCursorBounds(t *testing.T) {
	m := Model{
		sessions: []model.Session{
			{ID: "1"}, {ID: "2"}, {ID: "3"},
		},
		cursor: 0,
	}

	// Move down
	m = m.moveCursor(1)
	if m.cursor != 1 {
		t.Errorf("cursor = %d, want 1", m.cursor)
	}

	// Move down to end
	m = m.moveCursor(1)
	m = m.moveCursor(1)
	if m.cursor != 2 {
		t.Errorf("cursor = %d, want 2 (clamped)", m.cursor)
	}

	// Move up past start
	m = m.moveCursor(-1)
	m = m.moveCursor(-1)
	m = m.moveCursor(-1)
	if m.cursor != 0 {
		t.Errorf("cursor = %d, want 0 (clamped)", m.cursor)
	}
}

func TestModelSelectedSession(t *testing.T) {
	m := Model{
		sessions: []model.Session{
			{ID: "1", TmuxPane: "%1"},
			{ID: "2", TmuxPane: ""},
		},
		cursor: 0,
	}

	s := m.SelectedSession()
	if s == nil || s.ID != "1" {
		t.Error("expected session 1")
	}

	m.cursor = 1
	s = m.SelectedSession()
	if s == nil || s.ID != "2" {
		t.Error("expected session 2")
	}

	// Empty sessions
	m.sessions = nil
	s = m.SelectedSession()
	if s != nil {
		t.Error("expected nil for empty sessions")
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{30 * time.Second, "0m 30s"},
		{90 * time.Second, "1m 30s"},
		{3600 * time.Second, "1h 00m"},
		{3661 * time.Second, "1h 01m"},
		{7200 * time.Second, "2h 00m"},
	}

	for _, tt := range tests {
		got := formatDuration(tt.d)
		if got != tt.want {
			t.Errorf("formatDuration(%v) = %q, want %q", tt.d, got, tt.want)
		}
	}
}
```

**Step 3: Run test to verify it fails**

Run: `go test ./internal/ui/...`
Expected: FAIL - types not defined

**Step 4: Implement app model**

```go
package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/user/claude-top/internal/client"
	"github.com/user/claude-top/internal/model"
)

type Model struct {
	client   *client.Client
	sessions []model.Session
	cursor   int
	width    int
	height   int
	err      error
	quitting bool
	message  string // Temporary message (e.g., "No tmux pane")
}

type tickMsg time.Time
type sessionsMsg struct {
	sessions []model.Session
	err      error
}
type clearMessageMsg struct{}

func NewModel(c *client.Client) Model {
	return Model{
		client: c,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(tickCmd(), fetchSessionsCmd(m.client))
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func fetchSessionsCmd(c *client.Client) tea.Cmd {
	return func() tea.Msg {
		sessions, err := c.FetchActiveSessions()
		return sessionsMsg{sessions: sessions, err: err}
	}
}

func clearMessageCmd() tea.Cmd {
	return tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
		return clearMessageMsg{}
	})
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		return m, tea.Batch(tickCmd(), fetchSessionsCmd(m.client))

	case sessionsMsg:
		m.err = msg.err
		if msg.err == nil {
			m.sessions = msg.sessions
			model.SortByStartedAt(m.sessions)
			// Clamp cursor if sessions were removed
			if m.cursor >= len(m.sessions) && len(m.sessions) > 0 {
				m.cursor = len(m.sessions) - 1
			}
		}
		return m, nil

	case clearMessageMsg:
		m.message = ""
		return m, nil
	}

	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Quit):
		m.quitting = true
		return m, tea.Quit

	case key.Matches(msg, keys.Up):
		m = m.moveCursor(-1)
		return m, nil

	case key.Matches(msg, keys.Down):
		m = m.moveCursor(1)
		return m, nil

	case key.Matches(msg, keys.Top):
		m.cursor = 0
		return m, nil

	case key.Matches(msg, keys.Bottom):
		if len(m.sessions) > 0 {
			m.cursor = len(m.sessions) - 1
		}
		return m, nil

	case key.Matches(msg, keys.Enter):
		return m.jumpToPane()
	}

	return m, nil
}

func (m Model) moveCursor(delta int) Model {
	m.cursor += delta
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.sessions) && len(m.sessions) > 0 {
		m.cursor = len(m.sessions) - 1
	}
	return m
}

func (m Model) SelectedSession() *model.Session {
	if len(m.sessions) == 0 || m.cursor >= len(m.sessions) {
		return nil
	}
	return &m.sessions[m.cursor]
}

func (m Model) jumpToPane() (tea.Model, tea.Cmd) {
	s := m.SelectedSession()
	if s == nil {
		return m, nil
	}
	if !s.HasTmuxPane() {
		m.message = "No tmux pane for this session"
		return m, clearMessageCmd()
	}
	// Return exec command to switch pane, then quit
	return m, tea.Sequence(
		tea.ExecProcess(tmuxSelectPaneCmd(s.TmuxPane), nil),
		tea.Quit,
	)
}

func tmuxSelectPaneCmd(pane string) *execCmd {
	return &execCmd{name: "tmux", args: []string{"select-pane", "-t", pane}}
}

type execCmd struct {
	name string
	args []string
}

func (e *execCmd) Run() error {
	// This will be handled by tea.ExecProcess
	return nil
}

func (e *execCmd) SetStdin(r interface{})  {}
func (e *execCmd) SetStdout(w interface{}) {}
func (e *execCmd) SetStderr(w interface{}) {}

var keys = keyMap{
	Up:     key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:   key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Top:    key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "top")),
	Bottom: key.NewBinding(key.WithKeys("G"), key.WithHelp("G", "bottom")),
	Enter:  key.NewBinding(key.WithKeys("enter"), key.WithHelp("⏎", "jump")),
	Quit:   key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
}

type keyMap struct {
	Up     key.Binding
	Down   key.Binding
	Top    key.Binding
	Bottom key.Binding
	Enter  key.Binding
	Quit   key.Binding
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second

	if h > 0 {
		return fmt.Sprintf("%dh %02dm", h, m)
	}
	return fmt.Sprintf("%dm %02ds", m, s)
}
```

**Step 5: Run test to verify it passes**

Run: `go test ./internal/ui/...`
Expected: PASS

**Step 6: Commit**

```bash
git add internal/ui/app.go internal/ui/app_test.go go.mod go.sum
git commit -m "feat: add Bubble Tea app model with navigation and pane jumping"
```

---

### Task 6: View Rendering

**Files:**
- Modify: `internal/ui/app.go` (add View method)

**Step 1: Add View method to app.go**

Add this method to `internal/ui/app.go`:

```go
func (m Model) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder

	// Header
	header := HeaderStyle.Render("claude-top")
	b.WriteString(header)
	b.WriteString("\n\n")

	// Error state
	if m.err != nil {
		errMsg := fmt.Sprintf("Cannot connect to claude-tracker daemon.\n\nStart with: claude-tracker daemon\n\nSocket: %s\n\nError: %v",
			m.client.SocketPath(), m.err)
		b.WriteString(ErrorStyle.Render(errMsg))
		b.WriteString("\n\n")
		b.WriteString(HelpStyle.Render("Press q to quit"))
		return b.String()
	}

	// No sessions
	if len(m.sessions) == 0 {
		b.WriteString(lipgloss.NewStyle().Foreground(ColorDim).Render("No active sessions"))
		b.WriteString("\n\n")
		b.WriteString(HelpStyle.Render("Press q to quit"))
		return b.String()
	}

	// Table header
	headerRow := fmt.Sprintf("  %-5s %-24s %-20s %-10s %-5s",
		"STATE", "PROJECT", "DIRECTORY", "DURATION", "MODE")
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorHeader).Render(headerRow))
	b.WriteString("\n")

	// Sessions
	for i, s := range m.sessions {
		icon, color := StateIcon(s.State)
		stateStr := lipgloss.NewStyle().Foreground(color).Render(icon + " " + truncate(s.State, 20))

		dir := truncatePath(s.WorkingDir, 18)
		duration := formatDuration(s.Duration())

		row := fmt.Sprintf("%-24s %-20s %-10s %-5s",
			truncate(s.ProjectName, 22),
			dir,
			duration,
			s.Mode)

		cursor := "  "
		if i == m.cursor {
			cursor = "▸ "
			row = SelectedRowStyle.Render(stateStr + " " + row)
		} else {
			row = NormalRowStyle.Render(stateStr + " " + row)
		}

		b.WriteString(cursor + row)
		b.WriteString("\n")
	}

	// Footer
	b.WriteString("\n")

	// Status counts
	counts := m.stateCounts()
	statusLine := fmt.Sprintf("%d active", len(m.sessions))
	if counts["thinking"] > 0 {
		statusLine += fmt.Sprintf("  │  thinking: %d", counts["thinking"])
	}
	if counts["tool_running"] > 0 {
		statusLine += fmt.Sprintf("  tool: %d", counts["tool_running"])
	}
	waitingCount := counts["waiting_for_response"] + counts["waiting_for_approval"] +
		counts["waiting_for_clarification"] + counts["waiting_for_input"]
	if waitingCount > 0 {
		statusLine += fmt.Sprintf("  waiting: %d", waitingCount)
	}

	b.WriteString(FooterStyle.Render(statusLine))

	// Message (if any)
	if m.message != "" {
		b.WriteString("  │  ")
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("220")).Render(m.message))
	}

	// Help
	b.WriteString("\n")
	b.WriteString(HelpStyle.Render("↑↓ select  ⏎ jump  q quit"))

	return b.String()
}

func (m Model) stateCounts() map[string]int {
	counts := make(map[string]int)
	for _, s := range m.sessions {
		counts[s.State]++
	}
	return counts
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}

func truncatePath(path string, max int) string {
	if len(path) <= max {
		return path
	}
	// Try to show ~ for home
	if strings.HasPrefix(path, "/Users/") {
		parts := strings.SplitN(path, "/", 4)
		if len(parts) >= 4 {
			path = "~/" + parts[3]
		}
	} else if strings.HasPrefix(path, "/home/") {
		parts := strings.SplitN(path, "/", 4)
		if len(parts) >= 4 {
			path = "~/" + parts[3]
		}
	}
	if len(path) <= max {
		return path
	}
	return path[:max-1] + "…"
}
```

**Step 2: Verify it compiles**

Run: `go build ./...`
Expected: Compiles without errors

**Step 3: Commit**

```bash
git add internal/ui/app.go
git commit -m "feat: add View rendering with table and status footer"
```

---

### Task 7: Tmux Integration

**Files:**
- Create: `internal/tmux/tmux.go`
- Modify: `internal/ui/app.go` (use real tmux command)

**Step 1: Create tmux package**

```go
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
```

**Step 2: Update app.go jumpToPane**

Replace the `jumpToPane` method in `internal/ui/app.go`:

```go
func (m Model) jumpToPane() (tea.Model, tea.Cmd) {
	s := m.SelectedSession()
	if s == nil {
		return m, nil
	}
	if !s.HasTmuxPane() {
		m.message = "No tmux pane for this session"
		return m, clearMessageCmd()
	}
	// Quit first, then exec tmux (cleaner terminal state)
	m.quitting = true
	return m, tea.Sequence(
		tea.Quit,
		func() tea.Msg {
			tmux.SelectPane(s.TmuxPane)
			return nil
		},
	)
}
```

And add import: `"github.com/user/claude-top/internal/tmux"`

**Step 3: Commit**

```bash
git add internal/tmux/ internal/ui/app.go
git commit -m "feat: add tmux pane selection"
```

---

### Task 8: CLI with Cobra

**Files:**
- Create: `cmd/root.go`
- Modify: `main.go`

**Step 1: Add Cobra dependency**

Run: `go get github.com/spf13/cobra`

**Step 2: Create root command**

```go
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
```

**Step 3: Update app.go to support custom refresh**

Add to `internal/ui/app.go`:

```go
func (m Model) WithRefresh(d time.Duration) Model {
	m.refreshInterval = d
	return m
}
```

And update the Model struct to include `refreshInterval time.Duration` and use it in `tickCmd`.

**Step 4: Update main.go**

```go
package main

import "github.com/user/claude-top/cmd"

var version = "dev"

func main() {
	cmd.SetVersion(version)
	cmd.Execute()
}
```

**Step 5: Verify it works**

Run: `go build -o claude-top && ./claude-top --help`
Expected: Shows help with all flags documented

**Step 6: Commit**

```bash
git add cmd/ main.go go.mod go.sum internal/ui/app.go
git commit -m "feat: add Cobra CLI with socket and refresh flags"
```

---

### Task 9: Shell Completions

**Files:**
- Create: `cmd/completion.go`

**Step 1: Add completion command**

```go
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate shell completion script",
	Long: `Generate shell completion script for claude-top.

To load completions:

Bash:
  $ source <(claude-top completion bash)
  # To load completions for each session, execute once:
  # Linux:
  $ claude-top completion bash > /etc/bash_completion.d/claude-top
  # macOS:
  $ claude-top completion bash > $(brew --prefix)/etc/bash_completion.d/claude-top

Zsh:
  # If shell completion is not already enabled in your environment,
  # you will need to enable it. You can execute the following once:
  $ echo "autoload -U compinit; compinit" >> ~/.zshrc

  # To load completions for each session, execute once:
  $ claude-top completion zsh > "${fpath[1]}/_claude-top"

  # You will need to start a new shell for this setup to take effect.

Fish:
  $ claude-top completion fish | source
  # To load completions for each session, execute once:
  $ claude-top completion fish > ~/.config/fish/completions/claude-top.fish

PowerShell:
  PS> claude-top completion powershell | Out-String | Invoke-Expression
  # To load completions for every new session, run:
  PS> claude-top completion powershell > claude-top.ps1
  # and source this file from your PowerShell profile.
`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	RunE: func(cmd *cobra.Command, args []string) error {
		switch args[0] {
		case "bash":
			return rootCmd.GenBashCompletion(os.Stdout)
		case "zsh":
			return rootCmd.GenZshCompletion(os.Stdout)
		case "fish":
			return rootCmd.GenFishCompletion(os.Stdout, true)
		case "powershell":
			return rootCmd.GenPowerShellCompletionWithDesc(os.Stdout)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(completionCmd)
}
```

**Step 2: Verify completions work**

Run: `go build -o claude-top && ./claude-top completion bash | head -20`
Expected: Shows bash completion script

**Step 3: Commit**

```bash
git add cmd/completion.go
git commit -m "feat: add shell completion support (bash, zsh, fish, powershell)"
```

---

### Task 10: README Documentation

**Files:**
- Create: `README.md`

**Step 1: Write comprehensive README**

```markdown
# claude-top

Real-time TUI for monitoring Claude Code sessions.

![claude-top screenshot](docs/screenshot.png)

## Overview

`claude-top` provides an htop-style interface for viewing active Claude Code sessions tracked by the [claude-tracker](https://github.com/user/claude-tracker) daemon. It displays session state, project name, directory, duration, and mode with live updates.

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
```

**Step 2: Commit**

```bash
git add README.md
git commit -m "docs: add comprehensive README with installation and usage"
```

---

### Task 11: Integration Test with Live Daemon

**Files:**
- Create: `test_integration.sh` (manual test script)

**Step 1: Create integration test script**

```bash
#!/bin/bash
# Integration test for claude-top
# Run this with claude-tracker daemon running

set -e

echo "=== claude-top integration test ==="

# Build
echo "Building..."
go build -o claude-top

# Check version
echo "Checking version..."
./claude-top version

# Check help
echo "Checking help..."
./claude-top --help | head -5

# Check completions
echo "Checking completions..."
./claude-top completion bash > /dev/null
./claude-top completion zsh > /dev/null
./claude-top completion fish > /dev/null
echo "Completions OK"

# Check socket connection (will fail if daemon not running)
echo "Testing daemon connection..."
if curl --unix-socket ~/.claude-tracker/claude-tracker.sock http://localhost/sessions 2>/dev/null; then
    echo "Daemon reachable"
else
    echo "Warning: claude-tracker daemon not running"
    echo "Start with: claude-tracker daemon"
fi

echo ""
echo "=== All checks passed ==="
echo "Run './claude-top' to start the TUI"
```

**Step 2: Make executable and commit**

```bash
chmod +x test_integration.sh
git add test_integration.sh
git commit -m "test: add integration test script"
```

---

### Task 12: Build and Test End-to-End

**Step 1: Run all tests**

Run: `go test ./...`
Expected: All tests pass

**Step 2: Build final binary**

Run: `go build -ldflags "-X main.version=0.1.0" -o claude-top`

**Step 3: Run integration test**

Run: `./test_integration.sh`
Expected: All checks pass

**Step 4: Manual TUI test**

Run: `./claude-top`
Expected: TUI launches, shows sessions (or "daemon not running" message), keyboard navigation works

**Step 5: Final commit**

```bash
git add -A
git commit -m "chore: finalize v0.1.0"
```

---

## Summary

The implementation is complete when:
- [ ] All unit tests pass (`go test ./...`)
- [ ] Binary builds successfully
- [ ] `--help` shows comprehensive usage
- [ ] `--version` prints version
- [ ] `completion` generates scripts for all shells
- [ ] TUI connects to daemon and displays sessions
- [ ] Navigation (↑↓jkgG) works correctly
- [ ] Enter jumps to tmux pane (when available)
- [ ] Error states display properly
- [ ] README documents all features
