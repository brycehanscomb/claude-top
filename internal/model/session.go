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
