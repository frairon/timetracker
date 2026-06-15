// ABOUTME: Unit tests for UI utility functions: duration parsing and formatting.
// ABOUTME: Covers the human-readable duration parser used in the manual entry form.

package ui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/frairon/timetracker/internal/domain"
	"github.com/frairon/timetracker/internal/menubar"
	"github.com/frairon/timetracker/internal/notify"
	"github.com/frairon/timetracker/internal/storage"
)

type recordingNotifier struct {
	title string
	body  string
}

type recordingReporter struct {
	path    string
	project domain.Project
	entries []domain.TimeEntry
}

type recordingBrowser struct {
	path string
}

var _ notify.Notifier = (*recordingNotifier)(nil)

func (n *recordingNotifier) Notify(title, body string) error {
	n.title = title
	n.body = body
	return nil
}

func (r *recordingReporter) GenerateProjectReport(project domain.Project, entries []domain.TimeEntry) (string, error) {
	r.project = project
	r.entries = append([]domain.TimeEntry(nil), entries...)
	return r.path, nil
}

func (b *recordingBrowser) Open(path string) error {
	b.path = path
	return nil
}

func TestParseDuration_Valid(t *testing.T) {
	cases := []struct {
		input    string
		expected time.Duration
	}{
		{"1h", time.Hour},
		{"30m", 30 * time.Minute},
		{"90s", 90 * time.Second},
		{"1h30m", 90 * time.Minute},
		{"2h15m30s", 2*time.Hour + 15*time.Minute + 30*time.Second},
		{"45m", 45 * time.Minute},
		{"1h0m", time.Hour},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.input, func(t *testing.T) {
			got, err := parseDuration(tc.input)
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if got != tc.expected {
				t.Errorf("parseDuration(%q) = %v, want %v", tc.input, got, tc.expected)
			}
		})
	}
}

func TestParseDuration_Invalid(t *testing.T) {
	cases := []string{
		"",
		"abc",
		"0m",
		"-1h",
	}
	for _, input := range cases {
		input := input
		t.Run(input, func(t *testing.T) {
			_, err := parseDuration(input)
			if err == nil {
				t.Errorf("expected error for %q, got nil", input)
			}
		})
	}
}

func TestHandleEntriesKey_ReportReturnsCmd(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	m := Model{
		view:     viewEntries,
		store:    store,
		projects: []domain.Project{{ID: "proj-1", Name: "Alpha"}},
	}

	updated, cmd := m.handleEntriesKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	if cmd == nil {
		t.Fatal("expected report command")
	}
	next := updated.(Model)
	if next.view != viewEntries {
		t.Fatalf("expected to remain in entries view, got %v", next.view)
	}
}

func TestBuildGenerateReportCmd_GeneratesAndOpensReport(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	reporter := &recordingReporter{path: "/tmp/report.html"}
	browser := &recordingBrowser{}
	m := Model{
		store:           store,
		projects:        []domain.Project{{ID: "proj-1", Name: "Alpha"}},
		entries:         []domain.TimeEntry{{ID: "entry-1", ProjectID: "proj-1", Task: "Review PR", DurationSeconds: 3600}},
		reportGenerator: reporter,
		browserOpener:   browser,
	}

	msg := m.buildGenerateReportCmd()()
	reportMsg, ok := msg.(reportGeneratedMsg)
	if !ok {
		t.Fatalf("expected reportGeneratedMsg, got %T", msg)
	}
	if reportMsg.path != "/tmp/report.html" {
		t.Fatalf("unexpected report path: %q", reportMsg.path)
	}
	if reporter.project.Name != "Alpha" {
		t.Fatalf("unexpected project passed to reporter: %#v", reporter.project)
	}
	if len(reporter.entries) != 1 || reporter.entries[0].Task != "Review PR" {
		t.Fatalf("unexpected entries passed to reporter: %#v", reporter.entries)
	}
	if browser.path != "/tmp/report.html" {
		t.Fatalf("unexpected browser path: %q", browser.path)
	}
}

func TestFormatDuration_Hours(t *testing.T) {
	d := 2*time.Hour + 5*time.Minute + 3*time.Second
	got := formatDuration(d)
	if got != "2:05:03" {
		t.Errorf("formatDuration(%v) = %q, want %q", d, got, "2:05:03")
	}
}

