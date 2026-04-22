package views

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jacobsee/rbt/internal/ai"
	"github.com/jacobsee/rbt/internal/app"
	"github.com/jacobsee/rbt/internal/ui/components"
	"github.com/jacobsee/rbt/internal/ui/models"
	"github.com/mattn/go-runewidth"
	"github.com/sergi/go-diff/diffmatchpatch"
)

// CompareView shows side-by-side comparison of a commit on downstream vs current branch
type CompareView struct {
	app              *app.App
	commit           *app.Commit
	upstreamBranch   string
	downstreamBranch string
	currentBranch    string
	leftPatch        *ParsedPatch  // Parsed patch from downstream commit
	rightPatch       *ParsedPatch  // Parsed patch from current commit
	leftWrapped      []wrappedLine // Wrapped lines for display
	rightWrapped     []wrappedLine // Wrapped lines for display
	scrollOffset     int           // Current scroll position
	loading          bool
	err              error
	width            int
	height           int
	leftRaw          string             // Raw patch content for AI analysis
	rightRaw         string             // Raw patch content for AI analysis
	analyzing        bool               // AI analysis in progress
	analysisResult   *ai.AnalysisResult // Result of AI analysis
	analysisErr      error              // Error from AI analysis
	showAnalysis     bool               // Whether to show full analysis panel
}

// wrappedLine represents a wrapped line with metadata
type wrappedLine struct {
	content       string
	originalIdx   int      // Index of original line this wrapped came from
	isDifferent   bool     // Whether this line differs from the corresponding line on the other side
	isAddition    bool     // Line exists only on this side (unused in diff-of-diffs)
	isDeletion    bool     // Line exists only on other side (unused in diff-of-diffs)
	isFileHeader  bool     // Structural element (headers, borders, separators)
	patchLineType LineType // Type of line in the original patch (for text coloring)
}

// CompareLoadedMsg is sent when commit comparison data is loaded
type CompareLoadedMsg struct {
	LeftContent  string
	RightContent string
	Err          error
}

// AnalysisCompleteMsg is sent when AI analysis finishes
type AnalysisCompleteMsg struct {
	Result *ai.AnalysisResult
	Err    error
}

// NewCompareView creates a new commit comparison view
func NewCompareView(application *app.App, commit *app.Commit, upstreamBranch, downstreamBranch, currentBranch string) *CompareView {
	return &CompareView{
		app:              application,
		commit:           commit,
		upstreamBranch:   upstreamBranch,
		downstreamBranch: downstreamBranch,
		currentBranch:    currentBranch,
		loading:          true,
	}
}

// Init initializes the compare view
func (c *CompareView) Init() tea.Cmd {
	return c.loadCommitComparison()
}

// loadCommitComparison loads the commit details for both sides
func (c *CompareView) loadCommitComparison() tea.Cmd {
	return func() tea.Msg {
		var leftContent, rightContent string

		// Get commit hash on downstream branch (may not exist if NEW)
		downstreamHash, err := c.app.GitService.GetCommitHashBySubject(c.downstreamBranch, c.commit.Subject)
		if err != nil {
			// If commit doesn't exist on downstream (NEW commit), left side is blank
			leftContent = ""
		} else {
			// Get git show output for downstream commit
			leftContent, err = c.app.GitService.GetCommitShow(downstreamHash)
			if err != nil {
				return CompareLoadedMsg{
					Err: fmt.Errorf("failed to get downstream commit: %w", err),
				}
			}
		}

		// For current branch, only search commits past the merge base
		// First, find the merge base (or most recent merge commit)
		mergeBase, err := c.app.GitService.GetMergeBase(c.upstreamBranch, c.downstreamBranch)
		if err != nil {
			return CompareLoadedMsg{
				Err: fmt.Errorf("failed to get merge base: %w", err),
			}
		}

		// Check for most recent merge commit to use as base
		checkBase := mergeBase
		recentMerge, err := c.app.GitService.GetMostRecentMergeCommit(c.downstreamBranch)
		if err == nil && recentMerge != "" {
			checkBase = recentMerge
		}

		// Search for commit on current branch, only past the merge base
		commitRange := fmt.Sprintf("%s..%s", checkBase, c.currentBranch)
		currentHash, err := c.app.GitService.GetCommitHashBySubjectInRange(commitRange, c.commit.Subject)
		if err != nil {
			// If commit doesn't exist on current (MISSING commit), right side is blank
			rightContent = ""
		} else {
			// Get git show output for current commit
			rightContent, err = c.app.GitService.GetCommitShow(currentHash)
			if err != nil {
				return CompareLoadedMsg{
					Err: fmt.Errorf("failed to get current commit: %w", err),
				}
			}
		}

		return CompareLoadedMsg{
			LeftContent:  leftContent,
			RightContent: rightContent,
		}
	}
}

