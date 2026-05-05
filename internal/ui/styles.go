// ABOUTME: Lipgloss style definitions shared across all TUI views.
// ABOUTME: Centralizes colors, borders, and layout constants for consistent appearance.

package ui

import "github.com/charmbracelet/lipgloss"

var (
	colorPrimary  = lipgloss.Color("#7C3AED")
	colorAccent   = lipgloss.Color("#A78BFA")
	colorDim      = lipgloss.Color("#6B7280")
	colorText     = lipgloss.Color("#F9FAFB")
	colorError    = lipgloss.Color("#EF4444")
	colorSuccess  = lipgloss.Color("#10B981")
	colorWarning  = lipgloss.Color("#F59E0B")
	colorTimer    = lipgloss.Color("#34D399")
	colorBorder   = lipgloss.Color("#374151")
	colorSelected = lipgloss.Color("#4C1D95")
)

var (
	styleTitle = lipgloss.NewStyle().
			Foreground(colorText).
			Background(colorPrimary).
			Bold(true).
			Padding(0, 1)

	styleDim = lipgloss.NewStyle().Foreground(colorDim)

	styleError   = lipgloss.NewStyle().Foreground(colorError)
	styleSuccess = lipgloss.NewStyle().Foreground(colorSuccess)
	styleWarning = lipgloss.NewStyle().Foreground(colorWarning)

	styleTimerBadge = lipgloss.NewStyle().
			Foreground(colorTimer).
			Background(lipgloss.Color("#064E3B")).
			Padding(0, 1).
			Bold(true)

	styleTableHeader = lipgloss.NewStyle().
				Foreground(colorAccent).
				Bold(true).
				BorderStyle(lipgloss.NormalBorder()).
				BorderBottom(true).
				BorderForeground(colorBorder)

	styleSelectedRow = lipgloss.NewStyle().
				Background(colorSelected).
				Foreground(colorText)

	styleNormalRow = lipgloss.NewStyle().Foreground(colorText)

	styleFooter = lipgloss.NewStyle().
			Foreground(colorDim).
			BorderStyle(lipgloss.NormalBorder()).
			BorderTop(true).
			BorderForeground(colorBorder)

	styleModal = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorPrimary).
			Padding(1, 2)

	styleModalTitle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true).
			MarginBottom(1)

	styleInputLabel = lipgloss.NewStyle().Foreground(colorAccent)

	styleSubtitle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true)

	styleEmpty = lipgloss.NewStyle().
			Foreground(colorDim).
			Padding(2, 4)
)
