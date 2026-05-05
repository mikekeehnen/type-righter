package ui

import "charm.land/lipgloss/v2"

var (
	TitleStyle        = lipgloss.NewStyle().Bold(true)
	HelpStyle         = lipgloss.NewStyle().Faint(true)
	StatsStyle        = lipgloss.NewStyle().Inherit(HelpStyle)
	CorrectStyle      = lipgloss.NewStyle().Foreground(lipgloss.Green)
	IncorrectStyle    = lipgloss.NewStyle().Underline(true).Foreground(lipgloss.Red)
	PendingStyle      = lipgloss.NewStyle().Faint(true)
	ActiveLineStyle   = lipgloss.NewStyle().Bold(true)
	InactiveLineStyle = lipgloss.NewStyle().Faint(true)
)
