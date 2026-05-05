// ABOUTME: Confirm-delete overlay view — prompts the user to confirm destructive actions.
// ABOUTME: Runs the stored confirmAction on y, cancels on n or esc.

package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) renderConfirm() string {
	prompt := styleWarning.Render(fmt.Sprintf("Delete %s?", m.confirmTarget))
	hint := styleDim.Render("Press y to confirm, n or esc to cancel.")
	content := lipgloss.JoinVertical(lipgloss.Left, prompt, "", hint)
	modal := styleModal.Width(60).Render(content)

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

func (m Model) handleConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Confirm) || msg.Type == tea.KeyEnter:
		fn := m.confirmAction
		return m, func() tea.Msg { return fn() }

	case msg.String() == "n", key.Matches(msg, keys.Back):
		m.view = m.confirmReturnView
		m.confirmTarget = ""
		m.confirmAction = nil
	}
	return m, nil
}
