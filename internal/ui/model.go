// ABOUTME: Root Bubbletea model — single Update dispatcher, view router, and state container.
// ABOUTME: All state mutations flow through here; view files contribute only rendering and key handlers.

package ui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/frairon/timetracker/internal/browser"
	"github.com/frairon/timetracker/internal/domain"
	"github.com/frairon/timetracker/internal/menubar"
	"github.com/frairon/timetracker/internal/notify"
	"github.com/frairon/timetracker/internal/report"
	"github.com/frairon/timetracker/internal/storage"
)

type reportGenerator interface {
	GenerateProjectReport(project domain.Project, entries []domain.TimeEntry) (string, error)
}

type browserOpener interface {
	Open(path string) error
}

// viewID identifies the currently active view.
type viewID int

const (
	viewProjects viewID = iota
	viewEntries
	viewProjectForm
	viewEntryForm
	viewTimerForm
	viewConfirmDelete
	viewHelp
)

// tickMsg fires once per second to refresh the live timer display.
type tickMsg time.Time

// errMsg carries a non-fatal error to show in the status bar.
type errMsg struct{ err error }

// statusMsg carries a success message to show in the status bar.
type statusMsg struct{ text string }

// Model is the root Bubbletea model; it owns all application state.
type Model struct {
	view   viewID
	store  *storage.Store
	notify notify.Notifier

	reportGenerator reportGenerator
	browserOpener   browserOpener

	// Data
	projects []domain.Project
	entries  []domain.TimeEntry
	timer    *domain.ActiveTimer

	// Selection
	selectedProjectIdx int
	selectedEntryIdx   int

	// Confirm-delete overlay
	confirmTarget     string
	confirmAction     func() tea.Msg
	confirmReturnView viewID

	// Form overlay
	formTitle    string
	formLabels   []string
	formInputs   []textinput.Model
	formFocusIdx int
	formSubmit   func(values []string) tea.Msg

	// Layout
	width  int
	height int

	// Status bar
	statusText  string
	statusIsErr bool
	statusAt    time.Time

	// MenuBarUpdates receives timer state on every tick and on timer start/stop.
	// A nil channel is silently ignored.
	MenuBarUpdates chan<- menubar.TimerState
}

// New initialises the model by loading all data from the store.
func New(store *storage.Store, notifier notify.Notifier) (Model, error) {
	projects, err := store.LoadProjects()
	if err != nil {
		return Model{}, fmt.Errorf("load projects: %w", err)
	}
	entries, err := store.LoadEntries()
	if err != nil {
		return Model{}, fmt.Errorf("load entries: %w", err)
	}
	timer, err := store.LoadActiveTimer()
	if err != nil {
		return Model{}, fmt.Errorf("load timer: %w", err)
	}
	return Model{
		view:            viewProjects,
		store:           store,
		notify:          notifier,
		reportGenerator: report.Writer{Dir: store.Dir()},
		browserOpener:   browser.SystemOpener{},
		projects:        projects,
		entries:         entries,
		timer:           timer,
	}, nil
}

// Init starts the one-second tick loop for live timer display.
func (m Model) Init() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// Update is the single dispatch point for all incoming messages.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tickMsg:
		m.pushMenuBarState()
		return m, tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })

	case errMsg:
		m.statusText, m.statusIsErr, m.statusAt = msg.err.Error(), true, time.Now()
		return m, nil

	case statusMsg:
		m.statusText, m.statusIsErr, m.statusAt = msg.text, false, time.Now()
		return m, nil

	case projectCreatedMsg:
		m.projects = msg.all
		m.view = viewProjects
		m.setStatus("Project created.", false)
		return m, nil

	case entryCreatedMsg:
		m.entries = msg.all
		m.view = viewEntries
		m.setStatus("Entry saved.", false)
		return m, nil

	case timerStartedMsg:
		m.timer = &msg.timer
		m.view = viewEntries
		m.setStatus("Timer started.", false)
		m.pushMenuBarState()
		_ = m.notify.Notify("tt — timer started", fmt.Sprintf("%s: %s", m.projectName(msg.timer.ProjectID), msg.timer.Task))
		return m, nil

	case timerStoppedMsg:
		m.timer = nil
		m.entries = msg.all
		m.view = viewEntries
		m.setStatus(fmt.Sprintf("Timer stopped — %s logged.", formatSeconds(msg.entry.DurationSeconds)), false)
		m.pushMenuBarState()
		_ = m.notify.Notify("tt — timer stopped", fmt.Sprintf("%s: %s", m.projectName(msg.entry.ProjectID), formatSeconds(msg.entry.DurationSeconds)))
		return m, nil

	case reportGeneratedMsg:
		m.setStatus(fmt.Sprintf("Report generated: %s", msg.path), false)
		return m, nil

	case projectDeletedMsg:
		m.projects = msg.projects
		m.entries = msg.entries
		if m.selectedProjectIdx >= len(m.projects) && m.selectedProjectIdx > 0 {
			m.selectedProjectIdx--
		}
		m.view = viewProjects
		m.setStatus("Project deleted.", false)
		return m, nil

	case entryDeletedMsg:
		m.entries = msg.entries
		if m.selectedEntryIdx >= len(domain.EntriesForProject(m.entries, m.currentProjectID())) && m.selectedEntryIdx > 0 {
			m.selectedEntryIdx--
		}
		m.view = viewEntries
		m.setStatus("Entry deleted.", false)
		return m, nil

	case entryUpdatedMsg:
		m.entries = msg.entries
		m.view = viewEntries
		m.setStatus("Entry updated.", false)
		return m, nil

	case tea.KeyMsg:
		// Ctrl+c always quits regardless of view.
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		switch m.view {
		case viewProjects:
			return m.handleProjectsKey(msg)
		case viewEntries:
			return m.handleEntriesKey(msg)
		case viewProjectForm, viewEntryForm, viewTimerForm:
			return m.handleFormKey(msg)
		case viewConfirmDelete:
			return m.handleConfirmKey(msg)
		case viewHelp:
			return m.handleHelpKey(msg)
		}
	}
	return m, nil
}

