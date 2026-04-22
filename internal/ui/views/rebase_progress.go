package views

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jacobsee/rbt/internal/app"
	"github.com/jacobsee/rbt/internal/ui/components"
	"github.com/jacobsee/rbt/internal/ui/models"
)

// RebaseProgressView shows the progress of an update rebase operation
type RebaseProgressView struct {
	app *app.App

	// Rebase parameters
	newBranchName    string
	upstreamTag      string
	rebaseOnto       string
	currentBranch    string
	upstreamBranch   string
	downstreamBranch string

	// Progress state
	phase            RebasePhase
	commits          []app.RebaseCommit
	currentCommitIdx int
	logs             []string
	error            error
	paused           bool // Paused due to merge conflict
	retryCount       int

	width  int
	height int
}

// RebasePhase represents the current phase of the rebase
type RebasePhase int

const (
	PhaseCollectingCommits RebasePhase = iota
	PhaseSwitchingBranch
	PhaseCreatingBranch
	PhaseMerging
	PhaseCherryPicking
	PhaseComplete
	PhaseFailed
)

// NewRebaseProgressView creates a new rebase progress view
func NewRebaseProgressView(application *app.App, msg StartRebaseMsg) *RebaseProgressView {
	return &RebaseProgressView{
		app:              application,
		newBranchName:    msg.NewBranchName,
		upstreamTag:      msg.UpstreamTag,
		rebaseOnto:       msg.RebaseOnto,
		currentBranch:    msg.CurrentBranch,
		upstreamBranch:   msg.UpstreamBranch,
		downstreamBranch: msg.DownstreamBranch,
		phase:            PhaseCollectingCommits,
		logs:             []string{},
	}
}

// Init initializes the rebase progress view
func (r *RebaseProgressView) Init() tea.Cmd {
	return r.nextStep()
}

// Update handles messages for the rebase progress view
func (r *RebaseProgressView) Update(msg tea.Msg) (models.View, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		r.width = msg.Width
		r.height = msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if r.phase == PhaseComplete || r.phase == PhaseFailed {
				return r, models.Navigate(models.ViewHome)
			}
			// During rebase, don't allow quitting (could leave repo in bad state)

		case "enter":
			// If paused due to conflict, check if resolved and continue
			if r.paused {
				return r, r.checkConflictsAndContinue()
			}
		}

	case RebaseStepCompleteMsg:
		r.addLog(msg.Message)
		return r, r.nextStep()

	case RebaseErrorMsg:
		r.phase = PhaseFailed
		r.error = msg.Error
		r.addLog(fmt.Sprintf("ERROR: %v", msg.Error))
		return r, nil

	case RebasePausedMsg:
		r.paused = true
		r.addLog(msg.Message)
		return r, nil

	case RebaseResumeMsg:
		r.paused = false
		r.retryCount = 0
		return r, r.nextStep()
	}

	return r, nil
}

// nextStep executes the next step in the rebase process
func (r *RebaseProgressView) nextStep() tea.Cmd {
	return func() tea.Msg {
		switch r.phase {
		case PhaseCollectingCommits:
			return r.collectCommits()

		case PhaseSwitchingBranch:
			return r.switchToUpstreamTag()

		case PhaseCreatingBranch:
			return r.createNewBranch()

		case PhaseMerging:
			return r.mergeDownstream()

		case PhaseCherryPicking:
			return r.cherryPickNext()

		default:
			return nil
		}
	}
}

// collectCommits collects all UPSTREAM commits from current branch since merge base
func (r *RebaseProgressView) collectCommits() tea.Msg {
	// Get merge base
	mergeBase, err := r.app.GitService.GetMergeBase(r.upstreamBranch, r.downstreamBranch)
	if err != nil {
		return RebaseErrorMsg{Error: fmt.Errorf("failed to get merge base: %w", err)}
	}

	// Check for most recent merge commit
	checkBase := mergeBase
	recentMerge, err := r.app.GitService.GetMostRecentMergeCommit(r.downstreamBranch)
	if err == nil && recentMerge != "" {
		checkBase = recentMerge
	}

	// Get commits between merge base and current branch
	commitRange := fmt.Sprintf("%s..%s", checkBase, r.currentBranch)
	commits, err := r.app.GitService.GetCommitsBetween(checkBase, r.currentBranch)
	if err != nil {
		return RebaseErrorMsg{Error: fmt.Errorf("failed to get commits: %w", err)}
	}

	// Filter to only UPSTREAM commits and convert to RebaseCommit
	var upstreamCommits []app.RebaseCommit
	for _, commit := range commits {
		if app.IsUpstreamCommit(commit.Subject) {
			upstreamCommits = append(upstreamCommits, app.RebaseCommit{
				Hash:             commit.Hash,
				Subject:          commit.Subject,
				CherryPicked:     false,
				ConflictResolved: false,
			})
		}
	}

	r.commits = upstreamCommits

	// Write initial state file
	err = r.app.GitService.WriteRebaseState(r.newBranchName, upstreamCommits)
	if err != nil {
		return RebaseErrorMsg{Error: fmt.Errorf("failed to write rebase state: %w", err)}
	}

	r.phase = PhaseSwitchingBranch
	return RebaseStepCompleteMsg{
		Message: fmt.Sprintf("Collected %d UPSTREAM commits from %s", len(upstreamCommits), commitRange),
	}
}

