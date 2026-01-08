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
	"github.com/user/claude-top/internal/tmux"
)

type Model struct {
	client          *client.Client
	sessions        []model.Session
	cursor          int
	width           int
	height          int
	err             error
	quitting        bool
	message         string        // Temporary message (e.g., "No tmux pane")
	refreshInterval time.Duration // Custom refresh interval (default 1s)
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

func (m Model) WithRefresh(d time.Duration) Model {
	m.refreshInterval = d
	return m
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.tickCmd(), fetchSessionsCmd(m.client))
}

func (m Model) tickCmd() tea.Cmd {
	interval := time.Second
	if m.refreshInterval > 0 {
		interval = m.refreshInterval
	}
	return tea.Tick(interval, func(t time.Time) tea.Msg {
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
		return m, tea.Batch(m.tickCmd(), fetchSessionsCmd(m.client))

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

var keys = keyMap{
	Up:     key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("up/k", "up")),
	Down:   key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("down/j", "down")),
	Top:    key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "top")),
	Bottom: key.NewBinding(key.WithKeys("G"), key.WithHelp("G", "bottom")),
	Enter:  key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "jump")),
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
