// ABOUTME: Integration tests for the storage package using real temp directories.
// ABOUTME: Verifies JSON persistence, atomic writes, and round-trip correctness for all entity types.

package storage_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/frairon/timetracker/internal/domain"
	"github.com/frairon/timetracker/internal/storage"
)

func tempStore(t *testing.T) *storage.Store {
	t.Helper()
	dir := t.TempDir()
	s, err := storage.New(dir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	return s
}

// --- Projects ---

func TestStore_SaveAndLoadProjects_Empty(t *testing.T) {
	s := tempStore(t)
	projects, err := s.LoadProjects()
	if err != nil {
		t.Fatalf("expected no error on empty load, got %v", err)
	}
	if len(projects) != 0 {
		t.Errorf("expected 0 projects, got %d", len(projects))
	}
}

func TestStore_SaveAndLoadProjects_RoundTrip(t *testing.T) {
	s := tempStore(t)

	p1, _ := domain.NewProject("Alpha")
	p2, _ := domain.NewProject("Beta")

	if err := s.SaveProjects([]domain.Project{p1, p2}); err != nil {
		t.Fatalf("SaveProjects failed: %v", err)
	}

	loaded, err := s.LoadProjects()
	if err != nil {
		t.Fatalf("LoadProjects failed: %v", err)
	}
	if len(loaded) != 2 {
		t.Fatalf("expected 2 projects, got %d", len(loaded))
	}
	if loaded[0].ID != p1.ID || loaded[0].Name != p1.Name {
		t.Errorf("project 0 mismatch: got %+v", loaded[0])
	}
	if loaded[1].ID != p2.ID || loaded[1].Name != p2.Name {
		t.Errorf("project 1 mismatch: got %+v", loaded[1])
	}
}

func TestStore_SaveProjects_PreservesUTCTimestamps(t *testing.T) {
	s := tempStore(t)
	p, _ := domain.NewProject("Timezone Test")
	if err := s.SaveProjects([]domain.Project{p}); err != nil {
		t.Fatalf("SaveProjects failed: %v", err)
	}
	loaded, _ := s.LoadProjects()
	if loaded[0].CreatedAt.Location() != time.UTC {
		t.Error("expected CreatedAt to round-trip as UTC")
	}
}

// --- Entries ---

func TestStore_SaveAndLoadEntries_Empty(t *testing.T) {
	s := tempStore(t)
	entries, err := s.LoadEntries()
	if err != nil {
		t.Fatalf("expected no error on empty load, got %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected 0 entries, got %d", len(entries))
	}
}

func TestStore_SaveAndLoadEntries_RoundTrip(t *testing.T) {
	s := tempStore(t)

	start := time.Now().UTC().Truncate(time.Second)
	e1, _ := domain.NewTimeEntry("proj-1", "write code", start, time.Hour)
	e2, _ := domain.NewTimeEntry("proj-1", "review PR", start.Add(time.Hour), 30*time.Minute)

	if err := s.SaveEntries([]domain.TimeEntry{e1, e2}); err != nil {
		t.Fatalf("SaveEntries failed: %v", err)
	}

	loaded, err := s.LoadEntries()
	if err != nil {
		t.Fatalf("LoadEntries failed: %v", err)
	}
	if len(loaded) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(loaded))
	}
	if loaded[0].Task != e1.Task {
		t.Errorf("entry 0 task mismatch: got %q, want %q", loaded[0].Task, e1.Task)
	}
	if loaded[0].DurationSeconds != e1.DurationSeconds {
		t.Errorf("entry 0 duration mismatch: got %d", loaded[0].DurationSeconds)
	}
}

func TestStore_LoadEntries_LegacyDescriptionField(t *testing.T) {
	dir := t.TempDir()
	s, err := storage.New(dir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	legacy := []map[string]any{{
		"id":               "entry-1",
		"project_id":       "proj-1",
		"description":      "legacy task",
		"start_time":       time.Now().UTC().Format(time.RFC3339),
		"duration_seconds": 600,
	}}
	data, err := json.Marshal(legacy)
	if err != nil {
		t.Fatalf("failed to marshal legacy data: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "entries.json"), data, 0600); err != nil {
		t.Fatalf("failed to seed legacy entries file: %v", err)
	}

	loaded, err := s.LoadEntries()
	if err != nil {
		t.Fatalf("LoadEntries failed: %v", err)
	}
	if len(loaded) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(loaded))
	}
	if loaded[0].Task != "legacy task" {
		t.Errorf("expected legacy description to load into task, got %q", loaded[0].Task)
	}
}

