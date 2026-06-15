// ABOUTME: All custom Bubbletea message types used across the TUI.
// ABOUTME: Centralised here so view files and model.go share a single definition.

package ui

import "github.com/frairon/timetracker/internal/domain"

type projectCreatedMsg struct {
	project domain.Project
	all     []domain.Project
}

type projectDeletedMsg struct {
	projectID string
	projects  []domain.Project
	entries   []domain.TimeEntry
}

type entryCreatedMsg struct {
	entry domain.TimeEntry
	all   []domain.TimeEntry
}

type entryDeletedMsg struct {
	entryID string
	entries []domain.TimeEntry
}

type entryUpdatedMsg struct {
	entry   domain.TimeEntry
	entries []domain.TimeEntry
}

type timerStartedMsg struct {
	timer domain.ActiveTimer
}

type timerStoppedMsg struct {
	entry domain.TimeEntry
	all   []domain.TimeEntry
}

type reportGeneratedMsg struct {
	path string
}
