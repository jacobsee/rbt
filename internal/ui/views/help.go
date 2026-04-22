package views

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jacobsee/rbt/internal/app"
	"github.com/jacobsee/rbt/internal/ui/components"
	"github.com/jacobsee/rbt/internal/ui/models"
)

// Help is the help view
type Help struct {
	app *app.App
}

// NewHelp creates a new help view
func NewHelp(application *app.App) *Help {
	return &Help{
		app: application,
	}
}

// Init initializes the help view
func (h *Help) Init() tea.Cmd {
	return nil
}

// Update handles messages for the help view
func (h *Help) Update(msg tea.Msg) (models.View, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "backspace", "q":
			return h, models.Navigate(models.ViewHome)
		}
	}

	return h, nil
}

// View renders the help view
func (h *Help) View() string {
	var b strings.Builder

	// Title
	b.WriteString(components.TitleStyle.Render("📖 Help - Rebase Toolkit"))
	b.WriteString("\n\n")

	// About
	b.WriteString(components.SubtitleStyle.Render("About"))
	b.WriteString("\n\n")
	b.WriteString(components.TextStyle.Render("rbt helps maintain downstream forks by tracking which patches need"))
	b.WriteString("\n")
	b.WriteString(components.TextStyle.Render("to be carried forward during rebases."))
	b.WriteString("\n\n")

	// Key bindings
	b.WriteString(components.SubtitleStyle.Render("Key Bindings"))
	b.WriteString("\n\n")

	bindings := []struct {
		key  string
		desc string
	}{
		{"q, ctrl+c", "Quit the application"},
		{"?, h", "Show this help screen"},
		{"esc", "Go back to commit list"},
		{"↑/↓, j/k", "Navigate commit list"},
		{"g / G", "Jump to top / bottom"},
		{"Enter", "Compare commit (PRESENT commits only)"},
		{"a", "AI semantic analysis (in compare view)"},
		{"r", "Refresh commit status"},
	}

	for _, binding := range bindings {
		b.WriteString("  ")
		b.WriteString(components.RenderKeyHelp(binding.key, binding.desc))
		b.WriteString("\n")
	}

	b.WriteString("\n")

	// Commit prefixes
	b.WriteString(components.SubtitleStyle.Render("Commit Prefixes"))
	b.WriteString("\n\n")
	b.WriteString(components.TextStyle.Render("UPSTREAM: <carry>:   - Patches to carry forward indefinitely"))
	b.WriteString("\n")
	b.WriteString(components.TextStyle.Render("UPSTREAM: <drop>:    - Commits that should not be carried"))
	b.WriteString("\n")
	b.WriteString(components.TextStyle.Render("UPSTREAM: 12345:     - Pending upstream PR (number = PR #)"))
	b.WriteString("\n\n")

	// Commit statuses
	b.WriteString(components.SubtitleStyle.Render("Commit Status"))
	b.WriteString("\n\n")
	b.WriteString(components.SuccessStyle.Render("✓ PRESENT"))
	b.WriteString(components.TextStyle.Render("  - In downstream, present on current branch"))
	b.WriteString("\n")
	b.WriteString(components.TextStyle.Render("              Press Enter to compare downstream vs current"))
	b.WriteString("\n")
	b.WriteString(components.ErrorStyle.Render("✗ MISSING"))
	b.WriteString(components.TextStyle.Render("  - In downstream, missing on current branch"))
	b.WriteString("\n")
	b.WriteString(components.SubtitleStyle.Render("+ NEW    "))
	b.WriteString(components.TextStyle.Render("  - Not in downstream, new on current branch"))
	b.WriteString("\n\n")

	// Configuration info
	b.WriteString(components.SubtitleStyle.Render("Configuration"))
	b.WriteString("\n\n")
	b.WriteString(components.TextStyle.Render("Configuration is loaded from .rbt file in the current directory."))
	b.WriteString("\n")
	b.WriteString(components.TextStyle.Render("Configure upstream_branch and downstream_branch in the git section."))
	b.WriteString("\n")
	b.WriteString(components.TextStyle.Render("Use --config flag to specify a different location."))
	b.WriteString("\n\n")

	// Footer
	b.WriteString(components.HelpStyle.Render("Press esc to go back"))

	return b.String()
}

// Type returns the view type
func (h *Help) Type() models.ViewType {
	return models.ViewHelp
}
