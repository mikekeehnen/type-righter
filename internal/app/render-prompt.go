package internal

import (
	"strings"

	"github.com/mikekeehnen/type-righter/internal/ui"
)

func (m Model) renderPrompt() string {
	var b strings.Builder

	for i, expected := range m.prompt {
		if i >= len(m.input) {
			b.WriteString(ui.PendingStyle.Render(string(expected)))
			continue
		}

		typed := m.input[i]
		if typed == expected {
			b.WriteString(ui.CorrectStyle.Render(string(typed)))
			continue
		}

		b.WriteString(ui.IncorrectStyle.Render(string(typed)))
	}

	return b.String()
}