// View renders the full screen by composing header + body + footer.
func (m Model) View() string {
	if m.width == 0 {
		return "Loading…"
	}
	header := m.renderHeader()
	footer := m.renderFooter()
	headerH := lipgloss.Height(header)
	footerH := lipgloss.Height(footer)
	bodyH := m.height - headerH - footerH
	if bodyH < 1 {
		bodyH = 1
	}

	var body string
	switch m.view {
	case viewProjects:
		body = m.renderProjects()
	case viewEntries:
		body = m.renderEntries()
	case viewProjectForm, viewEntryForm, viewTimerForm:
		body = m.renderForm()
	case viewConfirmDelete:
		body = m.renderConfirm()
	case viewHelp:
		body = m.renderHelp()
	}

	bodyContainer := lipgloss.NewStyle().Width(m.width).Height(bodyH).Render(body)
	return lipgloss.JoinVertical(lipgloss.Left, header, bodyContainer, footer)
}

// renderHeader builds the top bar with title and live timer badge.
func (m Model) renderHeader() string {
	title := styleTitle.Render(" tt — time tracker ")
	var badge string
	if m.timer != nil {
		proj := m.projectName(m.timer.ProjectID)
		elapsed := formatDuration(m.timer.Elapsed())
		badge = styleTimerBadge.Render(fmt.Sprintf(" ⏱  %s  %s ", proj, elapsed))
	}
	gap := m.width - lipgloss.Width(title) - lipgloss.Width(badge)
	if gap < 0 {
		gap = 0
	}
	return title + lipgloss.NewStyle().Width(gap).Render("") + badge
}

// renderFooter builds the bottom bar with status and contextual help hints.
func (m Model) renderFooter() string {
	var hint string
	switch m.view {
	case viewProjects:
		hint = "↑/↓ navigate  •  enter open  •  n new  •  d delete  •  ? help  •  q quit"
	case viewEntries:
		hint = "↑/↓ navigate  •  n new entry  •  s start  •  c continue  •  e edit  •  r report  •  space stop  •  d delete  •  esc back  •  q quit"
	case viewProjectForm, viewEntryForm, viewTimerForm:
		hint = "tab next field  •  enter submit  •  esc cancel"
	case viewConfirmDelete:
		hint = "y confirm  •  n/esc cancel"
	case viewHelp:
		hint = "esc close"
	}
	var statusPart string
	if m.statusText != "" && time.Since(m.statusAt) < 5*time.Second {
		s := styleSuccess
		if m.statusIsErr {
			s = styleError
		}
		statusPart = s.Render(m.statusText) + "  "
	}
	return styleFooter.Width(m.width).Render(statusPart + styleDim.Render(hint))
}

// --- helpers ---

func (m Model) projectName(id string) string {
	for _, p := range m.projects {
		if p.ID == id {
			return p.Name
		}
	}
	return id
}

func (m Model) currentProjectID() string {
	if m.selectedProjectIdx < len(m.projects) {
		return m.projects[m.selectedProjectIdx].ID
	}
	return ""
}

func (m *Model) setStatus(text string, isErr bool) {
	m.statusText, m.statusIsErr, m.statusAt = text, isErr, time.Now()
}

// pushMenuBarState sends the current timer state to MenuBarUpdates if the channel is set.
func (m *Model) pushMenuBarState() {
	if m.MenuBarUpdates == nil {
		return
	}
	var state menubar.TimerState
	if m.timer != nil {
		state = menubar.TimerState{
			Running: true,
			Project: m.projectName(m.timer.ProjectID),
			Task:    m.timer.Task,
		}
	}
	select {
	case m.MenuBarUpdates <- state:
	default:
		// Non-blocking: drop the update if the receiver is busy.
	}
}

// formatDuration formats a duration as h:mm:ss or m:ss.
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

// formatSeconds formats a raw second count as a human-readable duration string.
func formatSeconds(secs int64) string {
	return formatDuration(time.Duration(secs) * time.Second)
}

// truncate shortens s to at most n runes, appending … if truncated.
func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	if n <= 1 {
		return string(runes[:n])
	}
	return string(runes[:n-1]) + "…"
}
