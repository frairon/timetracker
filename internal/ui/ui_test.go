// ABOUTME: Unit tests for UI utility functions: duration parsing and formatting.
// ABOUTME: Covers the human-readable duration parser used in the manual entry form.

package ui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/frairon/timetracker/internal/domain"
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
