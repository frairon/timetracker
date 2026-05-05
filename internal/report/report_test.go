// ABOUTME: Tests for static HTML project report generation.
// ABOUTME: Verifies the generated report file exists and contains project and entry data.

package report_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/frairon/timetracker/internal/domain"
	"github.com/frairon/timetracker/internal/report"
)

func TestWriter_GenerateProjectReport(t *testing.T) {
	writer := report.Writer{Dir: t.TempDir()}
	project := domain.Project{ID: "proj-1", Name: "Alpha"}
	entries := []domain.TimeEntry{
		{
			ID:              "entry-1",
			ProjectID:       "proj-1",
			Task:            "Review PR",
			StartTime:       time.Date(2026, 5, 5, 9, 0, 0, 0, time.UTC),
			DurationSeconds: 3600,
		},
	}

	path, err := writer.GenerateProjectReport(project, entries)
	if err != nil {
		t.Fatalf("GenerateProjectReport failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read report: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "<html") {
		t.Fatalf("expected HTML content, got %q", content)
	}
	if !strings.Contains(content, "Alpha") {
		t.Fatalf("expected project name in report, got %q", content)
	}
	if !strings.Contains(content, "Review PR") {
		t.Fatalf("expected task in report, got %q", content)
	}
	if !strings.Contains(content, "1:00:00") {
		t.Fatalf("expected formatted duration in report, got %q", content)
	}
}
