// ABOUTME: Entries view — renders time entries for the selected project.
// ABOUTME: Handles entry-level keybindings: navigate, start/stop timer, manual add, delete.

package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/frairon/timetracker/internal/domain"
)

func (m Model) renderEntries() string {
	if m.selectedProjectIdx >= len(m.projects) {
		return styleEmpty.Render("No project selected.")
	}
	project := m.projects[m.selectedProjectIdx]
	entries := domain.EntriesForProject(m.entries, project.ID)

	titleLine := styleSubtitle.Render(project.Name)

	var timerLine string
	if m.timer != nil && m.timer.ProjectID == project.ID {
		timerLine = styleTimerBadge.Render(fmt.Sprintf(" ⏱  Running: %s  %s  press space to stop ", m.timer.Task, formatDuration(m.timer.Elapsed())))
	}

	if len(entries) == 0 && timerLine == "" {
		return lipgloss.JoinVertical(lipgloss.Left,
			titleLine,
			styleEmpty.Render("No entries yet.\n\nPress n to add a manual entry, or s to start a timer with a task."),
		)
	}

	cols := entryCols(m.width)
	header := styleTableHeader.Width(m.width).Render(
		entryRow("DATE", "TASK", "DURATION", cols),
	)

	rows := make([]string, len(entries))
	for i, e := range entries {
		date := e.StartTime.Local().Format("2006-01-02 15:04")
		row := entryRow(date, e.Task, formatSeconds(e.DurationSeconds), cols)
		style := styleNormalRow
		if i == m.selectedEntryIdx {
			style = styleSelectedRow
		}
		rows[i] = style.Width(m.width).Render(row)
	}

	total := domain.TotalDuration(entries)
	totalLine := styleDim.Render(fmt.Sprintf("  Total: %s", formatTotalDuration(total)))

	parts := []string{titleLine}
	if timerLine != "" {
		parts = append(parts, timerLine)
	}
	parts = append(parts, header)
	if len(rows) > 0 {
		parts = append(parts, strings.Join(rows, "\n"))
	}
	parts = append(parts, totalLine)
	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

func (m Model) handleEntriesKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	entries := domain.EntriesForProject(m.entries, m.currentProjectID())

	switch {
	case key.Matches(msg, keys.Quit):
		return m, tea.Quit

	case key.Matches(msg, keys.Back):
		m.view = viewProjects
		return m, nil

	case key.Matches(msg, keys.Up):
		if m.selectedEntryIdx > 0 {
			m.selectedEntryIdx--
		}

	case key.Matches(msg, keys.Down):
		if m.selectedEntryIdx < len(entries)-1 {
			m.selectedEntryIdx++
		}

	case key.Matches(msg, keys.New):
		m.openEntryForm()

	case key.Matches(msg, keys.Report):
		return m, m.buildGenerateReportCmd()

	case key.Matches(msg, keys.Start):
		if m.timer != nil {
			m.setStatus("A timer is already running. Stop it first (space).", true)
			return m, nil
		}
		m.openTimerForm()
		return m, nil

	case key.Matches(msg, keys.Stop):
		if m.timer == nil {
			m.setStatus("No timer is running.", true)
			return m, nil
		}
		return m, m.buildStopTimerCmd()

	case key.Matches(msg, keys.Continue):
		if m.timer != nil {
			m.setStatus("A timer is already running. Stop it first (space).", true)
			return m, nil
		}
		if len(entries) == 0 || m.selectedEntryIdx >= len(entries) {
			m.setStatus("No entry selected.", true)
			return m, nil
		}
		e := entries[m.selectedEntryIdx]
		return m, m.buildContinueFromEntryCmd(e)

	case key.Matches(msg, keys.Edit):
		if len(entries) == 0 || m.selectedEntryIdx >= len(entries) {
			return m, nil
		}
		m.openEditEntryForm(entries[m.selectedEntryIdx])
		return m, nil

	case key.Matches(msg, keys.Delete):
		if len(entries) > 0 && m.selectedEntryIdx < len(entries) {
			e := entries[m.selectedEntryIdx]
			m.confirmTarget = fmt.Sprintf("entry on %s (%s)", e.StartTime.Local().Format("2006-01-02"), formatSeconds(e.DurationSeconds))
			m.confirmAction = m.buildDeleteEntryFn(e.ID)
			m.confirmReturnView = viewEntries
			m.view = viewConfirmDelete
		}

	case key.Matches(msg, keys.Help):
		m.view = viewHelp
	}

	return m, nil
}

