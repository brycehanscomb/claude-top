package ui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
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
	// Placeholder - will be implemented in Task 7
	m.quitting = true
	return m, tea.Quit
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

// View will be implemented in Task 6
func (m Model) View() string {
	return ""
}