// Update handles messages for the compare view
func (c *CompareView) Update(msg tea.Msg) (models.View, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		c.width = msg.Width
		c.height = msg.Height
		// Rewrap content if we already have it
		if c.leftPatch != nil || c.rightPatch != nil {
			c.prepareWrappedContent()
		}

	case CompareLoadedMsg:
		c.loading = false
		c.err = msg.Err
		if msg.Err == nil {
			c.leftRaw = msg.LeftContent
			c.rightRaw = msg.RightContent
			c.leftPatch = parsePatch(msg.LeftContent)
			c.rightPatch = parsePatch(msg.RightContent)
			c.prepareWrappedContent()
		}

	case AnalysisCompleteMsg:
		c.analyzing = false
		c.analysisErr = msg.Err
		c.analysisResult = msg.Result
		if msg.Err == nil {
			c.showAnalysis = true
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "q":
			// Go back to commit list
			return c, models.Navigate(models.ViewHome)

		case "up", "k":
			if c.scrollOffset > 0 {
				c.scrollOffset--
			}

		case "down", "j":
			maxScroll := max(len(c.leftWrapped), len(c.rightWrapped)) - c.getVisibleRows()
			if c.scrollOffset < maxScroll {
				c.scrollOffset++
			}

		case "g":
			// Go to top
			c.scrollOffset = 0

		case "G":
			// Go to bottom
			maxScroll := max(len(c.leftWrapped), len(c.rightWrapped)) - c.getVisibleRows()
			if maxScroll > 0 {
				c.scrollOffset = maxScroll
			}

		case "pgup":
			c.scrollOffset -= c.getVisibleRows()
			if c.scrollOffset < 0 {
				c.scrollOffset = 0
			}

		case "pgdown":
			maxScroll := max(len(c.leftWrapped), len(c.rightWrapped)) - c.getVisibleRows()
			c.scrollOffset += c.getVisibleRows()
			if c.scrollOffset > maxScroll {
				c.scrollOffset = maxScroll
			}

		case "a":
			if c.loading || c.analyzing {
				break
			}
			if c.analysisResult != nil || c.analysisErr != nil {
				c.showAnalysis = !c.showAnalysis
				break
			}
			c.analyzing = true
			return c, c.runAnalysis()
		}
	}

	return c, nil
}

// View renders the compare view
func (c *CompareView) View() string {
	if c.loading {
		return c.renderLoading()
	}

	if c.err != nil {
		return c.renderError()
	}

	return c.renderComparison()
}

func (c *CompareView) renderLoading() string {
	var b strings.Builder
	b.WriteString(components.TitleStyle.Render("Commit Comparison"))
	b.WriteString("\n\n")
	b.WriteString("Loading commit details...\n")
	return b.String()
}

func (c *CompareView) renderError() string {
	var b strings.Builder
	b.WriteString(components.TitleStyle.Render("Commit Comparison"))
	b.WriteString("\n\n")
	b.WriteString(components.ErrorStyle.Render(fmt.Sprintf("Error: %v", c.err)))
	b.WriteString("\n\n")
	b.WriteString(components.HelpStyle.Render("Press esc to go back"))
	return b.String()
}

