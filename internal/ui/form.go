// ABOUTME: Form overlay view — generic modal for text input with tab-navigation between fields.
// ABOUTME: Used for both project creation and manual time entry creation.

package ui

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// inputSpec describes one field in a form.
type inputSpec struct {
	placeholder string
	charLimit   int
	value       string // pre-filled initial value
}

// newInputs builds a slice of textinput.Model from specs, focusing the first.
func newInputs(specs []inputSpec) []textinput.Model {
	inputs := make([]textinput.Model, len(specs))
	for i, spec := range specs {
		inp := textinput.New()
		inp.Placeholder = spec.placeholder
		inp.CharLimit = spec.charLimit
		if spec.value != "" {
			inp.SetValue(spec.value)
		}
		if i == 0 {
			inp.Focus()
		}
		inputs[i] = inp
	}
	return inputs
}

func (m Model) renderForm() string {
	var lines []string
	lines = append(lines, styleModalTitle.Render(m.formTitle))

	for i, inp := range m.formInputs {
		label := ""
		if i < len(m.formLabels) {
			label = m.formLabels[i]
		}
		if label != "" {
			lines = append(lines, styleInputLabel.Render(label))
		}
		lines = append(lines, inp.View())
		lines = append(lines, "")
	}

	content := lipgloss.JoinVertical(lipgloss.Left, lines...)
	modalW := 50
	if m.width > 0 && m.width-8 < modalW {
		modalW = m.width - 8
	}
	modal := styleModal.Width(modalW).Render(content)

	// Centre the modal.
	topPad := (m.height - lipgloss.Height(modal)) / 2
	if topPad < 0 {
		topPad = 0
	}
	leftPad := (m.width - lipgloss.Width(modal)) / 2
	if leftPad < 0 {
		leftPad = 0
	}
	padded := lipgloss.NewStyle().PaddingTop(topPad).PaddingLeft(leftPad).Render(modal)
	return padded
}

func (m Model) handleFormKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Back):
		// Cancel — go back to previous view.
		if m.view == viewProjectForm {
			m.view = viewProjects
		} else {
			m.view = viewEntries
		}
		return m, nil

	case msg.Type == tea.KeyTab || msg.Type == tea.KeyShiftTab:
		// Advance or retreat focus between fields.
		m.formInputs[m.formFocusIdx].Blur()
		if msg.Type == tea.KeyTab {
			m.formFocusIdx = (m.formFocusIdx + 1) % len(m.formInputs)
		} else {
			m.formFocusIdx = (m.formFocusIdx - 1 + len(m.formInputs)) % len(m.formInputs)
		}
		m.formInputs[m.formFocusIdx].Focus()
		return m, nil

	case msg.Type == tea.KeyEnter:
		// On the last field, submit. Otherwise advance.
		if m.formFocusIdx == len(m.formInputs)-1 {
			return m.submitForm()
		}
		m.formInputs[m.formFocusIdx].Blur()
		m.formFocusIdx++
		m.formInputs[m.formFocusIdx].Focus()
		return m, nil
	}

	// Delegate keystrokes to the focused input.
	var cmd tea.Cmd
	m.formInputs[m.formFocusIdx], cmd = m.formInputs[m.formFocusIdx].Update(msg)
	return m, cmd
}

func (m Model) submitForm() (tea.Model, tea.Cmd) {
	values := make([]string, len(m.formInputs))
	for i, inp := range m.formInputs {
		values[i] = inp.Value()
	}
	fn := m.formSubmit
	return m, func() tea.Msg { return fn(values) }
}
