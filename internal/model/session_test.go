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