func (c *CompareView) renderComparison() string {
	var b strings.Builder

	// Title
	b.WriteString(components.TitleStyle.Render("Commit Comparison"))
	b.WriteString("\n")
	b.WriteString(components.MutedStyle.Render(c.commit.Subject))
	b.WriteString("\n\n")

	// Column headers
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7D56F4"))

	// Calculate column width with safety check
	width := c.width
	if width < 80 {
		width = 120
	}
	columnWidth := (width - 3) / 2
	if columnWidth < 40 {
		columnWidth = 40
	}

	leftHash := ""
	rightHash := ""
	if c.leftPatch != nil {
		leftHash = c.leftPatch.CommitInfo.Hash
	}
	if c.rightPatch != nil {
		rightHash = c.rightPatch.CommitInfo.Hash
	}

	leftHeaderText := fmt.Sprintf("PREVIOUS: %s on %s", leftHash, c.downstreamBranch)
	rightHeaderText := fmt.Sprintf("CURRENT: %s on %s", rightHash, c.currentBranch)

	leftHeaderPadded := padToWidth(leftHeaderText, columnWidth)

	leftHeader := headerStyle.Render(leftHeaderPadded)
	rightHeader := headerStyle.Render(rightHeaderText)

	b.WriteString(leftHeader)
	b.WriteString(" │ ")
	b.WriteString(rightHeader)
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", columnWidth))
	b.WriteString("─┼─")
	b.WriteString(strings.Repeat("─", columnWidth))
	b.WriteString("\n")

	// Render visible rows
	visibleRows := c.getVisibleRows()
	maxLines := max(len(c.leftWrapped), len(c.rightWrapped))

	// Styles for diff highlighting
	normalStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#666666"))        // Muted for unchanged
	normalAddedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#4a9d4a"))   // Green text for additions
	normalRemovedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#c75050")) // Red text for removals
	fileHeaderStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#00BFFF"))
	diffStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#3a3a1a")).
		Foreground(lipgloss.Color("#FFFFFF")) // Highlight for lines that differ between patches
	diffAddedStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#3a3a1a")).
		Foreground(lipgloss.Color("#7FFF7F")) // Green text on highlight for additions
	diffRemovedStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#3a3a1a")).
		Foreground(lipgloss.Color("#FF7F7F")) // Red text on highlight for removals

	for i := 0; i < visibleRows && (c.scrollOffset+i) < maxLines; i++ {
		lineIdx := c.scrollOffset + i

		// Get left side content
		leftLine := ""
		leftStyle := normalStyle
		if lineIdx < len(c.leftWrapped) {
			wrapped := c.leftWrapped[lineIdx]
			leftLine = wrapped.content

			if wrapped.isFileHeader {
				// Structural element (file header, separator, border)
				leftStyle = fileHeaderStyle
			} else if wrapped.isDifferent {
				// This line is different between the two patches - use highlighted background
				// But still color text based on patch line type
				switch wrapped.patchLineType {
				case LineAdded:
					leftStyle = diffAddedStyle
				case LineRemoved:
					leftStyle = diffRemovedStyle
				default:
					leftStyle = diffStyle
				}
			} else {
				// Normal line - color text based on patch line type
				switch wrapped.patchLineType {
				case LineAdded:
					leftStyle = normalAddedStyle
				case LineRemoved:
					leftStyle = normalRemovedStyle
				default:
					leftStyle = normalStyle
				}
			}
		}

		// Get right side content
		rightLine := ""
		rightStyle := normalStyle
		if lineIdx < len(c.rightWrapped) {
			wrapped := c.rightWrapped[lineIdx]
			rightLine = wrapped.content

			if wrapped.isFileHeader {
				// Structural element (file header, separator, border)
				rightStyle = fileHeaderStyle
			} else if wrapped.isDifferent {
				// This line is different between the two patches - use highlighted background
				// But still color text based on patch line type
				switch wrapped.patchLineType {
				case LineAdded:
					rightStyle = diffAddedStyle
				case LineRemoved:
					rightStyle = diffRemovedStyle
				default:
					rightStyle = diffStyle
				}
			} else {
				// Normal line - color text based on patch line type
				switch wrapped.patchLineType {
				case LineAdded:
					rightStyle = normalAddedStyle
				case LineRemoved:
					rightStyle = normalRemovedStyle
				default:
					rightStyle = normalStyle
				}
			}
		}

		// CRITICAL: Pad left to exact column width BEFORE styling
		// This ensures uniform columns regardless of content
		leftPadded := padToWidth(leftLine, columnWidth)

		// Apply styling after padding
		leftRendered := leftStyle.Render(leftPadded)
		rightRendered := rightStyle.Render(rightLine)

		b.WriteString(leftRendered)
		b.WriteString(" │ ")
		b.WriteString(rightRendered)
		b.WriteString("\n")
	}

	// Analysis panel
	if c.analyzing || c.showAnalysis {
		b.WriteString("\n")
		b.WriteString(c.renderAnalysisPanel())
	}

	// Footer
	b.WriteString("\n")
	scrollInfo := fmt.Sprintf("Lines %d-%d of %d",
		c.scrollOffset+1,
		min(c.scrollOffset+visibleRows, maxLines),
		maxLines)

	aiHelp := "a: AI analyze"
	if c.analyzing {
		aiHelp = "a: analyzing..."
	} else if c.showAnalysis {
		aiHelp = "a: hide analysis"
	} else if c.analysisResult != nil || c.analysisErr != nil {
		aiHelp = "a: show analysis"
	}

	b.WriteString(components.HelpStyle.Render("↑/↓ j/k: scroll • g/G: top/bottom • PgUp/PgDn: page • " + aiHelp + " • esc/q: back • " + scrollInfo))

	return b.String()
}