func TestFormatDuration_MinutesOnly(t *testing.T) {
	d := 45*time.Minute + 7*time.Second
	got := formatDuration(d)
	if got != "45:07" {
		t.Errorf("formatDuration(%v) = %q, want %q", d, got, "45:07")
	}
}

func TestFormatDuration_Zero(t *testing.T) {
	got := formatDuration(0)
	if got != "0:00" {
		t.Errorf("formatDuration(0) = %q, want %q", got, "0:00")
	}
}

func TestTruncate_Short(t *testing.T) {
	if got := truncate("hello", 10); got != "hello" {
		t.Errorf("truncate short: got %q", got)
	}
}

func TestTruncate_Long(t *testing.T) {
	got := truncate("hello world", 8)
	if len([]rune(got)) != 8 {
		t.Errorf("truncate long: expected len 8, got %q (len %d)", got, len([]rune(got)))
	}
	if got[len(got)-3:] != "…" {
		t.Errorf("truncate long: expected trailing …, got %q", got)
	}
}

func TestHandleEntriesKey_StartOpensTimerForm(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	m := Model{
		view:     viewEntries,
		store:    store,
		projects: []domain.Project{{ID: "proj-1", Name: "Alpha"}},
	}

	updated, cmd := m.handleEntriesKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	if cmd != nil {
		t.Fatal("expected no command when opening timer form")
	}
	next := updated.(Model)
	if next.view != viewTimerForm {
		t.Fatalf("expected timer form view, got %v", next.view)
	}
	if next.formTitle == "" {
		t.Fatal("expected timer form title to be set")
	}
	if len(next.formLabels) != 1 || next.formLabels[0] != "Task" {
		t.Fatalf("expected timer form task label, got %#v", next.formLabels)
	}
}

func TestBuildStartTimerFn_RejectsEmptyTask(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	m := Model{
		store:    store,
		projects: []domain.Project{{ID: "proj-1", Name: "Alpha"}},
	}

	msg := m.buildStartTimerFn()([]string{""})
	errMsg, ok := msg.(errMsg)
	if !ok {
		t.Fatalf("expected errMsg, got %T", msg)
	}
	if errMsg.err == nil {
		t.Fatal("expected non-nil error")
	}
}

func TestHandleEntriesKey_ContinueStartsTimerWithSameTask(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	entry := domain.TimeEntry{ID: "entry-1", ProjectID: "proj-1", Task: "Fix bug", DurationSeconds: 3600}
	m := Model{
		view:             viewEntries,
		store:            store,
		projects:         []domain.Project{{ID: "proj-1", Name: "Alpha"}},
		entries:          []domain.TimeEntry{entry},
		selectedEntryIdx: 0,
	}

	updated, cmd := m.handleEntriesKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	if cmd == nil {
		t.Fatal("expected a command to be returned for continue")
	}
	next := updated.(Model)
	if next.view != viewEntries {
		t.Fatalf("expected to stay in entries view, got %v", next.view)
	}

	msg := cmd()
	timerMsg, ok := msg.(timerStartedMsg)
	if !ok {
		t.Fatalf("expected timerStartedMsg, got %T: %v", msg, msg)
	}
	if timerMsg.timer.Task != "Fix bug" {
		t.Errorf("expected task 'Fix bug', got %q", timerMsg.timer.Task)
	}
	if timerMsg.timer.ProjectID != "proj-1" {
		t.Errorf("expected project 'proj-1', got %q", timerMsg.timer.ProjectID)
	}
}

func TestHandleEntriesKey_ContinueBlockedWhenTimerRunning(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	running := &domain.ActiveTimer{ProjectID: "proj-1", Task: "Other task", StartedAt: time.Now().UTC()}
	entry := domain.TimeEntry{ID: "entry-1", ProjectID: "proj-1", Task: "Fix bug", DurationSeconds: 3600}
	m := Model{
		view:             viewEntries,
		store:            store,
		projects:         []domain.Project{{ID: "proj-1", Name: "Alpha"}},
		entries:          []domain.TimeEntry{entry},
		selectedEntryIdx: 0,
		timer:            running,
	}

	updated, cmd := m.handleEntriesKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'c'}})
	if cmd != nil {
		t.Fatal("expected no command when timer is already running")
	}
	next := updated.(Model)
	if !next.statusIsErr {
		t.Fatal("expected error status when timer is already running")
	}
}

