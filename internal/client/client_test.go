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
