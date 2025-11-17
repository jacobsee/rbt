package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jacobsee/rbt/internal/app"
	"github.com/jacobsee/rbt/internal/ui/models"
	"github.com/jacobsee/rbt/internal/ui/views"
)

// Model is the main UI model that manages views
type Model struct {
	app         *app.App
	currentView models.View
	width       int
	height      int
	err         error
}

// New creates a new UI model
func New(application *app.App) *Model {
	m := &Model{
		app: application,
	}
	// Initialize with commit list view
	m.currentView = views.NewCommitList(application)
	return m
}

// Init initializes the UI
func (m *Model) Init() tea.Cmd {
	return m.currentView.Init()
}

// Update handles messages and updates the model
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case models.NavigateMsg:
		return m, m.navigateTo(msg.View)

	case models.ErrorMsg:
		m.err = msg.Err
		return m, nil

	case views.OpenCompareMsg:
		// Open comparison view
		newView := views.NewCompareView(m.app, msg.Commit, msg.UpstreamBranch, msg.DownstreamBranch, msg.CurrentBranch)
		// Pass current window size to the new view
		if m.width > 0 && m.height > 0 {
			newView.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
		}
		m.currentView = newView
		return m, newView.Init()

	case views.OpenRebaseFormMsg:
		// Open rebase form
		newView := views.NewRebaseFormView(m.app, msg.CurrentBranch, msg.UpstreamBranch, msg.DownstreamBranch)
		// Pass current window size to the new view
		if m.width > 0 && m.height > 0 {
			newView.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
		}
		m.currentView = newView
		return m, newView.Init()

	case views.StartRebaseMsg:
		// Open rebase progress view
		newView := views.NewRebaseProgressView(m.app, msg)
		// Pass current window size to the new view
		if m.width > 0 && m.height > 0 {
			newView.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
		}
		m.currentView = newView
		return m, newView.Init()
	}

	// Pass message to current view
	var cmd tea.Cmd
	m.currentView, cmd = m.currentView.Update(msg)
	return m, cmd
}

// View renders the UI
func (m *Model) View() string {
	if m.err != nil {
		return fmt.Sprintf("Error: %v\n\nPress q to quit", m.err)
	}
	return m.currentView.View()
}

// navigateTo switches to a different view
func (m *Model) navigateTo(viewType models.ViewType) tea.Cmd {
	var newView models.View

	switch viewType {
	case models.ViewHome:
		newView = views.NewCommitList(m.app)
	case models.ViewHelp:
		newView = views.NewHelp(m.app)
	default:
		return models.ShowError(fmt.Errorf("unknown view type: %d", viewType))
	}

	// Pass current window size to the new view
	if m.width > 0 && m.height > 0 {
		newView.Update(tea.WindowSizeMsg{Width: m.width, Height: m.height})
	}

	m.currentView = newView
	return newView.Init()
}