// getVisibleRows returns how many rows can be displayed
func (c *CompareView) getVisibleRows() int {
	// Reserve space for header, title, and footer
	reserved := 8 + c.getAnalysisPanelHeight()
	availableHeight := c.height - reserved
	if availableHeight < 1 {
		availableHeight = 20 // Default minimum
	}
	return availableHeight
}

// runAnalysis sends the patches to AI for semantic equivalence analysis
func (c *CompareView) runAnalysis() tea.Cmd {
	leftRaw := c.leftRaw
	rightRaw := c.rightRaw
	return func() tea.Msg {
		result, err := ai.AnalyzeSemanticEquivalence(leftRaw, rightRaw)
		return AnalysisCompleteMsg{Result: result, Err: err}
	}
}

// getAnalysisPanelHeight returns how many rows the analysis panel needs
func (c *CompareView) getAnalysisPanelHeight() int {
	if c.analyzing {
		return 2
	}
	if !c.showAnalysis {
		return 0
	}
	if c.analysisErr != nil {
		errLines := strings.Split(c.analysisErr.Error(), "\n")
		return 2 + len(errLines)
	}
	if c.analysisResult == nil {
		return 0
	}
	contentWidth := c.analysisContentWidth()
	height := 3 // separator + verdict + bottom separator
	height += len(wrapSingleLine("  "+c.analysisResult.Summary, contentWidth))
	if len(c.analysisResult.Issues) > 0 {
		height++ // "Issues:" header
		maxIssues := 8
		for i, issue := range c.analysisResult.Issues {
			if i >= maxIssues {
				height++
				break
			}
			height += len(wrapSingleLine("   • "+issue, contentWidth))
		}
	}
	return height
}

// analysisContentWidth returns the usable width for analysis panel text
func (c *CompareView) analysisContentWidth() int {
	width := c.width
	if width < 80 {
		width = 120
	}
	if width < 20 {
		width = 20
	}
	return width - 2
}

// renderAnalysisPanel renders the AI analysis result panel
func (c *CompareView) renderAnalysisPanel() string {
	var b strings.Builder

	width := c.width
	if width < 80 {
		width = 120
	}

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00BFFF"))
	separator := headerStyle.Render("── AI Analysis " + strings.Repeat("─", max(width-15, 10)))

	if c.analyzing {
		b.WriteString(separator)
		b.WriteString("\n")
		b.WriteString(components.MutedStyle.Render("  Analyzing semantic equivalence..."))
		b.WriteString("\n")
		return b.String()
	}

	contentWidth := c.analysisContentWidth()

	if c.analysisErr != nil {
		b.WriteString(separator)
		b.WriteString("\n")
		errMsg := c.analysisErr.Error()
		for _, line := range strings.Split(errMsg, "\n") {
			for _, wrapped := range wrapSingleLine("  "+line, contentWidth) {
				b.WriteString(components.ErrorStyle.Render(wrapped))
				b.WriteString("\n")
			}
		}
		b.WriteString(headerStyle.Render(strings.Repeat("─", max(width, 10))))
		b.WriteString("\n")
		return b.String()
	}

	if c.analysisResult == nil {
		return ""
	}

	b.WriteString(separator)
	b.WriteString("\n")

	result := c.analysisResult

	var verdictStyle lipgloss.Style
	var verdictIcon string
	switch result.Verdict {
	case ai.VerdictEquivalent:
		verdictStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#04B575"))
		verdictIcon = "✓"
	case ai.VerdictNotEquivalent:
		verdictStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF3B30"))
		verdictIcon = "✗"
	default:
		verdictStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF9500"))
		verdictIcon = "?"
	}

	verdictText := fmt.Sprintf("  %s %s (%s confidence)", verdictIcon, result.Verdict, result.Confidence)
	b.WriteString(verdictStyle.Render(verdictText))
	b.WriteString("\n")

	for _, wrapped := range wrapSingleLine("  "+result.Summary, contentWidth) {
		b.WriteString(components.TextStyle.Render(wrapped))
		b.WriteString("\n")
	}

	if len(result.Issues) > 0 {
		issueHeaderStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF9500"))
		b.WriteString(issueHeaderStyle.Render("  Issues:"))
		b.WriteString("\n")
		maxIssues := 8
		for i, issue := range result.Issues {
			if i >= maxIssues {
				remaining := len(result.Issues) - maxIssues
				b.WriteString(components.MutedStyle.Render(fmt.Sprintf("    ... and %d more", remaining)))
				b.WriteString("\n")
				break
			}
			for _, wrapped := range wrapSingleLine("   • "+issue, contentWidth) {
				b.WriteString(components.ErrorStyle.Render(wrapped))
				b.WriteString("\n")
			}
		}
	}

	b.WriteString(headerStyle.Render(strings.Repeat("─", max(width, 10))))
	b.WriteString("\n")

	return b.String()
}