// switchToUpstreamTag switches to the upstream tag
func (r *RebaseProgressView) switchToUpstreamTag() tea.Msg {
	err := r.app.GitService.CheckoutRef(r.upstreamTag)
	if err != nil {
		return RebaseErrorMsg{Error: fmt.Errorf("failed to checkout %s: %w", r.upstreamTag, err)}
	}

	r.phase = PhaseCreatingBranch
	return RebaseStepCompleteMsg{
		Message: fmt.Sprintf("Switched to upstream tag: %s", r.upstreamTag),
	}
}

// createNewBranch creates the new branch
func (r *RebaseProgressView) createNewBranch() tea.Msg {
	err := r.app.GitService.CreateBranch(r.newBranchName)
	if err != nil {
		return RebaseErrorMsg{Error: fmt.Errorf("failed to create branch %s: %w", r.newBranchName, err)}
	}

	r.phase = PhaseMerging
	return RebaseStepCompleteMsg{
		Message: fmt.Sprintf("Created new branch: %s", r.newBranchName),
	}
}

// mergeDownstream merges the downstream branch using -s ours strategy
func (r *RebaseProgressView) mergeDownstream() tea.Msg {
	err := r.app.GitService.MergeOurs(r.rebaseOnto)
	if err != nil {
		return RebaseErrorMsg{Error: fmt.Errorf("failed to merge %s: %w", r.rebaseOnto, err)}
	}

	r.phase = PhaseCherryPicking
	r.currentCommitIdx = 0
	return RebaseStepCompleteMsg{
		Message: fmt.Sprintf("Merged %s using -s ours strategy", r.rebaseOnto),
	}
}

// cherryPickNext cherry-picks the next commit
func (r *RebaseProgressView) cherryPickNext() tea.Msg {
	if r.currentCommitIdx >= len(r.commits) {
		// All commits cherry-picked!
		r.phase = PhaseComplete
		return RebaseStepCompleteMsg{
			Message: fmt.Sprintf("Successfully cherry-picked all %d commits!", len(r.commits)),
		}
	}

	commit := r.commits[r.currentCommitIdx]

	// Try to cherry-pick
	err := r.app.GitService.CherryPick(commit.Hash)
	if err != nil {
		// Check if it's a lock error
		if r.app.GitService.IsGitLockError(err) {
			if r.retryCount < 3 {
				r.retryCount++
				// Wait and retry
				time.Sleep(2 * time.Second)
				return RebaseStepCompleteMsg{
					Message: fmt.Sprintf("Git locked, retrying (%d/3): %s", r.retryCount, commit.Subject),
				}
			}
			return RebaseErrorMsg{Error: fmt.Errorf("git still locked after 3 retries")}
		}

		// Check if it's a merge conflict
		if r.app.GitService.HasMergeConflicts() {
			return RebasePausedMsg{
				Message: fmt.Sprintf("CONFLICT in %s - Please resolve conflicts and press Enter to continue", commit.Subject),
			}
		}

		return RebaseErrorMsg{Error: fmt.Errorf("failed to cherry-pick %s: %w", commit.Hash, err)}
	}

	// Success! Mark as cherry-picked
	r.commits[r.currentCommitIdx].CherryPicked = true
	r.app.GitService.UpdateRebaseState(r.newBranchName, r.commits)

	r.currentCommitIdx++
	r.retryCount = 0

	return RebaseStepCompleteMsg{
		Message: fmt.Sprintf("[%d/%d] Cherry-picked: %s", r.currentCommitIdx, len(r.commits), commit.Subject),
	}
}

// checkConflictsAndContinue finalizes the cherry-pick after the user resolves and stages conflicts
func (r *RebaseProgressView) checkConflictsAndContinue() tea.Cmd {
	return func() tea.Msg {
		if r.app.GitService.HasMergeConflicts() {
			return RebasePausedMsg{
				Message: "Conflicts still exist - resolve conflicts and stage with git add, then press Enter",
			}
		}

		if err := r.app.GitService.CherryPickContinue(); err != nil {
			return RebaseErrorMsg{Error: fmt.Errorf("failed to continue cherry-pick: %w", err)}
		}

		r.commits[r.currentCommitIdx].CherryPicked = true
		r.commits[r.currentCommitIdx].ConflictResolved = true
		r.app.GitService.UpdateRebaseState(r.newBranchName, r.commits)

		r.currentCommitIdx++

		return RebaseResumeMsg{}
	}
}

