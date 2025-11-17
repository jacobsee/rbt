package app

import (
	"github.com/jacobsee/rbt/internal/config"
)

// App represents the application state
type App struct {
	Config     *config.Config
	GitService *GitService
}

// New creates a new application instance
func New(cfg *config.Config) *App {
	return &App{
		Config:     cfg,
		GitService: NewGitService("."),
	}
}

// Shutdown performs cleanup when the application exits
func (a *App) Shutdown() error {
	return nil
}
