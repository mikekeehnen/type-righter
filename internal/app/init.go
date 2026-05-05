package internal

import (
	"strings"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"github.com/mikekeehnen/type-righter/internal/prompt"
)

func InitialModel(promptText string) Model {
	promptText = strings.TrimSpace(promptText)
	if promptText == "" {
		promptText = prompt.DefaultText
	}

	ti := textarea.New()
	ti.SetVirtualCursor(false)
	ti.SetStyles(textarea.DefaultStyles(true))
	ti.Focus()
	m := Model{
		prompt: []rune(promptText),
		input:  []rune{},
	}
	return m
}

func (m Model) restartWithPrompt(promptText string) Model {
	next := InitialModel(promptText)
	next.width = m.width
	next.height = m.height
	return next
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(textarea.Blink, tea.RequestBackgroundColor)
}
