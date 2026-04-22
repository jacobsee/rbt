package app

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// GitService handles git operations
type GitService struct {
	repoPath string
}

// NewGitService creates a new git service
func NewGitService(repoPath string) *GitService {
	if repoPath == "" {
		repoPath = "."
	}
	return &GitService{
		repoPath: repoPath,
	}
}

// GetCurrentBranch returns the name of the current branch
func (g *GitService) GetCurrentBranch() (string, error) {
	cmd := exec.Command("git", "-C", g.repoPath, "rev-parse", "--abbrev-ref", "HEAD")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// GetMergeBase returns the merge base between two branches
func (g *GitService) GetMergeBase(branch1, branch2 string) (string, error) {
	cmd := exec.Command("git", "-C", g.repoPath, "merge-base", branch1, branch2)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get merge base: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// GetCommitsBetween returns commits between two refs with ancestry path.
// Uses format baseRef..headRef for the range.
func (g *GitService) GetCommitsBetween(baseRef, headRef string) ([]*Commit, error) {
	format := "%H%x00%s"
	commitRange := fmt.Sprintf("%s..%s", baseRef, headRef)

	cmd := exec.Command("git", "-C", g.repoPath, "log",
		"--format="+format,
		"--ancestry-path",
		"--reverse",
		"--no-merges",
		commitRange)
	output, err := cmd.Output()
	if err != nil {
		// If there are no commits, git log returns exit code 0 with empty output
		// But if there's an error, return it
		if len(output) == 0 {
			return []*Commit{}, nil
		}
		return nil, fmt.Errorf("failed to get commits: %w", err)
	}

	var commits []*Commit
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")

	for _, line := range lines {
		if line == "" {
			continue
		}

		parts := strings.Split(line, "\x00")
		if len(parts) != 2 {
			continue
		}

		hash := parts[0]
		subject := parts[1]

		commit := ParseCommit(hash, subject)
		commits = append(commits, commit)
	}

	return commits, nil
}

// GetMostRecentMergeCommit finds the most recent merge commit on HEAD that's not in downstreamBranch.
// This is used as the base for presence checking to ensure commits are only marked PRESENT
// if they exist after the most recent rebase/merge, not just anywhere in history.
func (g *GitService) GetMostRecentMergeCommit(downstreamBranch string) (string, error) {
	cmd := exec.Command("git", "-C", g.repoPath, "log", "HEAD", "^"+downstreamBranch, "--merges", "--oneline", "-1", "--format=%H")
	output, err := cmd.Output()
	if err != nil || len(output) == 0 {
		return "", nil
	}
	return strings.TrimSpace(string(output)), nil
}

// GetMergedCommits returns all UPSTREAM commits from both downstream and current branch
// with their status (PRESENT, MISSING, or NEW). Automatically detects the most recent
// merge commit to use as the base for presence checking.
func (g *GitService) GetMergedCommits(upstreamBranch, downstreamBranch, currentBranch string) ([]*Commit, error) {
	// Get merge base
	mergeBase, err := g.GetMergeBase(upstreamBranch, downstreamBranch)
	if err != nil {
		return nil, fmt.Errorf("failed to get merge base: %w", err)
	}

	// Get UPSTREAM commits from downstream branch
	downstreamCommits, err := g.GetCommitsBetween(mergeBase, downstreamBranch)
	if err != nil {
		return nil, fmt.Errorf("failed to get downstream commits: %w", err)
	}

	var downstreamUpstream []*Commit
	for _, commit := range downstreamCommits {
		if IsUpstreamCommit(commit.Subject) {
			downstreamUpstream = append(downstreamUpstream, commit)
		}
	}

	checkBase := mergeBase
	recentMerge, err := g.GetMostRecentMergeCommit(downstreamBranch)
	if err == nil && recentMerge != "" {
		checkBase = recentMerge
	}

	currentCommits, err := g.GetCommitsBetween(checkBase, currentBranch)
	if err != nil {
		return nil, fmt.Errorf("failed to get current branch commits: %w", err)
	}

	var currentUpstream []*Commit
	for _, commit := range currentCommits {
		if IsUpstreamCommit(commit.Subject) {
			currentUpstream = append(currentUpstream, commit)
		}
	}

	downstreamSubjects := make(map[string]*Commit)
	for _, commit := range downstreamUpstream {
		downstreamSubjects[strings.TrimSpace(commit.Subject)] = commit
	}

	currentSubjects := make(map[string]*Commit)
	for _, commit := range currentUpstream {
		currentSubjects[strings.TrimSpace(commit.Subject)] = commit
	}

	mergedMap := make(map[string]*Commit)

	for subject, commit := range downstreamSubjects {
		if _, existsInCurrent := currentSubjects[subject]; existsInCurrent {
			commit.Status = StatusPresent
		} else {
			commit.Status = StatusMissing
		}
		mergedMap[subject] = commit
	}

	for subject, commit := range currentSubjects {
		if _, existsInDownstream := downstreamSubjects[subject]; !existsInDownstream {
			commit.Status = StatusNew
			mergedMap[subject] = commit
		}
	}

	var result []*Commit
	for _, commit := range downstreamUpstream {
		result = append(result, mergedMap[strings.TrimSpace(commit.Subject)])
	}

	for _, commit := range currentUpstream {
		if commit.Status == StatusNew {
			result = append(result, commit)
		}
	}

	return result, nil
}

// GetCommitHashBySubject finds the most recent commit hash matching a subject line on a branch
func (g *GitService) GetCommitHashBySubject(branch, subject string) (string, error) {
	// Get all commits on the branch with hash and subject
	cmd := exec.Command("git", "-C", g.repoPath, "log", branch, "--format=%H%x00%s")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get commits: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	targetSubject := strings.TrimSpace(subject)

	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\x00")
		if len(parts) != 2 {
			continue
		}
		hash := parts[0]
		commitSubject := strings.TrimSpace(parts[1])

		if commitSubject == targetSubject {
			return hash, nil
		}
	}

	return "", fmt.Errorf("commit with subject %q not found on %s", subject, branch)
}

// GetCommitHashBySubjectInRange finds a commit hash matching a subject line within a range.
// Range format: baseRef..headRef (e.g., "merge-base..current-branch").
func (g *GitService) GetCommitHashBySubjectInRange(commitRange, subject string) (string, error) {
	cmd := exec.Command("git", "-C", g.repoPath, "log", commitRange, "--format=%H%x00%s")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get commits in range %s: %w", commitRange, err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	targetSubject := strings.TrimSpace(subject)

	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\x00")
		if len(parts) != 2 {
			continue
		}
		hash := parts[0]
		commitSubject := strings.TrimSpace(parts[1])

		if commitSubject == targetSubject {
			return hash, nil
		}
	}

	return "", fmt.Errorf("commit with subject %q not found in range %s", subject, commitRange)
}

