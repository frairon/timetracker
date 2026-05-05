// ABOUTME: Generates static HTML reports for projects and their tracked time entries.
// ABOUTME: Writes a self-contained HTML file to the reports directory under the configured data dir.

package report

import (
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/frairon/timetracker/internal/domain"
)

type projectReportData struct {
	GeneratedAt string
	ProjectName string
	Total       string
	Entries     []projectReportEntry
}

type projectReportEntry struct {
	StartedAt string
	Task      string
	Duration  string
}

// Writer creates static HTML reports in the configured output directory.
type Writer struct {
	Dir string
}

// GenerateProjectReport writes a static HTML report for a single project and returns its path.
func (w Writer) GenerateProjectReport(project domain.Project, entries []domain.TimeEntry) (string, error) {
	reportsDir := filepath.Join(w.Dir, "reports")
	if err := os.MkdirAll(reportsDir, 0700); err != nil {
		return "", fmt.Errorf("create reports dir: %w", err)
	}

	path := filepath.Join(reportsDir, reportFileName(project.Name, time.Now()))
	file, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("create report file: %w", err)
	}
	defer file.Close()

	data := projectReportData{
		GeneratedAt: time.Now().Local().Format("2006-01-02 15:04:05"),
		ProjectName: project.Name,
		Total:       formatDuration(domain.TotalDuration(entries)),
		Entries:     buildReportEntries(entries),
	}
	if err := projectReportTemplate.Execute(file, data); err != nil {
		return "", fmt.Errorf("render report: %w", err)
	}
	return path, nil
}

func buildReportEntries(entries []domain.TimeEntry) []projectReportEntry {
	reportEntries := make([]projectReportEntry, len(entries))
	for i, entry := range entries {
		reportEntries[i] = projectReportEntry{
			StartedAt: entry.StartTime.Local().Format("2006-01-02 15:04"),
			Task:      entry.Task,
			Duration:  formatSeconds(entry.DurationSeconds),
		}
	}
	return reportEntries
}

func reportFileName(projectName string, now time.Time) string {
	return fmt.Sprintf("%s-%s.html", slug(projectName), now.Format("20060102-150405"))
}

func slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "-")
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-':
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "project-report"
	}
	return b.String()
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := int(d.Hours())
	mins := int(d.Minutes()) % 60
	secs := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, mins, secs)
	}
	return fmt.Sprintf("%d:%02d", mins, secs)
}

func formatSeconds(secs int64) string {
	return formatDuration(time.Duration(secs) * time.Second)
}

var projectReportTemplate = template.Must(template.New("project-report").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{.ProjectName}} Report</title>
  <style>
    :root { color-scheme: light; }
    body {
      margin: 0;
      font-family: Georgia, "Iowan Old Style", "Palatino Linotype", serif;
      background: linear-gradient(180deg, #f7f3ea 0%, #efe6d4 100%);
      color: #1f1a14;
    }
    main {
      max-width: 980px;
      margin: 0 auto;
      padding: 48px 24px 64px;
    }
    .hero {
      background: rgba(255,255,255,0.72);
      border: 1px solid rgba(84,61,40,0.14);
      border-radius: 24px;
      padding: 28px 32px;
      box-shadow: 0 18px 45px rgba(71, 53, 34, 0.12);
    }
    h1 {
      margin: 0 0 12px;
      font-size: 2.4rem;
      line-height: 1.05;
    }
    .meta {
      display: flex;
      gap: 20px;
      flex-wrap: wrap;
      color: #5c4d3e;
      margin-top: 18px;
      font-size: 0.98rem;
    }
    .summary {
      margin-top: 32px;
      display: inline-block;
      padding: 14px 18px;
      border-radius: 16px;
      background: #231b14;
      color: #fff6ea;
      font-size: 1.1rem;
      letter-spacing: 0.02em;
    }
    table {
      width: 100%;
      border-collapse: collapse;
      margin-top: 28px;
      background: rgba(255,255,255,0.8);
      border-radius: 18px;
      overflow: hidden;
      box-shadow: 0 12px 28px rgba(71, 53, 34, 0.08);
    }
    th, td {
      text-align: left;
      padding: 14px 16px;
      border-bottom: 1px solid rgba(84,61,40,0.10);
    }
    th {
      background: #d9c2a1;
      color: #231b14;
      font-size: 0.84rem;
      text-transform: uppercase;
      letter-spacing: 0.08em;
    }
    tr:last-child td { border-bottom: none; }
    .empty {
      margin-top: 28px;
      padding: 20px 24px;
      border-radius: 18px;
      background: rgba(255,255,255,0.8);
      color: #5c4d3e;
    }
    @media (max-width: 700px) {
      h1 { font-size: 1.8rem; }
      main { padding: 24px 14px 40px; }
      .hero { padding: 22px 18px; }
      th, td { padding: 12px 10px; }
    }
  </style>
</head>
<body>
  <main>
    <section class="hero">
      <h1>{{.ProjectName}}</h1>
      <div class="meta">
        <span>Generated at {{.GeneratedAt}}</span>
        <span>{{len .Entries}} entries</span>
      </div>
      <div class="summary">Total tracked time: {{.Total}}</div>
    </section>
    {{if .Entries}}
    <table>
      <thead>
        <tr>
          <th>Started</th>
          <th>Task</th>
          <th>Duration</th>
        </tr>
      </thead>
      <tbody>
        {{range .Entries}}
        <tr>
          <td>{{.StartedAt}}</td>
          <td>{{.Task}}</td>
          <td>{{.Duration}}</td>
        </tr>
        {{end}}
      </tbody>
    </table>
    {{else}}
    <div class="empty">No entries were recorded for this project yet.</div>
    {{end}}
  </main>
</body>
</html>`))