func TestHandleEntriesKey_EditOpensFormWithPrefill(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	entry := domain.TimeEntry{ID: "entry-1", ProjectID: "proj-1", Task: "Write docs", DurationSeconds: 5400}
	m := Model{
		view:             viewEntries,
		store:            store,
		projects:         []domain.Project{{ID: "proj-1", Name: "Alpha"}},
		entries:          []domain.TimeEntry{entry},
		selectedEntryIdx: 0,
	}

	updated, cmd := m.handleEntriesKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}})
	if cmd != nil {
		t.Fatal("expected no command when opening edit form")
	}
	next := updated.(Model)
	if next.view != viewEntryForm {
		t.Fatalf("expected viewEntryForm, got %v", next.view)
	}
	if len(next.formInputs) != 2 {
		t.Fatalf("expected 2 form inputs, got %d", len(next.formInputs))
	}
	if next.formInputs[0].Value() != "Write docs" {
		t.Errorf("expected task pre-filled as 'Write docs', got %q", next.formInputs[0].Value())
	}
	if next.formInputs[1].Value() != "1h30m" {
		t.Errorf("expected duration pre-filled as '1h30m', got %q", next.formInputs[1].Value())
	}
}

func TestBuildEditEntryFn_UpdatesEntryInStore(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	entry := domain.TimeEntry{ID: "entry-1", ProjectID: "proj-1", Task: "Old task", DurationSeconds: 3600}
	if err := store.SaveEntries([]domain.TimeEntry{entry}); err != nil {
		t.Fatalf("failed to save entries: %v", err)
	}

	m := Model{
		store:    store,
		entries:  []domain.TimeEntry{entry},
		projects: []domain.Project{{ID: "proj-1", Name: "Alpha"}},
	}

	msg := m.buildEditEntryFn("entry-1")([]string{"New task", "2h"})
	updateMsg, ok := msg.(entryUpdatedMsg)
	if !ok {
		t.Fatalf("expected entryUpdatedMsg, got %T: %v", msg, msg)
	}
	if updateMsg.entry.Task != "New task" {
		t.Errorf("expected updated task 'New task', got %q", updateMsg.entry.Task)
	}
	if updateMsg.entry.DurationSeconds != 7200 {
		t.Errorf("expected 7200 duration seconds, got %d", updateMsg.entry.DurationSeconds)
	}
	if updateMsg.entry.ID != "entry-1" {
		t.Errorf("expected same entry ID 'entry-1', got %q", updateMsg.entry.ID)
	}
}

func TestBuildEditEntryFn_RejectsInvalidDuration(t *testing.T) {
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	entry := domain.TimeEntry{ID: "entry-1", ProjectID: "proj-1", Task: "Task", DurationSeconds: 3600}
	m := Model{
		store:   store,
		entries: []domain.TimeEntry{entry},
	}

	msg := m.buildEditEntryFn("entry-1")([]string{"Task", "notaduration"})
	_, ok := msg.(errMsg)
	if !ok {
		t.Fatalf("expected errMsg for invalid duration, got %T", msg)
	}
}

func TestFormatDurationForEdit(t *testing.T) {
	cases := []struct {
		secs     int64
		expected string
	}{
		{3600, "1h"},
		{5400, "1h30m"},
		{90, "1m30s"},
		{45, "45s"},
		{3661, "1h1m1s"},
		{0, "0s"},
	}
	for _, tc := range cases {
		got := formatDurationForEdit(tc.secs)
		if got != tc.expected {
			t.Errorf("formatDurationForEdit(%d) = %q, want %q", tc.secs, got, tc.expected)
		}
	}
}

func TestUpdate_EntryUpdatedSetsStatus(t *testing.T) {
	m := Model{
		projects: []domain.Project{{ID: "proj-1", Name: "Alpha"}},
		entries:  []domain.TimeEntry{{ID: "e1", ProjectID: "proj-1", Task: "Task", DurationSeconds: 3600}},
	}

	updated, _ := m.Update(entryUpdatedMsg{
		entry:   domain.TimeEntry{ID: "e1", ProjectID: "proj-1", Task: "Updated", DurationSeconds: 7200},
		entries: []domain.TimeEntry{{ID: "e1", ProjectID: "proj-1", Task: "Updated", DurationSeconds: 7200}},
	})
	next := updated.(Model)
	if next.view != viewEntries {
		t.Fatalf("expected viewEntries after update, got %v", next.view)
	}
	if next.statusText != "Entry updated." {
		t.Errorf("expected status 'Entry updated.', got %q", next.statusText)
	}
	if next.statusIsErr {
		t.Error("expected non-error status")
	}
}

