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
