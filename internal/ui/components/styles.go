package components

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	// Color palette
	primaryColor   = lipgloss.Color("#7D56F4")
	secondaryColor = lipgloss.Color("#00BFFF")
	successColor   = lipgloss.Color("#04B575")
	warningColor   = lipgloss.Color("#FF9500")
	errorColor     = lipgloss.Color("#FF3B30")
	mutedColor     = lipgloss.Color("#666666")

	// Title styles
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(primaryColor).
			MarginBottom(1)

	// Subtitle styles
	SubtitleStyle = lipgloss.NewStyle().
			Foreground(secondaryColor).
			MarginBottom(1)

	// Normal text
	TextStyle = lipgloss.NewStyle()

	// Muted text
	MutedStyle = lipgloss.NewStyle().
			Foreground(mutedColor)

	// Help text
	HelpStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			MarginTop(1)

	// Error text
	ErrorStyle = lipgloss.NewStyle().
			Foreground(errorColor).
			Bold(true)

	// Success text
	SuccessStyle = lipgloss.NewStyle().
			Foreground(successColor)

	// Key binding style
	KeyStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true)

	// Description style for key bindings
	DescStyle = lipgloss.NewStyle().
			Foreground(mutedColor)

	// Box style for containers
	BoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			Padding(1, 2)
)

// RenderKeyHelp renders a key binding help text
func RenderKeyHelp(key, description string) string {
	return KeyStyle.Render(key) + " " + DescStyle.Render(description)
}
