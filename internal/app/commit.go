package app

import (
	"regexp"
	"strings"
)

// CommitType represents the type of upstream commit
type CommitType int

const (
	CommitTypeUnknown CommitType = iota
	CommitTypeCarry              // UPSTREAM: <carry>:
	CommitTypeDrop               // UPSTREAM: <drop>:
	CommitTypePR                 // UPSTREAM: 12345:
)

// CommitStatus represents whether a commit is present, missing, or new
type CommitStatus int

const (
	StatusPresent CommitStatus = iota // In downstream, present on current branch
	StatusMissing                     // In downstream, missing on current branch
	StatusNew                         // Not in downstream, new on current branch
)

// Commit represents a git commit with UPSTREAM prefix
type Commit struct {
	Hash         string       // Full commit hash
	ShortHash    string       // Abbreviated commit hash
	Subject      string       // First line of commit message (including UPSTREAM: prefix)
	CleanSubject string       // Subject without UPSTREAM: prefix
	Type         CommitType   // Type of upstream commit
	PRNumber     string       // PR number if Type is CommitTypePR
	Status       CommitStatus // Whether commit is present, missing, or new
}

var (
	// Regex patterns for UPSTREAM commit detection
	upstreamPrefixRegex = regexp.MustCompile(`^UPSTREAM:\s+`)
	carryRegex          = regexp.MustCompile(`^UPSTREAM:\s+<carry>:\s+(.+)$`)
	dropRegex           = regexp.MustCompile(`^UPSTREAM:\s+<drop>:\s+(.+)$`)
	prRegex             = regexp.MustCompile(`^UPSTREAM:\s+(\d+):\s+(.+)$`)
)

// ParseCommit parses a commit subject line and returns commit info
func ParseCommit(hash, subject string) *Commit {
	shortHash := hash
	if len(hash) > 7 {
		shortHash = hash[:7]
	}
	commit := &Commit{
		Hash:      hash,
		ShortHash: shortHash,
		Subject:   subject,
		Type:      CommitTypeUnknown,
	}

	// Try to match commit type patterns
	if match := carryRegex.FindStringSubmatch(subject); match != nil {
		commit.Type = CommitTypeCarry
		commit.CleanSubject = match[1]
	} else if match := dropRegex.FindStringSubmatch(subject); match != nil {
		commit.Type = CommitTypeDrop
		commit.CleanSubject = match[1]
	} else if match := prRegex.FindStringSubmatch(subject); match != nil {
		commit.Type = CommitTypePR
		commit.PRNumber = match[1]
		commit.CleanSubject = match[2]
	} else {
		commit.CleanSubject = subject
	}

	return commit
}

// IsUpstreamCommit checks if a commit subject has UPSTREAM: prefix
func IsUpstreamCommit(subject string) bool {
	return upstreamPrefixRegex.MatchString(subject)
}

// TypeString returns a human-readable type string
func (c *Commit) TypeString() string {
	switch c.Type {
	case CommitTypeCarry:
		return "carry"
	case CommitTypeDrop:
		return "drop"
	case CommitTypePR:
		return "PR#" + c.PRNumber
	default:
		return "unknown"
	}
}

// DisplaySubject returns the subject to display (with type indicator)
func (c *Commit) DisplaySubject() string {
	var prefix string
	switch c.Type {
	case CommitTypeCarry:
		prefix = "[carry] "
	case CommitTypeDrop:
		prefix = "[drop] "
	case CommitTypePR:
		prefix = "[PR#" + c.PRNumber + "] "
	}
	return prefix + c.CleanSubject
}

// MatchesSubject checks if another subject line matches this commit.
// Matching is based on exact first line of commit message to determine
// if a commit is present on another branch.
func (c *Commit) MatchesSubject(otherSubject string) bool {
	return strings.TrimSpace(c.Subject) == strings.TrimSpace(otherSubject)
}

// RebaseCommit represents a commit being tracked during an update rebase
type RebaseCommit struct {
	Hash             string `json:"hash"`
	Subject          string `json:"subject"`
	CherryPicked     bool   `json:"cherry_picked"`
	ConflictResolved bool   `json:"conflict_resolved"`
}
