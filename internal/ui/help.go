// ABOUTME: Help view — displays all keybindings and their descriptions.
// ABOUTME: Opened via '?' from any list view; closed with esc.

package ui

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) renderHelp() string {
	sections := []struct {
		title string
		rows  [][2]string
	}{
		{
			title: "Navigation",
			rows: [][2]string{
				{"↑ / k", "move up"},
				{"↓ / j", "move down"},
				{"enter", "open project"},
				{"esc", "go back"},
				{"q / ctrl+c", "quit"},
			},
		},
		{
			title: "Projects",
			rows: [][2]string{
				{"n", "new project"},
				{"d", "delete project"},
			},
		},
		{
			title: "Time Entries",
			rows: [][2]string{
				{"n", "new manual entry with task"},
				{"r", "generate HTML report"},
				{"s", "start timer with task"},
				{"c", "continue timer from selected entry"},
				{"e", "edit selected entry"},
				{"space", "stop running timer"},
				{"d", "delete selected entry"},
			},
		},
	}

	var content []string
	for _, sec := range sections {
		content = append(content, styleSubtitle.Render(sec.title))
		for _, row := range sec.rows {
			key := styleInputLabel.Width(14).Render(row[0])
			desc := styleDim.Render(row[1])
			content = append(content, "  "+key+" "+desc)
		}
		content = append(content, "")
	}

	body := lipgloss.JoinVertical(lipgloss.Left, content...)
	modal := styleModal.Width(50).Render(
		lipgloss.JoinVertical(lipgloss.Left,
			styleModalTitle.Render("Keybindings"),
			"",
			body,
		),
	)

	topPad := (m.height - lipgloss.Height(modal)) / 2
	if topPad < 0 {
		topPad = 0
	}
	leftPad := (m.width - lipgloss.Width(modal)) / 2
	if leftPad < 0 {
		leftPad = 0
	}
	return lipgloss.NewStyle().PaddingTop(topPad).PaddingLeft(leftPad).Render(modal)
}

func (m Model) handleHelpKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, keys.Back) || key.Matches(msg, keys.Help) {
		m.view = viewProjects
	}
	return m, nil
}