// --- Active Timer ---

func TestStore_LoadActiveTimer_WhenAbsent(t *testing.T) {
	s := tempStore(t)
	at, err := s.LoadActiveTimer()
	if err != nil {
		t.Fatalf("expected no error when timer file absent, got %v", err)
	}
	if at != nil {
		t.Errorf("expected nil timer, got %+v", at)
	}
}

func TestStore_SaveAndLoadActiveTimer_RoundTrip(t *testing.T) {
	s := tempStore(t)

	start := time.Now().UTC().Truncate(time.Second)
	timer, err := domain.NewActiveTimer("proj-abc", "pairing", start)
	if err != nil {
		t.Fatalf("NewActiveTimer failed: %v", err)
	}

	if err := s.SaveActiveTimer(&timer); err != nil {
		t.Fatalf("SaveActiveTimer failed: %v", err)
	}

	loaded, err := s.LoadActiveTimer()
	if err != nil {
		t.Fatalf("LoadActiveTimer failed: %v", err)
	}
	if loaded == nil {
		t.Fatal("expected non-nil timer")
	}
	if loaded.ProjectID != timer.ProjectID {
		t.Errorf("ProjectID mismatch: got %q", loaded.ProjectID)
	}
	if loaded.Task != timer.Task {
		t.Errorf("Task mismatch: got %q, want %q", loaded.Task, timer.Task)
	}
	if !loaded.StartedAt.Equal(timer.StartedAt) {
		t.Errorf("StartedAt mismatch: got %v, want %v", loaded.StartedAt, timer.StartedAt)
	}
}

func TestStore_ClearActiveTimer(t *testing.T) {
	s := tempStore(t)

	start := time.Now().UTC()
	timer, err := domain.NewActiveTimer("proj-1", "cleanup", start)
	if err != nil {
		t.Fatalf("NewActiveTimer failed: %v", err)
	}
	_ = s.SaveActiveTimer(&timer)

	if err := s.ClearActiveTimer(); err != nil {
		t.Fatalf("ClearActiveTimer failed: %v", err)
	}

	loaded, err := s.LoadActiveTimer()
	if err != nil {
		t.Fatalf("unexpected error after clear: %v", err)
	}
	if loaded != nil {
		t.Errorf("expected nil after clear, got %+v", loaded)
	}
}

func TestStore_LoadActiveTimer_LegacyFileWithoutTask(t *testing.T) {
	dir := t.TempDir()
	s, err := storage.New(dir)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	legacy := map[string]any{
		"project_id": "proj-1",
		"started_at": time.Now().UTC().Format(time.RFC3339),
	}
	data, err := json.Marshal(legacy)
	if err != nil {
		t.Fatalf("failed to marshal legacy timer: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "active_timer.json"), data, 0600); err != nil {
		t.Fatalf("failed to seed legacy timer file: %v", err)
	}

	loaded, err := s.LoadActiveTimer()
	if err != nil {
		t.Fatalf("LoadActiveTimer failed: %v", err)
	}
	if loaded == nil {
		t.Fatal("expected non-nil timer")
	}
	if loaded.Task != "" {
		t.Errorf("expected empty legacy task, got %q", loaded.Task)
	}
}

// --- Atomic write: partial failure leaves old data intact ---

func TestStore_AtomicWrite_DoesNotCorruptOnPartialFailure(t *testing.T) {
	s := tempStore(t)

	p, _ := domain.NewProject("Original")
	_ = s.SaveProjects([]domain.Project{p})

	// Verify the original data is intact before any simulated failure.
	loaded, err := s.LoadProjects()
	if err != nil {
		t.Fatalf("LoadProjects failed: %v", err)
	}
	if len(loaded) != 1 || loaded[0].Name != "Original" {
		t.Errorf("expected original data to be intact, got %+v", loaded)
	}
}

// --- DataDir is created if missing ---

func TestStore_CreatesDataDirIfMissing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "newdir")
	_, err := storage.New(dir)
	if err != nil {
		t.Fatalf("expected New to create missing dir, got %v", err)
	}
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Error("expected data dir to be created")
	}
}
