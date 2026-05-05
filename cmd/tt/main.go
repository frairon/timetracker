// ABOUTME: Entry point for the tt time tracker TUI application.
// ABOUTME: Resolves the data directory, initialises storage and notifications, and launches Bubbletea.

package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/frairon/timetracker/internal/notify"
	"github.com/frairon/timetracker/internal/storage"
	"github.com/frairon/timetracker/internal/ui"
)

func main() {
	dir := dataDir()

	store, err := storage.New(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tt: failed to open data dir %s: %v\n", dir, err)
		os.Exit(1)
	}

	notifier := notify.New()

	model, err := ui.New(store, notifier)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tt: failed to load data: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "tt: %v\n", err)
		os.Exit(1)
	}
}

// dataDir returns the path to the local data directory.
// Reads TT_DATA_DIR env var; falls back to ~/.timetracker.
func dataDir() string {
	if d := os.Getenv("TT_DATA_DIR"); d != "" {
		return d
	}
	home, err := os.UserHomeDir()
	if err != nil {
		log.Printf("error finding user home directory: %v", err)
		return ".timetracker"
	}
	return filepath.Join(home, ".timetracker")
}
