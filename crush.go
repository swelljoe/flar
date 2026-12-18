package main

import (
	"os"
	"path/filepath"
)

// crushSkipCopy lists paths under the crush data dir (~/.local/share/crushcode/)
// that flar does NOT copy into the sandbox config:
//   - crushcode.db*: the global SQLite database mixing every project's sessions.
//   - memory/: per-project and per-session memory files. The current project's
//     memory is live-bound from the host; copying it here would expose every
//     other project's memory.
//   - logs/: global logs mixing all projects.
//   - snapshot/: global checkpoint snapshots.
var crushSkipCopy = map[string]bool{
	"crush.db":     true,
	"crush.db-wal": true,
	"crush.db-shm": true,
	"memory":       true,
	"logs":         true,
	"snapshot":     true,
}

var crushConfigSkipCopy map[string]bool

// crushDataDir returns the host-side crush data directory, respecting
// XDG_DATA_HOME.
func crushDataDir(home string) string {
	if dataHome := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dataHome) {
		return filepath.Join(dataHome, "crush")
	}
	return filepath.Join(home, ".local", "share", "crush")
}

// crushConfigDir returns the host-side crush config directory, respecting
// XDG_CONFIG_HOME.
func crushConfigDir(home string) string {
	if configHome := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(configHome) {
		return filepath.Join(configHome, "crush")
	}
	return filepath.Join(home, ".config", "crush")
}
