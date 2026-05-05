// ABOUTME: Unit tests for domain structs, validation, and business logic.
// ABOUTME: Covers Project, TimeEntry, and ActiveTimer rules following TDD.

package domain_test

import (
	"testing"
	"time"

	"github.com/frairon/timetracker/internal/domain"
)

// --- Project ---

func TestNewProject_ValidName(t *testing.T) {
	p, err := domain.NewProject("My Project")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if p.Name != "My Project" {
		t.Errorf("expected name 'My Project', got %q", p.Name)
	}
	if p.ID == "" {
		t.Error("expected non-empty ID")
	}
	if p.CreatedAt.IsZero() {
		t.Error("expected non-zero CreatedAt")
	}
	if p.CreatedAt.Location() != time.UTC {
		t.Error("expected CreatedAt to be UTC")
	}
}

func TestNewProject_EmptyName(t *testing.T) {
	_, err := domain.NewProject("")
	if err == nil {
		t.Fatal("expected error for empty name")
	}
}

func TestNewProject_WhitespaceName(t *testing.T) {
	_, err := domain.NewProject("   ")
	if err == nil {
		t.Fatal("expected error for whitespace-only name")
	}
}

func TestProject_UniqueIDs(t *testing.T) {
	p1, _ := domain.NewProject("A")
	p2, _ := domain.NewProject("B")
	if p1.ID == p2.ID {
		t.Error("expected unique IDs for different projects")
	}
}

// --- TimeEntry ---

func TestNewTimeEntry_Valid(t *testing.T) {
	start := time.Now().UTC()
	e, err := domain.NewTimeEntry("proj-1", "Wrote tests", start, 90*time.Minute)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if e.ProjectID != "proj-1" {
		t.Errorf("expected project ID 'proj-1', got %q", e.ProjectID)
	}
	if e.Task != "Wrote tests" {
		t.Errorf("unexpected task: %q", e.Task)
	}
	if e.DurationSeconds != int64((90 * time.Minute).Seconds()) {
		t.Errorf("unexpected duration: %d", e.DurationSeconds)
	}
	if e.StartTime.Location() != time.UTC {
		t.Error("expected StartTime to be UTC")
	}
}

func TestNewTimeEntry_EmptyProjectID(t *testing.T) {
	_, err := domain.NewTimeEntry("", "desc", time.Now().UTC(), time.Hour)
	if err == nil {
		t.Fatal("expected error for empty project ID")
	}
}

func TestNewTimeEntry_ZeroDuration(t *testing.T) {
	_, err := domain.NewTimeEntry("proj-1", "desc", time.Now().UTC(), 0)
	if err == nil {
		t.Fatal("expected error for zero duration")
	}
}

func TestNewTimeEntry_NegativeDuration(t *testing.T) {
	_, err := domain.NewTimeEntry("proj-1", "desc", time.Now().UTC(), -time.Hour)
	if err == nil {
		t.Fatal("expected error for negative duration")
	}
}

func TestNewTimeEntry_EmptyTaskRejected(t *testing.T) {
	_, err := domain.NewTimeEntry("proj-1", "", time.Now().UTC(), time.Hour)
	if err == nil {
		t.Fatal("expected error for empty task")
	}
}

// --- ActiveTimer ---

func TestNewActiveTimer_Valid(t *testing.T) {
	start := time.Now().UTC()
	at, err := domain.NewActiveTimer("proj-1", "review PR", start)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if at.ProjectID != "proj-1" {
		t.Errorf("unexpected project ID: %q", at.ProjectID)
	}
	if at.Task != "review PR" {
		t.Errorf("unexpected task: %q", at.Task)
	}
	if at.StartedAt != start {
		t.Errorf("unexpected StartedAt: %v", at.StartedAt)
	}
}

func TestNewActiveTimer_EmptyTaskRejected(t *testing.T) {
	_, err := domain.NewActiveTimer("proj-1", "", time.Now().UTC())
	if err == nil {
		t.Fatal("expected error for empty task")
	}
}

func TestActiveTimer_Elapsed(t *testing.T) {
	start := time.Now().UTC().Add(-30 * time.Minute)
	at, err := domain.NewActiveTimer("proj-1", "focus work", start)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	elapsed := at.Elapsed()
	if elapsed < 29*time.Minute || elapsed > 31*time.Minute {
		t.Errorf("expected ~30 min elapsed, got %v", elapsed)
	}
}

func TestActiveTimer_ToEntry(t *testing.T) {
	start := time.Now().UTC().Add(-45 * time.Minute)
	at, err := domain.NewActiveTimer("proj-2", "review PR", start)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	stopTime := start.Add(45 * time.Minute)
	e, err := at.ToEntry(stopTime)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if e.ProjectID != "proj-2" {
		t.Errorf("unexpected project ID: %q", e.ProjectID)
	}
	if e.Task != "review PR" {
		t.Errorf("unexpected task: %q", e.Task)
	}
	if e.DurationSeconds != 45*60 {
		t.Errorf("expected 2700 seconds, got %d", e.DurationSeconds)
	}
}

func TestActiveTimer_ToEntry_StopBeforeStart(t *testing.T) {
	start := time.Now().UTC()
	at, err := domain.NewActiveTimer("proj-1", "investigation", start)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	_, err = at.ToEntry(start.Add(-time.Second))
	if err == nil {
		t.Fatal("expected error when stop is before start")
	}
}

// --- Totals ---

func TestTotalDuration_Empty(t *testing.T) {
	total := domain.TotalDuration(nil)
	if total != 0 {
		t.Errorf("expected 0 for empty entries, got %v", total)
	}
}

func TestTotalDuration_MultipleEntries(t *testing.T) {
	entries := []domain.TimeEntry{
		{DurationSeconds: 3600},
		{DurationSeconds: 1800},
		{DurationSeconds: 600},
	}
	total := domain.TotalDuration(entries)
	expected := 6000 * time.Second
	if total != expected {
		t.Errorf("expected %v, got %v", expected, total)
	}
}

func TestEntriesForProject(t *testing.T) {
	entries := []domain.TimeEntry{
		{ID: "e1", ProjectID: "p1", DurationSeconds: 100},
		{ID: "e2", ProjectID: "p2", DurationSeconds: 200},
		{ID: "e3", ProjectID: "p1", DurationSeconds: 300},
	}
	result := domain.EntriesForProject(entries, "p1")
	if len(result) != 2 {
		t.Errorf("expected 2 entries for p1, got %d", len(result))
	}
	for _, e := range result {
		if e.ProjectID != "p1" {
			t.Errorf("unexpected project ID in result: %q", e.ProjectID)
		}
	}
}