// prepareWrappedContent converts parsed patches into formatted display lines with diff-of-diffs highlighting
func (c *CompareView) prepareWrappedContent() {
	// Calculate column width with safety check
	width := c.width
	if width < 80 {
		width = 120 // Default minimum width
	}
	columnWidth := (width - 3) / 2 // Split width, accounting for separator
	if columnWidth < 1 {
		columnWidth = 40 // Minimum column width
	}

	// Clear wrapped content
	c.leftWrapped = []wrappedLine{}
	c.rightWrapped = []wrappedLine{}

	// Create normalized representations of each patch for comparison
	leftNormalized := c.normalizePatch(c.leftPatch)
	rightNormalized := c.normalizePatch(c.rightPatch)

	// Compare the normalized patches to find differences
	dmp := diffmatchpatch.New()
	diffs := dmp.DiffMain(leftNormalized, rightNormalized, false)

	// Build a map of which normalized lines are different
	leftDiffMap := make(map[int]bool) // line index -> is different
	rightDiffMap := make(map[int]bool)

	leftIdx := 0
	rightIdx := 0
	leftNormLines := strings.Split(leftNormalized, "\n")
	rightNormLines := strings.Split(rightNormalized, "\n")

	for _, diff := range diffs {
		numLines := len(strings.Split(diff.Text, "\n"))
		if diff.Text != "" && !strings.HasSuffix(diff.Text, "\n") {
			numLines = len(strings.Split(diff.Text, "\n"))
		} else {
			numLines = len(strings.Split(strings.TrimSuffix(diff.Text, "\n"), "\n"))
		}

		switch diff.Type {
		case diffmatchpatch.DiffEqual:
			// These lines are the same in both patches
			leftIdx += numLines
			rightIdx += numLines
		case diffmatchpatch.DiffDelete:
			// Lines only in left patch (or different)
			for i := 0; i < numLines; i++ {
				leftDiffMap[leftIdx] = true
				leftIdx++
			}
		case diffmatchpatch.DiffInsert:
			// Lines only in right patch (or different)
			for i := 0; i < numLines; i++ {
				rightDiffMap[rightIdx] = true
				rightIdx++
			}
		}
	}

	// Convert patches to display lines with diff markers
	leftLines := c.patchToDisplayLinesWithDiffMap(c.leftPatch, columnWidth, true, leftDiffMap, leftNormLines)
	rightLines := c.patchToDisplayLinesWithDiffMap(c.rightPatch, columnWidth, false, rightDiffMap, rightNormLines)

	// Align the two sides
	maxLines := max(len(leftLines), len(rightLines))
	for len(leftLines) < maxLines {
		leftLines = append(leftLines, wrappedLine{content: "", originalIdx: -1})
	}
	for len(rightLines) < maxLines {
		rightLines = append(rightLines, wrappedLine{content: "", originalIdx: -1})
	}

	c.leftWrapped = leftLines
	c.rightWrapped = rightLines
}

// normalizePatch converts a patch into a normalized text representation for comparison
// Line numbers are excluded since they can differ due to different base states
func (c *CompareView) normalizePatch(patch *ParsedPatch) string {
	if patch == nil {
		return ""
	}

	var lines []string

	for _, file := range patch.Files {
		// Add file marker
		filePath := file.NewPath
		if file.IsDeleted {
			filePath = file.OldPath
		}

		fileMarker := "FILE:" + filePath
		if file.IsNew {
			fileMarker += ":NEW"
		} else if file.IsDeleted {
			fileMarker += ":DELETED"
		}
		lines = append(lines, fileMarker)

		if file.IsBinary {
			lines = append(lines, "BINARY")
			continue
		}

		// Add each line from hunks (excluding line numbers - only type and content matter)
		for _, hunk := range file.Hunks {
			for _, diffLine := range hunk.Lines {
				var lineType string
				switch diffLine.Type {
				case LineAdded:
					lineType = "+"
				case LineRemoved:
					lineType = "-"
				case LineContext:
					lineType = " "
				}
				// Format: "type:content" (no line numbers - they can differ due to base state)
				lines = append(lines, fmt.Sprintf("%s:%s", lineType, diffLine.Content))
			}
		}
	}

	return strings.Join(lines, "\n")
}

