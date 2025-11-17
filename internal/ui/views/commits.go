package views

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jacobsee/rbt/internal/app"
	"github.com/jacobsee/rbt/internal/ui/components"
	"github.com/jacobsee/rbt/internal/ui/models"
)

// CommitList is the main commit list view
type CommitList struct {
	app           *app.App
	commits       []*app.Commit
	currentBranch string
	cursor        int
	viewportStart int // First visible commit index
	loading       bool
	err           error
	width         int
	height        int
}

// CommitsLoadedMsg is sent when commits are loaded
type CommitsLoadedMsg struct {
	Commits       []*app.Commit
	CurrentBranch string
	Err           error
}

// NewCommitList creates a new commit list view
func NewCommitList(application *app.App) *CommitList {
	return &CommitList{
		app:     application,
		loading: true,
	}
}

// Init initializes the commit list view
func (c *CommitList) Init() tea.Cmd {
	return c.loadCommits()
}

// loadCommits loads commits in the background
func (c *CommitList) loadCommits() tea.Cmd {
	return func() tea.Msg {
		// Check if we're in a git repository
		if !c.app.GitService.IsGitRepository() {
			return CommitsLoadedMsg{
				Err: fmt.Errorf("not a git repository"),
			}
		}

		// Get current branch
		currentBranch, err := c.app.GitService.GetCurrentBranch()
		if err != nil {
			return CommitsLoadedMsg{
				Err: fmt.Errorf("failed to get current branch: %w", err),
			}
		}

		// Get merged commits from downstream and current branch with status
		commits, err := c.app.GitService.GetMergedCommits(
			c.app.Config.Git.UpstreamBranch,
			c.app.Config.Git.DownstreamBranch,
			currentBranch,
		)
		if err != nil {
			return CommitsLoadedMsg{
				Err: fmt.Errorf("failed to get commits: %w", err),
			}
		}

		return CommitsLoadedMsg{
			Commits:       commits,
			CurrentBranch: currentBranch,
		}
	}
}

// Update handles messages for the commit list view
func (c *CommitList) Update(msg tea.Msg) (models.View, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		c.width = msg.Width
		c.height = msg.Height

	case CommitsLoadedMsg:
		c.loading = false
		c.commits = msg.Commits
		c.currentBranch = msg.CurrentBranch
		c.err = msg.Err

	case tea.KeyMsg:
		switch msg.String() {
		case "q":
			return c, tea.Quit

		case "?", "h":
			return c, models.Navigate(models.ViewHelp)

		case "r":
			c.loading = true
			c.cursor = 0
			c.viewportStart = 0
			return c, c.loadCommits()

		case "up", "k":
			if c.cursor > 0 {
				c.cursor--
				// Scroll up if cursor moves above viewport
				if c.cursor < c.viewportStart {
					c.viewportStart = c.cursor
				}
			}

		case "down", "j":
			if c.cursor < len(c.commits)-1 {
				c.cursor++
				// Scroll down if cursor moves below viewport
				visibleRows := c.getVisibleRowCount()
				if c.cursor >= c.viewportStart+visibleRows {
					c.viewportStart = c.cursor - visibleRows + 1
				}
			}

		case "g":
			// Go to top
			c.cursor = 0
			c.viewportStart = 0

		case "G":
			// Go to bottom
			if len(c.commits) > 0 {
				c.cursor = len(c.commits) - 1
				visibleRows := c.getVisibleRowCount()
				c.viewportStart = max(0, len(c.commits)-visibleRows)
			}

		case "enter":
			// Open comparison view for PRESENT, NEW, and MISSING commits
			if len(c.commits) > 0 && c.cursor < len(c.commits) {
				selectedCommit := c.commits[c.cursor]
				// Allow comparison for all status types
				return c, c.openCompareView(selectedCommit)
			}

		case "u":
			// Open update rebase form
			return c, c.openRebaseForm()
		}
	}

	return c, nil
}

// openCompareView opens the comparison view for a commit
func (c *CommitList) openCompareView(commit *app.Commit) tea.Cmd {
	return func() tea.Msg {
		return OpenCompareMsg{
			Commit:           commit,
			UpstreamBranch:   c.app.Config.Git.UpstreamBranch,
			DownstreamBranch: c.app.Config.Git.DownstreamBranch,
			CurrentBranch:    c.currentBranch,
		}
	}
}

// openRebaseForm opens the rebase form
func (c *CommitList) openRebaseForm() tea.Cmd {
	return func() tea.Msg {
		return OpenRebaseFormMsg{
			UpstreamBranch:   c.app.Config.Git.UpstreamBranch,
			DownstreamBranch: c.app.Config.Git.DownstreamBranch,
			CurrentBranch:    c.currentBranch,
		}
	}
}

// OpenCompareMsg is sent when opening the comparison view
type OpenCompareMsg struct {
	Commit           *app.Commit
	UpstreamBranch   string
	DownstreamBranch string
	CurrentBranch    string
}

// OpenRebaseFormMsg is sent when opening the rebase form
type OpenRebaseFormMsg struct {
	UpstreamBranch   string
	DownstreamBranch string
	CurrentBranch    string
}

