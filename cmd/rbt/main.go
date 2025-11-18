package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jacobsee/rbt/internal/app"
	"github.com/jacobsee/rbt/internal/config"
	"github.com/jacobsee/rbt/internal/ui"
)

var (
	configPath = flag.String("config", "", "Path to configuration file (default: .rbt in current directory)")
	version    = flag.Bool("version", false, "Print version information")
)

func main() {
	flag.Parse()

	// Handle version flag
	if *version {
		fmt.Println("rbt version 0.1.0")
		os.Exit(0)
	}

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading configuration: %v\n", err)
		os.Exit(1)
	}

	// Create application instance
	application := app.New(cfg)
	defer func() {
		if err := application.Shutdown(); err != nil {
			fmt.Fprintf(os.Stderr, "Error during shutdown: %v\n", err)
		}
	}()

	// Create and run the TUI
	model := ui.New(application)
	p := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running application: %v\n", err)
		os.Exit(1)
	}
}
