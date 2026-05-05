package internal

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/mikekeehnen/type-righter/internal/ui"
)

func (m Model) View() tea.View {
	var (
		wpm      = ui.StatsStyle.SetString("WPM: ").Render(fmt.Sprintf("%.1f", m.Wpm()))
		accuracy = ui.StatsStyle.SetString("Accuracy: ").Render(fmt.Sprintf("%.1f%%", m.Accuracy()))
		intro    = ui.HelpStyle.Render("Type the sentence • backspace to fix • ctrl+c to quit")
		quit     = ui.HelpStyle.Render("Finished! Press ctrl+r to restart • ctrl+c to quit")
		prompt   = lipgloss.Wrap(m.renderPrompt(), 80, " ")
	)

	var helper string = intro

	if len(m.input) == len(m.prompt) {
		helper = quit
	}

	view := lipgloss.JoinVertical(lipgloss.Left, wpm, accuracy, "", prompt, "", helper)

	v := tea.NewView(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, view))
	v.AltScreen = true

	return v

}