func TestUpdate_TimerStartedSendsNotification(t *testing.T) {
	notifier := &recordingNotifier{}
	m := Model{
		notify:   notifier,
		projects: []domain.Project{{ID: "proj-1", Name: "Alpha"}},
	}

	timer, err := domain.NewActiveTimer("proj-1", "review PR", time.Now().UTC())
	if err != nil {
		t.Fatalf("failed to create timer: %v", err)
	}

	updated, _ := m.Update(timerStartedMsg{timer: timer})
	next := updated.(Model)
	if next.timer == nil {
		t.Fatal("expected timer to be set")
	}
	if notifier.title != "tt — timer started" {
		t.Fatalf("unexpected notification title: %q", notifier.title)
	}
	if notifier.body != "Alpha: review PR" {
		t.Fatalf("unexpected notification body: %q", notifier.body)
	}
}

func TestPushMenuBarState_IdleWhenNoTimer(t *testing.T) {
	ch := make(chan menubar.TimerState, 1)
	m := Model{
		projects:       []domain.Project{{ID: "proj-1", Name: "Alpha"}},
		MenuBarUpdates: ch,
	}
	m.pushMenuBarState()

	select {
	case state := <-ch:
		if state.Running {
			t.Error("expected Running=false when no timer is set")
		}
	default:
		t.Fatal("expected a state to be pushed to MenuBarUpdates")
	}
}

func TestPushMenuBarState_RunningWhenTimerSet(t *testing.T) {
	ch := make(chan menubar.TimerState, 1)
	timer := &domain.ActiveTimer{ProjectID: "proj-1", Task: "Fix bug", StartedAt: time.Now().UTC()}
	m := Model{
		projects:       []domain.Project{{ID: "proj-1", Name: "Alpha"}},
		timer:          timer,
		MenuBarUpdates: ch,
	}
	m.pushMenuBarState()

	select {
	case state := <-ch:
		if !state.Running {
			t.Error("expected Running=true when timer is set")
		}
		if state.Project != "Alpha" {
			t.Errorf("expected Project='Alpha', got %q", state.Project)
		}
		if state.Task != "Fix bug" {
			t.Errorf("expected Task='Fix bug', got %q", state.Task)
		}
	default:
		t.Fatal("expected a state to be pushed to MenuBarUpdates")
	}
}

func TestPushMenuBarState_NilChannelDoesNotPanic(t *testing.T) {
	m := Model{
		projects: []domain.Project{{ID: "proj-1", Name: "Alpha"}},
	}
	// Must not panic when MenuBarUpdates is nil.
	m.pushMenuBarState()
}

func TestUpdate_TimerStartedPushesMenuBarState(t *testing.T) {
	ch := make(chan menubar.TimerState, 4)
	notifier := &recordingNotifier{}
	m := Model{
		notify:         notifier,
		projects:       []domain.Project{{ID: "proj-1", Name: "Alpha"}},
		MenuBarUpdates: ch,
	}

	timer, err := domain.NewActiveTimer("proj-1", "review PR", time.Now().UTC())
	if err != nil {
		t.Fatalf("failed to create timer: %v", err)
	}

	m.Update(timerStartedMsg{timer: timer})

	select {
	case state := <-ch:
		if !state.Running {
			t.Error("expected Running=true after timer started")
		}
		if state.Task != "review PR" {
			t.Errorf("expected Task='review PR', got %q", state.Task)
		}
	default:
		t.Fatal("expected menu bar state after timer started")
	}
}

func TestUpdate_TimerStoppedPushesIdleMenuBarState(t *testing.T) {
	ch := make(chan menubar.TimerState, 4)
	notifier := &recordingNotifier{}
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	timer := &domain.ActiveTimer{ProjectID: "proj-1", Task: "review PR", StartedAt: time.Now().UTC().Add(-time.Hour)}
	m := Model{
		notify:         notifier,
		store:          store,
		projects:       []domain.Project{{ID: "proj-1", Name: "Alpha"}},
		timer:          timer,
		MenuBarUpdates: ch,
	}

	entry, _ := timer.ToEntry(time.Now().UTC())
	m.Update(timerStoppedMsg{entry: entry, all: []domain.TimeEntry{entry}})

	select {
	case state := <-ch:
		if state.Running {
			t.Error("expected Running=false after timer stopped")
		}
	default:
		t.Fatal("expected menu bar state after timer stopped")
	}
}
