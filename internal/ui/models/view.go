package models

import (
	tea "github.com/charmbracelet/bubbletea"
)

// ViewType represents different views in the application
type ViewType int

const (
	ViewHome ViewType = iota
	ViewHelp
	ViewCompare
	ViewRebaseForm
	ViewRebaseProgress
	// Add more views here as needed
	// ViewSettings
	// ViewList
)

// View is an interface that all views must implement
type View interface {
	// Init initializes the view
	Init() tea.Cmd

	// Update handles messages and updates the view state
	Update(msg tea.Msg) (View, tea.Cmd)

	// View renders the view
	View() string

	// Type returns the view type
	Type() ViewType
}

// NavigateMsg is sent when navigating to a different view
type NavigateMsg struct {
	View ViewType
}

// Navigate creates a navigation message
func Navigate(view ViewType) tea.Cmd {
	return func() tea.Msg {
		return NavigateMsg{View: view}
	}
}

// ErrorMsg represents an error message
type ErrorMsg struct {
	Err error
}

// ShowError creates an error message
func ShowError(err error) tea.Cmd {
	return func() tea.Msg {
		return ErrorMsg{Err: err}
	}
}
