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
