package internal

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/mikekeehnen/type-righter/internal/prompt"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case "backspace":
			if !m.finished && len(m.input) > 0 {
				m.input = m.input[:len(m.input)-1]
			}

		case "ctrl+r":
			if m.finished {
				return m.restartWithPrompt(prompt.RandomDefaultPrompt()), nil
			}

		case "enter":
			if m.finished {
				return m, tea.Quit
			}

		default:
			if m.finished {
				return m, nil
			}

			if msg.Text != "" {
				if !m.started {
					m.started = true
					m.startedAt = time.Now()
				}
				m.input = append(m.input, []rune(msg.Text)[0])

				if len(m.input) >= len(m.prompt) {
					m.finished = true
					m.finishedAt = time.Now()
				}
			}
		}
	}

	return m, nil
}
