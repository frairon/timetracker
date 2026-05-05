// ABOUTME: Projects list view — renders the project table with totals.
// ABOUTME: Handles project-level keybindings: navigate, open, create, delete.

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

func (m Model) renderProjects() string {
	titleLine := styleSubtitle.Render("Projects")

	if len(m.projects) == 0 {
		return lipgloss.JoinVertical(lipgloss.Left,
			titleLine,
			styleEmpty.Render("No projects yet. Press n to create one."),
		)
	}

	cols := projectCols(m.width)
	header := styleTableHeader.Width(m.width).Render(
		projectRow("PROJECT", "ENTRIES", "TOTAL TIME", "CREATED", cols),
	)

	rows := make([]string, len(m.projects))
	for i, p := range m.projects {
		pEntries := domain.EntriesForProject(m.entries, p.ID)
		total := domain.TotalDuration(pEntries)
		created := p.CreatedAt.Local().Format("2006-01-02")

		// Mark if this project has the running timer.
		name := p.Name
		if m.timer != nil && m.timer.ProjectID == p.ID {
			name = "⏱ " + name
		}

		row := projectRow(name,
			fmt.Sprintf("%d", len(pEntries)),
			formatTotalDuration(total),
			created,
			cols,
		)
		style := styleNormalRow
		if i == m.selectedProjectIdx {
			style = styleSelectedRow
		}
		rows[i] = style.Width(m.width).Render(row)
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		titleLine,
		header,
		strings.Join(rows, "\n"),
	)
}

func (m Model) handleProjectsKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Quit):
		return m, tea.Quit

	case key.Matches(msg, keys.Up):
		if m.selectedProjectIdx > 0 {
			m.selectedProjectIdx--
		}

	case key.Matches(msg, keys.Down):
		if m.selectedProjectIdx < len(m.projects)-1 {
			m.selectedProjectIdx++
		}

	case key.Matches(msg, keys.Select):
		if len(m.projects) > 0 {
			m.view = viewEntries
			m.selectedEntryIdx = 0
		}

	case key.Matches(msg, keys.New):
		m.openProjectForm()

	case key.Matches(msg, keys.Delete):
		if len(m.projects) > 0 {
			p := m.projects[m.selectedProjectIdx]
			m.confirmTarget = fmt.Sprintf("project %q and all its entries", p.Name)
			m.confirmAction = m.buildDeleteProjectFn(p.ID)
			m.confirmReturnView = viewProjects
			m.view = viewConfirmDelete
		}

	case key.Matches(msg, keys.Help):
		m.view = viewHelp
	}

	return m, nil
}

func (m *Model) openProjectForm() {
	m.formTitle = "New Project"
	m.formLabels = []string{"Project name"}
	m.formInputs = newInputs([]inputSpec{
		{placeholder: "Project name…", charLimit: 100},
	})
	m.formFocusIdx = 0
	m.formSubmit = m.buildCreateProjectFn()
	m.view = viewProjectForm
}

func (m *Model) buildCreateProjectFn() func(values []string) tea.Msg {
	store := m.store
	existing := m.projects
	return func(values []string) tea.Msg {
		name := strings.TrimSpace(values[0])
		p, err := domain.NewProject(name)
		if err != nil {
			return errMsg{err}
		}
		all := append(existing, p)
		if err := store.SaveProjects(all); err != nil {
			return errMsg{err}
		}
		return projectCreatedMsg{project: p, all: all}
	}
}

func (m *Model) buildDeleteProjectFn(projectID string) func() tea.Msg {
	store := m.store
	projects := m.projects
	entries := m.entries
	return func() tea.Msg {
		var newProjects []domain.Project
		for _, p := range projects {
			if p.ID != projectID {
				newProjects = append(newProjects, p)
			}
		}
		if newProjects == nil {
			newProjects = []domain.Project{}
		}
		if err := store.SaveProjects(newProjects); err != nil {
			return errMsg{err}
		}
		var newEntries []domain.TimeEntry
		for _, e := range entries {
			if e.ProjectID != projectID {
				newEntries = append(newEntries, e)
			}
		}
		if newEntries == nil {
			newEntries = []domain.TimeEntry{}
		}
		if err := store.SaveEntries(newEntries); err != nil {
			return errMsg{err}
		}
		return projectDeletedMsg{projectID: projectID, projects: newProjects, entries: newEntries}
	}
}

// --- layout helpers ---

type projectColWidths [4]int

func projectCols(total int) projectColWidths {
	fixed := 10 + 12 + 12 // ENTRIES + TOTAL TIME + CREATED
	name := total - fixed - 6
	if name < 12 {
		name = 12
	}
	return projectColWidths{name, 10, 12, 12}
}

func projectRow(name, entries, total, created string, c projectColWidths) string {
	return fmt.Sprintf("%-*s  %-*s  %-*s  %-*s",
		c[0], truncate(name, c[0]),
		c[1], truncate(entries, c[1]),
		c[2], truncate(total, c[2]),
		c[3], truncate(created, c[3]),
	)
}

func formatTotalDuration(d time.Duration) string {
	if d == 0 {
		return "—"
	}
	return formatDuration(d)
}
