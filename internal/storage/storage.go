// ABOUTME: JSON file-based persistence for projects, time entries, and active timer state.
// ABOUTME: Uses atomic temp-file replacement to prevent data corruption on interrupted writes.

package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/frairon/timetracker/internal/domain"
)

const (
	projectsFile    = "projects.json"
	entriesFile     = "entries.json"
	activeTimerFile = "active_timer.json"
)

// Store provides read/write access to the local JSON data directory.
type Store struct {
	dir string
}

// Dir returns the store's root data directory.
func (s *Store) Dir() string {
	return s.dir
}

// New creates a Store rooted at dir, creating the directory if it does not exist.
func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	return &Store{dir: dir}, nil
}

// LoadProjects reads all projects from disk. Returns an empty slice when the file does not exist.
func (s *Store) LoadProjects() ([]domain.Project, error) {
	var projects []domain.Project
	if err := s.load(projectsFile, &projects); err != nil {
		if errors.Is(err, errFileNotFound) {
			return []domain.Project{}, nil
		}
		return nil, err
	}
	if projects == nil {
		projects = []domain.Project{}
	}
	return projects, nil
}

// SaveProjects atomically writes the full project list to disk.
func (s *Store) SaveProjects(projects []domain.Project) error {
	return s.save(projectsFile, projects)
}

// LoadEntries reads all time entries from disk. Returns an empty slice when the file does not exist.
func (s *Store) LoadEntries() ([]domain.TimeEntry, error) {
	var entries []domain.TimeEntry
	if err := s.load(entriesFile, &entries); err != nil {
		if errors.Is(err, errFileNotFound) {
			return []domain.TimeEntry{}, nil
		}
		return nil, err
	}
	if entries == nil {
		entries = []domain.TimeEntry{}
	}
	return entries, nil
}

// SaveEntries atomically writes the full entries list to disk.
func (s *Store) SaveEntries(entries []domain.TimeEntry) error {
	return s.save(entriesFile, entries)
}

// LoadActiveTimer reads the active timer state. Returns nil if no timer is running.
func (s *Store) LoadActiveTimer() (*domain.ActiveTimer, error) {
	var timer domain.ActiveTimer
	err := s.load(activeTimerFile, &timer)
	if err != nil {
		if errors.Is(err, errFileNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if timer.ProjectID == "" {
		return nil, nil
	}
	return &timer, nil
}

// SaveActiveTimer atomically writes the active timer state to disk.
func (s *Store) SaveActiveTimer(timer *domain.ActiveTimer) error {
	return s.save(activeTimerFile, timer)
}

// ClearActiveTimer removes the active timer file, indicating no timer is running.
func (s *Store) ClearActiveTimer() error {
	path := filepath.Join(s.dir, activeTimerFile)
	err := os.Remove(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("clear active timer: %w", err)
	}
	return nil
}

// errFileNotFound is a sentinel used internally to distinguish missing files from real errors.
var errFileNotFound = errors.New("file not found")

// load reads and JSON-decodes the named file into dest.
// Returns errFileNotFound if the file does not exist.
func (s *Store) load(filename string, dest any) error {
	path := filepath.Join(s.dir, filename)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return errFileNotFound
		}
		return fmt.Errorf("read %s: %w", filename, err)
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("decode %s: %w", filename, err)
	}
	return nil
}

// save JSON-encodes v and atomically writes it to the named file via a temp file.
func (s *Store) save(filename string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", filename, err)
	}

	// Write to a temp file in the same directory so the rename is atomic.
	tmp, err := os.CreateTemp(s.dir, filename+".tmp.*")
	if err != nil {
		return fmt.Errorf("create temp file for %s: %w", filename, err)
	}
	tmpName := tmp.Name()

	// Clean up the temp file on any failure path.
	defer func() {
		if _, statErr := os.Stat(tmpName); statErr == nil {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file for %s: %w", filename, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file for %s: %w", filename, err)
	}

	dest := filepath.Join(s.dir, filename)
	if err := os.Rename(tmpName, dest); err != nil {
		return fmt.Errorf("rename temp to %s: %w", filename, err)
	}
	return nil
}
