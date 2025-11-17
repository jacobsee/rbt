package views

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jacobsee/rbt/internal/app"
	"github.com/jacobsee/rbt/internal/ui/components"
	"github.com/jacobsee/rbt/internal/ui/models"
)

// RebaseFormView shows a form to collect update rebase parameters
type RebaseFormView struct {
	app              *app.App
	currentBranch    string
	upstreamBranch   string
	downstreamBranch string

	// Form fields
	newBranchName string
	upstreamTag   string
	rebaseOnto    string

	// Form state
	focusedField int // 0 = branch name, 1 = upstream tag, 2 = rebase onto
	width        int
	height       int
}

// NewRebaseFormView creates a new rebase form view
func NewRebaseFormView(application *app.App, currentBranch, upstreamBranch, downstreamBranch string) *RebaseFormView {
	return &RebaseFormView{
		app:              application,
		currentBranch:    currentBranch,
		upstreamBranch:   upstreamBranch,
		downstreamBranch: downstreamBranch,
		focusedField:     0,
		rebaseOnto:       downstreamBranch, // Default to downstream branch
	}
}

// Init initializes the rebase form view
func (r *RebaseFormView) Init() tea.Cmd {
	return nil
}

// Update handles messages for the rebase form view
func (r *RebaseFormView) Update(msg tea.Msg) (models.View, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		r.width = msg.Width
		r.height = msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "q":
			// Go back to commit list
			return r, models.Navigate(models.ViewHome)

		case "tab", "down":
			// Move to next field
			r.focusedField = (r.focusedField + 1) % 3

		case "shift+tab", "up":
			// Move to previous field
			r.focusedField = (r.focusedField - 1 + 3) % 3

		case "enter":
			// Submit form if all fields are filled
			if r.newBranchName != "" && r.upstreamTag != "" && r.rebaseOnto != "" {
				return r, r.startRebase()
			}

		case "backspace":
			// Delete character from focused field
			switch r.focusedField {
			case 0:
				if len(r.newBranchName) > 0 {
					r.newBranchName = r.newBranchName[:len(r.newBranchName)-1]
				}
			case 1:
				if len(r.upstreamTag) > 0 {
					r.upstreamTag = r.upstreamTag[:len(r.upstreamTag)-1]
				}
			case 2:
				if len(r.rebaseOnto) > 0 {
					r.rebaseOnto = r.rebaseOnto[:len(r.rebaseOnto)-1]
				}
			}

		default:
			// Add character to focused field
			if len(msg.String()) == 1 {
				switch r.focusedField {
				case 0:
					r.newBranchName += msg.String()
				case 1:
					r.upstreamTag += msg.String()
				case 2:
					r.rebaseOnto += msg.String()
				}
			}
		}
	}

	return r, nil
}

// startRebase creates a message to start the rebase process
func (r *RebaseFormView) startRebase() tea.Cmd {
	return func() tea.Msg {
		return StartRebaseMsg{
			NewBranchName:    r.newBranchName,
			UpstreamTag:      r.upstreamTag,
			RebaseOnto:       r.rebaseOnto,
			CurrentBranch:    r.currentBranch,
			UpstreamBranch:   r.upstreamBranch,
			DownstreamBranch: r.downstreamBranch,
		}
	}
}

// StartRebaseMsg is sent when starting the rebase process
type StartRebaseMsg struct {
	NewBranchName    string
	UpstreamTag      string
	RebaseOnto       string
	CurrentBranch    string
	UpstreamBranch   string
	DownstreamBranch string
}

// View renders the rebase form view
func (r *RebaseFormView) View() string {
	var b strings.Builder

	// Title
	b.WriteString(components.TitleStyle.Render("Update Rebase"))
	b.WriteString("\n\n")

	// Instructions
	b.WriteString(components.MutedStyle.Render("Fill in the details for the update rebase operation."))
	b.WriteString("\n\n")

	// Form fields
	fieldStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7D56F4")).
		Padding(0, 1).
		Width(50)

	focusedStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#00BFFF")).
		Padding(0, 1).
		Width(50).
		Bold(true)

	// Field 1: New branch name
	label1 := components.TextStyle.Render("New branch name:")
	b.WriteString(label1)
	b.WriteString("\n")

	value1 := r.newBranchName
	if value1 == "" {
		value1 = components.MutedStyle.Render("e.g., rebase-v2.0")
	}

	if r.focusedField == 0 {
		b.WriteString(focusedStyle.Render(value1 + "█"))
	} else {
		b.WriteString(fieldStyle.Render(value1))
	}
	b.WriteString("\n\n")

	// Field 2: Upstream tag
	label2 := components.TextStyle.Render("Upstream tag:")
	b.WriteString(label2)
	b.WriteString("\n")

	value2 := r.upstreamTag
	if value2 == "" {
		value2 = components.MutedStyle.Render("e.g., v2.0.0")
	}

	if r.focusedField == 1 {
		b.WriteString(focusedStyle.Render(value2 + "█"))
	} else {
		b.WriteString(fieldStyle.Render(value2))
	}
	b.WriteString("\n\n")

	// Field 3: Branch to rebase onto
	label3 := components.TextStyle.Render("Downstream branch to rebase onto:")
	b.WriteString(label3)
	b.WriteString("\n")

	value3 := r.rebaseOnto
	if value3 == "" {
		value3 = components.MutedStyle.Render(r.downstreamBranch)
	}

	if r.focusedField == 2 {
		b.WriteString(focusedStyle.Render(value3 + "█"))
	} else {
		b.WriteString(fieldStyle.Render(value3))
	}
	b.WriteString("\n\n")

	// Help text
	canSubmit := r.newBranchName != "" && r.upstreamTag != "" && r.rebaseOnto != ""
	if canSubmit {
		b.WriteString(components.HelpStyle.Render("↑/↓ Tab/Shift+Tab: navigate • Enter: start rebase • esc/q: cancel"))
	} else {
		b.WriteString(components.HelpStyle.Render("↑/↓ Tab/Shift+Tab: navigate • esc/q: cancel"))
		b.WriteString("\n")
		b.WriteString(components.ErrorStyle.Render("Please fill in all fields to continue"))
	}

	return b.String()
}

// Type returns the view type
func (r *RebaseFormView) Type() models.ViewType {
	return models.ViewRebaseForm
}