// patchToDisplayLinesWithDiffMap converts a parsed patch into formatted display lines with diff highlighting
func (c *CompareView) patchToDisplayLinesWithDiffMap(patch *ParsedPatch, columnWidth int, isLeft bool, diffMap map[int]bool, normLines []string) []wrappedLine {
	var lines []wrappedLine

	if patch == nil {
		return lines
	}

	normIdx := 0

	// Add each file
	for _, file := range patch.Files {
		// File header
		filePath := file.NewPath
		if file.IsDeleted {
			filePath = file.OldPath
		}

		fileHeader := "┌─ " + filePath
		if file.IsNew {
			fileHeader += " [NEW]"
		} else if file.IsDeleted {
			fileHeader += " [DELETED]"
		}

		headerParts := wrapSingleLine(fileHeader, columnWidth)
		for _, part := range headerParts {
			lines = append(lines, wrappedLine{
				content:      part,
				originalIdx:  -1,
				isDifferent:  false, // Structural element, never highlight
				isFileHeader: true,  // Mark as file header for styling
			})
		}

		// Skip the FILE: line in normalized representation
		normIdx++

		// Binary file notice
		if file.IsBinary {
			isBinaryDiff := diffMap[normIdx]
			lines = append(lines, wrappedLine{
				content:     "│  Binary file",
				originalIdx: -1,
				isDifferent: isBinaryDiff,
			})
			normIdx++ // Skip BINARY line
			lines = append(lines, wrappedLine{
				content:      "└" + strings.Repeat("─", min(columnWidth-1, 40)),
				originalIdx:  -1,
				isFileHeader: true, // Structural element
			})
			lines = append(lines, wrappedLine{content: "", originalIdx: -1})
			continue
		}

		// Add a separator line after header
		if len(file.Hunks) > 0 {
			lines = append(lines, wrappedLine{
				content:      "│",
				originalIdx:  -1,
				isFileHeader: true, // Structural element
			})
		}

		// Add each hunk
		for hunkIdx, hunk := range file.Hunks {
			// Add visual separator between hunks if not first
			if hunkIdx > 0 {
				lines = append(lines, wrappedLine{
					content:      "│ " + strings.Repeat("·", min(columnWidth-3, 40)),
					originalIdx:  -1,
					isFileHeader: true, // Structural separator
				})
			}

			// Add each line in the hunk
			for _, diffLine := range hunk.Lines {
				lineNum := ""
				if isLeft {
					if diffLine.OldLineNum > 0 {
						lineNum = fmt.Sprintf("%4d", diffLine.OldLineNum)
					} else {
						lineNum = "    "
					}
				} else {
					if diffLine.NewLineNum > 0 {
						lineNum = fmt.Sprintf("%4d", diffLine.NewLineNum)
					} else {
						lineNum = "    "
					}
				}

				// Determine if this line is different between patches
				isDiff := diffMap[normIdx]
				normIdx++

				// Format: "lineNum│ content"
				formattedLine := lineNum + "│ " + diffLine.Content

				// Wrap if needed
				contentWidth := columnWidth
				wrappedParts := wrapSingleLine(formattedLine, contentWidth)

				for partIdx, part := range wrappedParts {
					wrapped := wrappedLine{
						content:       part,
						originalIdx:   -1,
						patchLineType: diffLine.Type, // Track original patch line type for text coloring
					}

					// Only mark the first part of a wrapped line
					if partIdx == 0 && isDiff {
						// Mark as different between patches (don't use isAddition/isDeletion for diff-of-diffs)
						wrapped.isDifferent = true
					}

					lines = append(lines, wrapped)
				}
			}
		}

		// Add closing border and spacing between files
		if len(file.Hunks) > 0 {
			lines = append(lines, wrappedLine{
				content:      "└" + strings.Repeat("─", min(columnWidth-1, 40)),
				originalIdx:  -1,
				isFileHeader: true, // Structural element
			})
		}
		lines = append(lines, wrappedLine{content: "", originalIdx: -1})
	}

	return lines
}