// addLog adds a log message
func (r *RebaseProgressView) addLog(message string) {
	timestamp := time.Now().Format("15:04:05")
	r.logs = append(r.logs, fmt.Sprintf("[%s] %s", timestamp, message))

	// Keep only last 50 logs
	if len(r.logs) > 50 {
		r.logs = r.logs[len(r.logs)-50:]
	}
}

// View renders the rebase progress view
func (r *RebaseProgressView) View() string {
	var b strings.Builder

	// Title
	b.WriteString(components.TitleStyle.Render("Update Rebase Progress"))
	b.WriteString("\n\n")

	// Status
	statusStyle := lipgloss.NewStyle().Bold(true)
	switch r.phase {
	case PhaseCollectingCommits:
		b.WriteString(statusStyle.Foreground(lipgloss.Color("#00BFFF")).Render("◌ Collecting commits..."))
	case PhaseSwitchingBranch:
		b.WriteString(statusStyle.Foreground(lipgloss.Color("#00BFFF")).Render("◌ Switching to upstream tag..."))
	case PhaseCreatingBranch:
		b.WriteString(statusStyle.Foreground(lipgloss.Color("#00BFFF")).Render("◌ Creating new branch..."))
	case PhaseMerging:
		b.WriteString(statusStyle.Foreground(lipgloss.Color("#00BFFF")).Render("◌ Merging downstream..."))
	case PhaseCherryPicking:
		if r.paused {
			b.WriteString(statusStyle.Foreground(lipgloss.Color("#FF9500")).Render("⚠ PAUSED - Merge conflict"))
		} else {
			b.WriteString(statusStyle.Foreground(lipgloss.Color("#00BFFF")).Render("◌ Cherry-picking commits..."))
		}
	case PhaseComplete:
		b.WriteString(statusStyle.Foreground(lipgloss.Color("#04B575")).Render("✓ Rebase complete!"))
	case PhaseFailed:
		b.WriteString(statusStyle.Foreground(lipgloss.Color("#FF3B30")).Render("✗ Rebase failed"))
	}
	b.WriteString("\n\n")

	// Progress bar for cherry-picking
	if r.phase == PhaseCherryPicking || r.phase == PhaseComplete {
		total := len(r.commits)
		completed := r.currentCommitIdx

		progressBarWidth := 50
		filledWidth := 0
		if total > 0 {
			filledWidth = (completed * progressBarWidth) / total
		}

		progressBar := strings.Repeat("█", filledWidth) + strings.Repeat("░", progressBarWidth-filledWidth)
		b.WriteString(fmt.Sprintf("Progress: [%s] %d/%d commits\n\n", progressBar, completed, total))
	}

	// Log messages (last 10)
	b.WriteString(components.TextStyle.Render("Recent activity:"))
	b.WriteString("\n")

	logStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#666666")).
		Padding(1, 2).
		Width(min(r.width-4, 100))

	logLines := r.logs
	if len(logLines) > 10 {
		logLines = logLines[len(logLines)-10:]
	}

	logContent := strings.Join(logLines, "\n")
	if logContent == "" {
		logContent = components.MutedStyle.Render("No activity yet...")
	}

	b.WriteString(logStyle.Render(logContent))
	b.WriteString("\n\n")

	// Help/status text
	if r.paused {
		b.WriteString(components.ErrorStyle.Render("⚠ Merge conflicts detected!"))
		b.WriteString("\n")
		b.WriteString(components.HelpStyle.Render("Resolve conflicts in your editor and stage with git add, then press Enter to commit and continue"))
	} else if r.phase == PhaseComplete {
		b.WriteString(components.HelpStyle.Render("Press q to return to commit list"))
	} else if r.phase == PhaseFailed {
		b.WriteString(components.ErrorStyle.Render(fmt.Sprintf("Error: %v", r.error)))
		b.WriteString("\n")
		b.WriteString(components.HelpStyle.Render("Press q to return to commit list"))
	} else {
		b.WriteString(components.HelpStyle.Render("Rebase in progress... Please wait"))
	}

	return b.String()
}

// Type returns the view type
func (r *RebaseProgressView) Type() models.ViewType {
	return models.ViewRebaseProgress
}

// RebaseStepCompleteMsg is sent when a rebase step completes
type RebaseStepCompleteMsg struct {
	Message string
}

// RebaseErrorMsg is sent when a rebase error occurs
type RebaseErrorMsg struct {
	Error error
}

// RebasePausedMsg is sent when rebase is paused (e.g., for conflicts)
type RebasePausedMsg struct {
	Message string
}

// RebaseResumeMsg is sent when rebase should resume after being paused
type RebaseResumeMsg struct{}