// View renders the commit list view
func (c *CommitList) View() string {
	if c.loading {
		return c.renderLoading()
	}

	if c.err != nil {
		return c.renderError()
	}

	if len(c.commits) == 0 {
		return c.renderEmpty()
	}

	return c.renderCommitList()
}

func (c *CommitList) renderLoading() string {
	var b strings.Builder
	b.WriteString(components.TitleStyle.Render("Rebase Toolkit"))
	b.WriteString("\n\n")
	b.WriteString("Loading commits...\n")
	return b.String()
}

func (c *CommitList) renderError() string {
	var b strings.Builder
	b.WriteString(components.TitleStyle.Render("Rebase Toolkit"))
	b.WriteString("\n\n")
	b.WriteString(components.ErrorStyle.Render(fmt.Sprintf("Error: %v", c.err)))
	b.WriteString("\n\n")
	b.WriteString(components.HelpStyle.Render("Press q to quit"))
	return b.String()
}

func (c *CommitList) renderEmpty() string {
	var b strings.Builder
	b.WriteString(components.TitleStyle.Render("Rebase Toolkit"))
	b.WriteString("\n\n")
	b.WriteString(components.TextStyle.Render("No UPSTREAM:* commits found."))
	b.WriteString("\n\n")
	b.WriteString(components.MutedStyle.Render("This means there are no downstream patches to track."))
	b.WriteString("\n")
	b.WriteString(components.MutedStyle.Render("Commits must have UPSTREAM: prefix to be tracked."))
	b.WriteString("\n\n")
	b.WriteString(components.HelpStyle.Render("Press r to refresh • Press q to quit"))
	return b.String()
}

func (c *CommitList) renderCommitList() string {
	var b strings.Builder

	// Header
	b.WriteString(components.TitleStyle.Render("Rebase Toolkit"))
	b.WriteString("\n")
	b.WriteString(components.MutedStyle.Render(fmt.Sprintf("Current branch: %s", c.currentBranch)))
	b.WriteString("\n")
	b.WriteString(components.MutedStyle.Render(fmt.Sprintf("Tracking: %s..%s",
		c.app.Config.Git.UpstreamBranch,
		c.app.Config.Git.DownstreamBranch)))
	b.WriteString("\n\n")

	// Column headers
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7D56F4"))
	commitHeader := headerStyle.Render("COMMIT")
	statusHeader := headerStyle.Render("STATUS")

	b.WriteString(fmt.Sprintf("%-80s  %s\n", commitHeader, statusHeader))
	b.WriteString(strings.Repeat("─", 100))
	b.WriteString("\n")

	// Calculate visible range
	visibleRows := c.getVisibleRowCount()
	viewportEnd := min(c.viewportStart+visibleRows, len(c.commits))

	// Commit list (only visible commits)
	for i := c.viewportStart; i < viewportEnd; i++ {
		commit := c.commits[i]
		c.renderCommitRow(&b, commit, i == c.cursor)
	}

	// Footer with scroll indicator
	b.WriteString("\n")
	scrollInfo := ""
	if len(c.commits) > visibleRows {
		scrollInfo = fmt.Sprintf(" • Showing %d-%d of %d",
			c.viewportStart+1, viewportEnd, len(c.commits))
	}
	b.WriteString(components.HelpStyle.Render("↑/↓ j/k: navigate • Enter: compare • u: update rebase • g/G: top/bottom • r: refresh • ?: help • q: quit" + scrollInfo))

	return b.String()
}

func (c *CommitList) renderCommitRow(b *strings.Builder, commit *app.Commit, selected bool) {
	// Style for the commit text
	commitStyle := lipgloss.NewStyle()
	statusStyle := lipgloss.NewStyle()

	if selected {
		commitStyle = commitStyle.Background(lipgloss.Color("#3a3a52")).Foreground(lipgloss.Color("#FFFFFF"))
		statusStyle = statusStyle.Background(lipgloss.Color("#3a3a52"))
	}

	// Format commit message (truncate if too long)
	displayText := commit.DisplaySubject()
	maxLen := 75
	if len(displayText) > maxLen {
		displayText = displayText[:maxLen-3] + "..."
	}

	// Status indicator
	var status string
	switch commit.Status {
	case app.StatusPresent:
		status = statusStyle.Foreground(lipgloss.Color("#04B575")).Render("✓ PRESENT")
	case app.StatusMissing:
		status = statusStyle.Foreground(lipgloss.Color("#FF9500")).Render("✗ MISSING")
	case app.StatusNew:
		status = statusStyle.Foreground(lipgloss.Color("#00BFFF")).Render("+ NEW")
	}

	// Render row
	commitText := commitStyle.Render(fmt.Sprintf("%-80s", displayText))
	b.WriteString(fmt.Sprintf("%s  %s\n", commitText, status))
}

// getVisibleRowCount returns how many commit rows can fit on screen
func (c *CommitList) getVisibleRowCount() int {
	// Header takes ~6 lines, footer takes ~2 lines, separator line, column headers
	// Reserve about 10 lines for UI chrome
	availableHeight := c.height - 10
	if availableHeight < 1 {
		availableHeight = 10 // Default minimum
	}
	return availableHeight
}

// Type returns the view type
func (c *CommitList) Type() models.ViewType {
	return models.ViewHome
}

// Helper functions
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