// wrapSingleLine wraps a single line into multiple parts based on visual width
func wrapSingleLine(line string, maxWidth int) []string {
	// Expand tabs to spaces first (tabs = 4 spaces)
	line = strings.ReplaceAll(line, "\t", "    ")

	if line == "" {
		return []string{""}
	}

	// If line fits, return as-is
	if runewidth.StringWidth(line) <= maxWidth {
		return []string{line}
	}

	var parts []string
	runes := []rune(line)
	start := 0

	for start < len(runes) {
		// Find how many runes fit in maxWidth
		width := 0
		end := start

		for end < len(runes) {
			runeW := runewidth.RuneWidth(runes[end])
			if width+runeW > maxWidth {
				break
			}
			width += runeW
			end++
		}

		// If we couldn't fit any character, force at least one
		if end == start && start < len(runes) {
			end = start + 1
		}

		parts = append(parts, string(runes[start:end]))
		start = end
	}

	if len(parts) == 0 {
		return []string{""}
	}

	return parts
}

// padToWidth pads a string to a specific visual width
func padToWidth(s string, width int) string {
	currentWidth := runewidth.StringWidth(s)
	if currentWidth >= width {
		return s
	}
	return s + strings.Repeat(" ", width-currentWidth)
}

// Type returns the view type
func (c *CompareView) Type() models.ViewType {
	return models.ViewCompare
}

// ParsedPatch represents a parsed git patch
type ParsedPatch struct {
	CommitInfo CommitInfo
	Files      []FileDiff
}

// CommitInfo represents commit metadata
type CommitInfo struct {
	Hash    string
	Author  string
	Date    string
	Message string
}

// FileDiff represents changes to a single file
type FileDiff struct {
	OldPath   string
	NewPath   string
	IsNew     bool
	IsDeleted bool
	IsBinary  bool
	Hunks     []Hunk
}

// Hunk represents a section of changes within a file
type Hunk struct {
	OldStart int
	OldLines int
	NewStart int
	NewLines int
	Header   string
	Lines    []DiffLine
}

// DiffLine represents a single line in a diff
type DiffLine struct {
	Type       LineType
	Content    string
	OldLineNum int // 0 if added
	NewLineNum int // 0 if removed
}

// LineType represents the type of diff line
type LineType int

const (
	LineContext LineType = iota
	LineAdded
	LineRemoved
)

// parsePatch parses raw git show output into a structured format
func parsePatch(raw string) *ParsedPatch {
	patch := &ParsedPatch{
		CommitInfo: CommitInfo{},
		Files:      []FileDiff{},
	}

	lines := strings.Split(raw, "\n")
	if len(lines) == 0 {
		return patch
	}

	i := 0

	// Parse commit metadata
	for i < len(lines) {
		line := lines[i]

		if strings.HasPrefix(line, "commit ") {
			patch.CommitInfo.Hash = strings.TrimPrefix(line, "commit ")
		} else if strings.HasPrefix(line, "Author: ") {
			patch.CommitInfo.Author = strings.TrimPrefix(line, "Author: ")
		} else if strings.HasPrefix(line, "Date: ") {
			patch.CommitInfo.Date = strings.TrimPrefix(line, "Date: ")
		} else if strings.HasPrefix(line, "    ") && patch.CommitInfo.Message == "" {
			// Commit message (indented with 4 spaces)
			patch.CommitInfo.Message = strings.TrimPrefix(line, "    ")
		} else if strings.HasPrefix(line, "diff --git ") {
			// Start of file diffs
			break
		}
		i++
	}

	// Parse file diffs
	for i < len(lines) {
		line := lines[i]

		if strings.HasPrefix(line, "diff --git ") {
			fileDiff, nextIdx := parseFileDiff(lines, i)
			if fileDiff != nil {
				patch.Files = append(patch.Files, *fileDiff)
			}
			i = nextIdx
		} else {
			i++
		}
	}

	return patch
}

