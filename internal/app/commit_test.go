package app

import (
	"testing"
)

func TestParseCommit(t *testing.T) {
	tests := []struct {
		name          string
		hash          string
		subject       string
		expectedType  CommitType
		expectedClean string
		expectedPR    string
	}{
		{
			name:          "carry commit",
			hash:          "abc123def456",
			subject:       "UPSTREAM: <carry>: Add custom authentication",
			expectedType:  CommitTypeCarry,
			expectedClean: "Add custom authentication",
			expectedPR:    "",
		},
		{
			name:          "drop commit",
			hash:          "def456abc123",
			subject:       "UPSTREAM: <drop>: Update generated docs",
			expectedType:  CommitTypeDrop,
			expectedClean: "Update generated docs",
			expectedPR:    "",
		},
		{
			name:          "PR commit",
			hash:          "123abc456def",
			subject:       "UPSTREAM: 12345: Fix memory leak",
			expectedType:  CommitTypePR,
			expectedClean: "Fix memory leak",
			expectedPR:    "12345",
		},
		{
			name:          "unknown commit",
			hash:          "456def123abc",
			subject:       "Regular commit message",
			expectedType:  CommitTypeUnknown,
			expectedClean: "Regular commit message",
			expectedPR:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commit := ParseCommit(tt.hash, tt.subject)

			if commit.Hash != tt.hash {
				t.Errorf("Expected hash %s, got %s", tt.hash, commit.Hash)
			}

			if commit.Subject != tt.subject {
				t.Errorf("Expected subject %s, got %s", tt.subject, commit.Subject)
			}

			if commit.Type != tt.expectedType {
				t.Errorf("Expected type %v, got %v", tt.expectedType, commit.Type)
			}

			if commit.CleanSubject != tt.expectedClean {
				t.Errorf("Expected clean subject %s, got %s", tt.expectedClean, commit.CleanSubject)
			}

			if commit.PRNumber != tt.expectedPR {
				t.Errorf("Expected PR number %s, got %s", tt.expectedPR, commit.PRNumber)
			}
		})
	}
}

func TestIsUpstreamCommit(t *testing.T) {
	tests := []struct {
		subject  string
		expected bool
	}{
		{"UPSTREAM: <carry>: Test", true},
		{"UPSTREAM: <drop>: Test", true},
		{"UPSTREAM: 123: Test", true},
		{"upstream: test", false},
		{"Regular commit", false},
		{"UPSTREAM:test", false},             // No space after colon - invalid
		{"  UPSTREAM: <carry>: Test", false}, // Leading space - invalid
	}

	for _, tt := range tests {
		t.Run(tt.subject, func(t *testing.T) {
			result := IsUpstreamCommit(tt.subject)
			if result != tt.expected {
				t.Errorf("For %q: expected %v, got %v", tt.subject, tt.expected, result)
			}
		})
	}
}

func TestCommitTypeString(t *testing.T) {
	tests := []struct {
		commitType CommitType
		prNumber   string
		expected   string
	}{
		{CommitTypeCarry, "", "carry"},
		{CommitTypeDrop, "", "drop"},
		{CommitTypePR, "12345", "PR#12345"},
		{CommitTypeUnknown, "", "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			commit := &Commit{
				Type:     tt.commitType,
				PRNumber: tt.prNumber,
			}
			result := commit.TypeString()
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestDisplaySubject(t *testing.T) {
	tests := []struct {
		name     string
		commit   *Commit
		expected string
	}{
		{
			name: "carry commit",
			commit: &Commit{
				Type:         CommitTypeCarry,
				CleanSubject: "Add feature",
			},
			expected: "[carry] Add feature",
		},
		{
			name: "drop commit",
			commit: &Commit{
				Type:         CommitTypeDrop,
				CleanSubject: "Update docs",
			},
			expected: "[drop] Update docs",
		},
		{
			name: "PR commit",
			commit: &Commit{
				Type:         CommitTypePR,
				PRNumber:     "123",
				CleanSubject: "Fix bug",
			},
			expected: "[PR#123] Fix bug",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.commit.DisplaySubject()
			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestMatchesSubject(t *testing.T) {
	commit := &Commit{
		Subject:      "UPSTREAM: <carry>: Add authentication",
		CleanSubject: "Add authentication",
	}

	tests := []struct {
		otherSubject string
		expected     bool
	}{
		{"UPSTREAM: <carry>: Add authentication", true},  // Exact match
		{"UPSTREAM: <carry>: Add authentication ", true}, // With trailing space
		{"Add authentication", false},                    // No prefix - no match
		{"UPSTREAM: <carry>: Add authorization", false},  // Different message
		{"Something else entirely", false},               // No match
	}

	for _, tt := range tests {
		t.Run(tt.otherSubject, func(t *testing.T) {
			result := commit.MatchesSubject(tt.otherSubject)
			if result != tt.expected {
				t.Errorf("For %q: expected %v, got %v", tt.otherSubject, tt.expected, result)
			}
		})
	}
}