func (m *Model) openEntryForm() {
	m.formTitle = "New Entry — " + m.projects[m.selectedProjectIdx].Name
	m.formLabels = []string{"Task", "Duration (e.g. 1h30m, 45m, 2h)"}
	m.formInputs = newInputs([]inputSpec{
		{placeholder: "Task…", charLimit: 200},
		{placeholder: "Duration, e.g. 1h30m or 45m…", charLimit: 20},
	})
	m.formFocusIdx = 0
	m.formSubmit = m.buildCreateEntryFn()
	m.view = viewEntryForm
}

func (m *Model) openTimerForm() {
	m.formTitle = "Start Timer — " + m.projects[m.selectedProjectIdx].Name
	m.formLabels = []string{"Task"}
	m.formInputs = newInputs([]inputSpec{{placeholder: "Task…", charLimit: 200}})
	m.formFocusIdx = 0
	m.formSubmit = m.buildStartTimerFn()
	m.view = viewTimerForm
}

func (m *Model) buildCreateEntryFn() func(values []string) tea.Msg {
	store := m.store
	projectID := m.currentProjectID()
	existing := m.entries
	return func(values []string) tea.Msg {
		task := strings.TrimSpace(values[0])
		dur, err := parseDuration(strings.TrimSpace(values[1]))
		if err != nil {
			return errMsg{fmt.Errorf("invalid duration: %w", err)}
		}
		e, err := domain.NewTimeEntry(projectID, task, nowUTC(), dur)
		if err != nil {
			return errMsg{err}
		}
		all := append(existing, e)
		if err := store.SaveEntries(all); err != nil {
			return errMsg{err}
		}
		return entryCreatedMsg{entry: e, all: all}
	}
}

func (m *Model) buildStartTimerFn() func(values []string) tea.Msg {
	store := m.store
	projectID := m.currentProjectID()
	return func(values []string) tea.Msg {
		task := strings.TrimSpace(values[0])
		t, err := domain.NewActiveTimer(projectID, task, nowUTC())
		if err != nil {
			return errMsg{err}
		}
		if err := store.SaveActiveTimer(&t); err != nil {
			return errMsg{err}
		}
		return timerStartedMsg{timer: t}
	}
}

func (m *Model) buildGenerateReportCmd() tea.Cmd {
	return func() tea.Msg {
		if m.selectedProjectIdx >= len(m.projects) {
			return errMsg{fmt.Errorf("no project selected")}
		}
		if m.reportGenerator == nil {
			return errMsg{fmt.Errorf("report generator is not configured")}
		}
		if m.browserOpener == nil {
			return errMsg{fmt.Errorf("browser opener is not configured")}
		}

		project := m.projects[m.selectedProjectIdx]
		entries := domain.EntriesForProject(m.entries, project.ID)

		path, err := m.reportGenerator.GenerateProjectReport(project, entries)
		if err != nil {
			return errMsg{err}
		}
		if err := m.browserOpener.Open(path); err != nil {
			return errMsg{err}
		}
		return reportGeneratedMsg{path: path}
	}
}

func (m *Model) buildStopTimerCmd() tea.Cmd {
	store := m.store
	timer := m.timer
	existing := m.entries
	return func() tea.Msg {
		entry, err := timer.ToEntry(nowUTC())
		if err != nil {
			return errMsg{err}
		}
		all := append(existing, entry)
		if err := store.SaveEntries(all); err != nil {
			return errMsg{err}
		}
		if err := store.ClearActiveTimer(); err != nil {
			return errMsg{err}
		}
		return timerStoppedMsg{entry: entry, all: all}
	}
}