// GetCommitShow returns the output of git show for a commit hash
func (g *GitService) GetCommitShow(commitHash string) (string, error) {
	cmd := exec.Command("git", "-C", g.repoPath, "show", commitHash)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to show commit %s: %w", commitHash, err)
	}
	return string(output), nil
}

// IsGitRepository checks if the current directory is a git repository
func (g *GitService) IsGitRepository() bool {
	cmd := exec.Command("git", "-C", g.repoPath, "rev-parse", "--git-dir")
	err := cmd.Run()
	return err == nil
}

// CheckoutRef checks out a git ref (branch, tag, commit)
func (g *GitService) CheckoutRef(ref string) error {
	cmd := exec.Command("git", "-C", g.repoPath, "checkout", ref)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to checkout %s: %w\nOutput: %s", ref, err, string(output))
	}
	return nil
}

// CreateBranch creates a new branch from the current HEAD
func (g *GitService) CreateBranch(branchName string) error {
	cmd := exec.Command("git", "-C", g.repoPath, "checkout", "-b", branchName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to create branch %s: %w\nOutput: %s", branchName, err, string(output))
	}
	return nil
}

// MergeOurs merges a branch using the "ours" strategy
func (g *GitService) MergeOurs(branch string) error {
	cmd := exec.Command("git", "-C", g.repoPath, "merge", "-s", "ours", branch, "-m", fmt.Sprintf("Merge %s using ours strategy", branch))
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to merge %s: %w\nOutput: %s", branch, err, string(output))
	}
	return nil
}

// CherryPick cherry-picks a commit
func (g *GitService) CherryPick(commitHash string) error {
	cmd := exec.Command("git", "-C", g.repoPath, "cherry-pick", commitHash)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("cherry-pick failed: %w\nOutput: %s", err, string(output))
	}
	return nil
}

// CherryPickContinue continues a cherry-pick after conflict resolution
func (g *GitService) CherryPickContinue() error {
	cmd := exec.Command("git", "-C", g.repoPath, "cherry-pick", "--continue")
	cmd.Env = append(os.Environ(), "GIT_EDITOR=true")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("cherry-pick --continue failed: %w\nOutput: %s", err, string(output))
	}
	return nil
}

// IsGitLockError checks if an error is due to git being locked
func (g *GitService) IsGitLockError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return strings.Contains(errStr, "index.lock") ||
		strings.Contains(errStr, "Unable to create") ||
		strings.Contains(errStr, "File exists")
}

// HasMergeConflicts checks if there are merge conflicts
func (g *GitService) HasMergeConflicts() bool {
	// Check git status for conflicts
	cmd := exec.Command("git", "-C", g.repoPath, "status", "--porcelain")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	// Look for conflict markers (UU, AA, DD, etc.)
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if len(line) >= 2 {
			status := line[:2]
			if status == "UU" || status == "AA" || status == "DD" ||
				status == "AU" || status == "UA" || status == "DU" || status == "UD" {
				return true
			}
		}
	}
	return false
}

// WriteRebaseState writes the rebase state to a file
func (g *GitService) WriteRebaseState(branchName string, commits []RebaseCommit) error {
	stateFile := fmt.Sprintf(".rbt-rebase-%s.json", branchName)
	data, err := json.Marshal(commits)
	if err != nil {
		return fmt.Errorf("failed to marshal rebase state: %w", err)
	}

	err = os.WriteFile(filepath.Join(g.repoPath, stateFile), data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write rebase state file: %w", err)
	}
	return nil
}

// UpdateRebaseState updates the rebase state file
func (g *GitService) UpdateRebaseState(branchName string, commits []RebaseCommit) error {
	return g.WriteRebaseState(branchName, commits)
}
