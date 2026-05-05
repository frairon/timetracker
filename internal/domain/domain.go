// ABOUTME: Core domain structs for Project, TimeEntry, and ActiveTimer.
// ABOUTME: Contains validation logic and pure business rules with no I/O dependencies.

package domain

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Project represents a trackable unit of work.
type Project struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// NewProject creates a validated Project with a unique ID and UTC timestamp.
func NewProject(name string) (Project, error) {
	if strings.TrimSpace(name) == "" {
		return Project{}, errors.New("project name must not be empty")
	}
	return Project{
		ID:        uuid.New().String(),
		Name:      name,
		CreatedAt: time.Now().UTC(),
	}, nil
}

// TimeEntry records a completed duration of work against a project.
type TimeEntry struct {
	ID              string    `json:"id"`
	ProjectID       string    `json:"project_id"`
	Task            string    `json:"task"`
	StartTime       time.Time `json:"start_time"`
	DurationSeconds int64     `json:"duration_seconds"`
}

// NewTimeEntry creates a validated TimeEntry with a unique ID.
func NewTimeEntry(projectID, task string, start time.Time, duration time.Duration) (TimeEntry, error) {
	if projectID == "" {
		return TimeEntry{}, errors.New("project ID must not be empty")
	}
	if strings.TrimSpace(task) == "" {
		return TimeEntry{}, errors.New("task must not be empty")
	}
	if duration <= 0 {
		return TimeEntry{}, errors.New("duration must be positive")
	}
	return TimeEntry{
		ID:              uuid.New().String(),
		ProjectID:       projectID,
		Task:            strings.TrimSpace(task),
		StartTime:       start.UTC(),
		DurationSeconds: int64(duration.Seconds()),
	}, nil
}

// UnmarshalJSON supports both the current task field and the legacy description field.
func (e *TimeEntry) UnmarshalJSON(data []byte) error {
	type timeEntryJSON struct {
		ID              string    `json:"id"`
		ProjectID       string    `json:"project_id"`
		Task            string    `json:"task"`
		Description     string    `json:"description"`
		StartTime       time.Time `json:"start_time"`
		DurationSeconds int64     `json:"duration_seconds"`
	}

	var raw timeEntryJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	task := raw.Task
	if task == "" {
		task = raw.Description
	}
	*e = TimeEntry{
		ID:              raw.ID,
		ProjectID:       raw.ProjectID,
		Task:            task,
		StartTime:       raw.StartTime,
		DurationSeconds: raw.DurationSeconds,
	}
	return nil
}

// ActiveTimer holds the state of a currently running timer.
type ActiveTimer struct {
	ProjectID string    `json:"project_id"`
	Task      string    `json:"task"`
	StartedAt time.Time `json:"started_at"`
}

// NewActiveTimer creates an ActiveTimer for the given project starting at the given time.
func NewActiveTimer(projectID, task string, startedAt time.Time) (ActiveTimer, error) {
	if projectID == "" {
		return ActiveTimer{}, errors.New("project ID must not be empty")
	}
	if strings.TrimSpace(task) == "" {
		return ActiveTimer{}, errors.New("task must not be empty")
	}
	return ActiveTimer{
		ProjectID: projectID,
		Task:      strings.TrimSpace(task),
		StartedAt: startedAt.UTC(),
	}, nil
}

// Elapsed returns how long the timer has been running.
func (a ActiveTimer) Elapsed() time.Duration {
	return time.Since(a.StartedAt)
}

// ToEntry converts the active timer into a completed TimeEntry using the provided stop time.
func (a ActiveTimer) ToEntry(stopTime time.Time) (TimeEntry, error) {
	duration := stopTime.UTC().Sub(a.StartedAt.UTC())
	if duration <= 0 {
		return TimeEntry{}, errors.New("stop time must be after start time")
	}
	return NewTimeEntry(a.ProjectID, a.Task, a.StartedAt, duration)
}

// TotalDuration sums the duration of all provided entries.
func TotalDuration(entries []TimeEntry) time.Duration {
	var total int64
	for _, e := range entries {
		total += e.DurationSeconds
	}
	return time.Duration(total) * time.Second
}

// EntriesForProject filters entries to only those matching the given project ID.
func EntriesForProject(entries []TimeEntry, projectID string) []TimeEntry {
	var result []TimeEntry
	for _, e := range entries {
		if e.ProjectID == projectID {
			result = append(result, e)
		}
	}
	return result
}