// parseFileDiff parses a single file's diff starting at the given index
func parseFileDiff(lines []string, startIdx int) (*FileDiff, int) {
	if startIdx >= len(lines) {
		return nil, startIdx
	}

	fileDiff := &FileDiff{
		Hunks: []Hunk{},
	}

	i := startIdx
	line := lines[i]

	// Parse "diff --git a/path b/path"
	if strings.HasPrefix(line, "diff --git ") {
		parts := strings.Fields(line)
		if len(parts) >= 4 {
			fileDiff.OldPath = strings.TrimPrefix(parts[2], "a/")
			fileDiff.NewPath = strings.TrimPrefix(parts[3], "b/")
		}
	}
	i++

	// Parse file mode and headers
	for i < len(lines) {
		line = lines[i]

		if strings.HasPrefix(line, "new file mode ") {
			fileDiff.IsNew = true
		} else if strings.HasPrefix(line, "deleted file mode ") {
			fileDiff.IsDeleted = true
		} else if strings.HasPrefix(line, "Binary files ") {
			fileDiff.IsBinary = true
			i++
			return fileDiff, i
		} else if strings.HasPrefix(line, "@@ ") {
			// Start of hunks
			break
		} else if strings.HasPrefix(line, "diff --git ") {
			// Next file
			return fileDiff, i
		}
		i++
	}

	// Parse hunks
	for i < len(lines) {
		line = lines[i]

		if strings.HasPrefix(line, "@@ ") {
			hunk, nextIdx := parseHunk(lines, i)
			if hunk != nil {
				fileDiff.Hunks = append(fileDiff.Hunks, *hunk)
			}
			i = nextIdx
		} else if strings.HasPrefix(line, "diff --git ") {
			// Next file
			break
		} else {
			i++
		}
	}

	return fileDiff, i
}

// parseHunk parses a single hunk starting at the given index
func parseHunk(lines []string, startIdx int) (*Hunk, int) {
	if startIdx >= len(lines) {
		return nil, startIdx
	}

	hunk := &Hunk{
		Lines: []DiffLine{},
	}

	i := startIdx
	line := lines[i]

	// Parse hunk header: @@ -oldStart,oldLines +newStart,newLines @@ optional context
	if strings.HasPrefix(line, "@@ ") {
		hunk.Header = line

		// Extract line numbers
		// Format: @@ -1,5 +1,7 @@ optional context
		parts := strings.Split(line, "@@")
		if len(parts) >= 2 {
			ranges := strings.TrimSpace(parts[1])
			rangeParts := strings.Fields(ranges)

			if len(rangeParts) >= 2 {
				// Parse old range
				oldRange := strings.TrimPrefix(rangeParts[0], "-")
				if strings.Contains(oldRange, ",") {
					fmt.Sscanf(oldRange, "%d,%d", &hunk.OldStart, &hunk.OldLines)
				} else {
					fmt.Sscanf(oldRange, "%d", &hunk.OldStart)
					hunk.OldLines = 1
				}

				// Parse new range
				newRange := strings.TrimPrefix(rangeParts[1], "+")
				if strings.Contains(newRange, ",") {
					fmt.Sscanf(newRange, "%d,%d", &hunk.NewStart, &hunk.NewLines)
				} else {
					fmt.Sscanf(newRange, "%d", &hunk.NewStart)
					hunk.NewLines = 1
				}
			}
		}
	}
	i++

	// Parse hunk lines
	oldLineNum := hunk.OldStart
	newLineNum := hunk.NewStart

	for i < len(lines) {
		line = lines[i]

		if strings.HasPrefix(line, "@@ ") || strings.HasPrefix(line, "diff --git ") {
			// Next hunk or file
			break
		}

		diffLine := DiffLine{}

		if len(line) > 0 {
			switch line[0] {
			case '+':
				diffLine.Type = LineAdded
				diffLine.Content = line[1:]
				diffLine.NewLineNum = newLineNum
				newLineNum++
			case '-':
				diffLine.Type = LineRemoved
				diffLine.Content = line[1:]
				diffLine.OldLineNum = oldLineNum
				oldLineNum++
			case ' ':
				diffLine.Type = LineContext
				diffLine.Content = line[1:]
				diffLine.OldLineNum = oldLineNum
				diffLine.NewLineNum = newLineNum
				oldLineNum++
				newLineNum++
			case '\\':
				// "\ No newline at end of file" - skip
				i++
				continue
			default:
				// Context line without space prefix (git sometimes omits it)
				diffLine.Type = LineContext
				diffLine.Content = line
				diffLine.OldLineNum = oldLineNum
				diffLine.NewLineNum = newLineNum
				oldLineNum++
				newLineNum++
			}
		} else {
			// Empty line is context
			diffLine.Type = LineContext
			diffLine.Content = ""
			diffLine.OldLineNum = oldLineNum
			diffLine.NewLineNum = newLineNum
			oldLineNum++
			newLineNum++
		}

		hunk.Lines = append(hunk.Lines, diffLine)
		i++
	}

	return hunk, i
}