func (m *Model) buildDeleteEntryFn(entryID string) func() tea.Msg {
	store := m.store
	entries := m.entries
	return func() tea.Msg {
		var newEntries []domain.TimeEntry
		for _, e := range entries {
			if e.ID != entryID {
				newEntries = append(newEntries, e)
			}
		}
		if newEntries == nil {
			newEntries = []domain.TimeEntry{}
		}
		if err := store.SaveEntries(newEntries); err != nil {
			return errMsg{err}
		}
		return entryDeletedMsg{entryID: entryID, entries: newEntries}
	}
}

func (m *Model) openEditEntryForm(e domain.TimeEntry) {
	m.formTitle = "Edit Entry — " + m.projects[m.selectedProjectIdx].Name
	m.formLabels = []string{"Task", "Duration (e.g. 1h30m, 45m, 2h)"}
	m.formInputs = newInputs([]inputSpec{
		{placeholder: "Task…", charLimit: 200, value: e.Task},
		{placeholder: "Duration, e.g. 1h30m or 45m…", charLimit: 20, value: formatDurationForEdit(e.DurationSeconds)},
	})
	m.formFocusIdx = 0
	m.formSubmit = m.buildEditEntryFn(e.ID)
	m.view = viewEntryForm
}

func (m *Model) buildContinueFromEntryCmd(e domain.TimeEntry) tea.Cmd {
	store := m.store
	projectID := e.ProjectID
	task := e.Task
	return func() tea.Msg {
		t, err := domain.NewActiveTimer(projectID, task, nowUTC())
		if err != nil {
			return errMsg{err}
		}
		if err := store.SaveActiveTimer(&t); err != nil {
			return errMsg{err}
		}
		return timerStartedMsg{timer: t}
	}
}

func (m *Model) buildEditEntryFn(entryID string) func(values []string) tea.Msg {
	store := m.store
	entries := m.entries
	return func(values []string) tea.Msg {
		task := strings.TrimSpace(values[0])
		dur, err := parseDuration(strings.TrimSpace(values[1]))
		if err != nil {
			return errMsg{fmt.Errorf("invalid duration: %w", err)}
		}
		var updated []domain.TimeEntry
		var found domain.TimeEntry
		for _, e := range entries {
			if e.ID == entryID {
				e.Task = task
				e.DurationSeconds = int64(dur.Seconds())
				found = e
			}
			updated = append(updated, e)
		}
		if err := store.SaveEntries(updated); err != nil {
			return errMsg{err}
		}
		return entryUpdatedMsg{entry: found, entries: updated}
	}
}

// formatDurationForEdit converts a raw second count to a compact human-readable
// edit string (e.g. "1h30m", "45m", "2h", "90s").
func formatDurationForEdit(secs int64) string {
	d := time.Duration(secs) * time.Second
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	var result string
	if h > 0 {
		result += fmt.Sprintf("%dh", h)
	}
	if m > 0 {
		result += fmt.Sprintf("%dm", m)
	}
	if s > 0 {
		result += fmt.Sprintf("%ds", s)
	}
	if result == "" {
		result = "0s"
	}
	return result
}

// --- layout helpers ---

type entryColWidths [3]int

func entryCols(total int) entryColWidths {
	fixed := 18 + 10 // DATE + DURATION
	desc := total - fixed - 4
	if desc < 10 {
		desc = 10
	}
	return entryColWidths{18, desc, 10}
}

func entryRow(date, desc, dur string, c entryColWidths) string {
	return fmt.Sprintf("%-*s  %-*s  %-*s",
		c[0], truncate(date, c[0]),
		c[1], truncate(desc, c[1]),
		c[2], truncate(dur, c[2]),
	)
}
