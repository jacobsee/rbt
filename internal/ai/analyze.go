package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/oauth2/google"
)

type Verdict string

const (
	VerdictEquivalent    Verdict = "EQUIVALENT"
	VerdictNotEquivalent Verdict = "NOT_EQUIVALENT"
	VerdictError         Verdict = "ERROR"
)

type Confidence string

const (
	ConfidenceHigh   Confidence = "HIGH"
	ConfidenceMedium Confidence = "MEDIUM"
	ConfidenceLow    Confidence = "LOW"
)

type AnalysisResult struct {
	Verdict     Verdict
	Confidence  Confidence
	Summary     string
	Issues      []string
	RawResponse string
}

type vertexRequest struct {
	AnthropicVersion string    `json:"anthropic_version"`
	MaxTokens        int       `json:"max_tokens"`
	Messages         []message `json:"messages"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type vertexResponse struct {
	Content []contentBlock `json:"content"`
	Error   *vertexError   `json:"error,omitempty"`
}

type contentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type vertexError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
}

func AnalyzeSemanticEquivalence(leftPatch, rightPatch string) (*AnalysisResult, error) {
	if leftPatch == "" && rightPatch == "" {
		return &AnalysisResult{
			Verdict:    VerdictEquivalent,
			Confidence: ConfidenceHigh,
			Summary:    "Both patches are empty.",
		}, nil
	}
	if leftPatch == "" {
		return &AnalysisResult{
			Verdict:    VerdictEquivalent,
			Confidence: ConfidenceHigh,
			Summary:    "New commit with no previous version to compare against.",
		}, nil
	}
	if rightPatch == "" {
		return &AnalysisResult{
			Verdict:    VerdictNotEquivalent,
			Confidence: ConfidenceHigh,
			Summary:    "Commit is missing from the rebase branch entirely.",
			Issues:     []string{"Commit was not cherry-picked to the rebase branch"},
		}, nil
	}

	projectID := os.Getenv("ANTHROPIC_VERTEX_PROJECT_ID")
	if projectID == "" {
		projectID = os.Getenv("GOOGLE_CLOUD_PROJECT")
	}
	if projectID == "" {
		return nil, fmt.Errorf("no Google Cloud project configured\nSet ANTHROPIC_VERTEX_PROJECT_ID or GOOGLE_CLOUD_PROJECT")
	}

	region := os.Getenv("CLOUD_ML_REGION")
	if region == "" {
		region = "us-east5"
	}

	model := os.Getenv("ANTHROPIC_VERTEX_MODEL")
	if model == "" {
		model = "claude-sonnet-4-6"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	creds, err := google.FindDefaultCredentials(ctx, "https://www.googleapis.com/auth/cloud-platform")
	if err != nil {
		return nil, fmt.Errorf("failed to get Google Cloud credentials: %w\nRun 'gcloud auth application-default login' to authenticate", err)
	}

	token, err := creds.TokenSource.Token()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	prompt := buildAnalysisPrompt(leftPatch, rightPatch)

	reqBody := vertexRequest{
		AnthropicVersion: "vertex-2023-10-16",
		MaxTokens:        1024,
		Messages: []message{
			{Role: "user", Content: prompt},
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf(
		"https://%s-aiplatform.googleapis.com/v1/projects/%s/locations/%s/publishers/anthropic/models/%s:rawPredict",
		region, projectID, region, model,
	)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var vertexResp vertexResponse
	if err := json.Unmarshal(respBody, &vertexResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if vertexResp.Error != nil {
		return nil, fmt.Errorf("API error: %s", vertexResp.Error.Message)
	}

	var responseText string
	for _, block := range vertexResp.Content {
		if block.Type == "text" {
			responseText += block.Text
		}
	}

	return parseAnalysisResponse(responseText), nil
}

func buildAnalysisPrompt(leftPatch, rightPatch string) string {
	return fmt.Sprintf(`You are analyzing two versions of a cherry-picked commit to determine if they are semantically equivalent.

The LEFT patch is the original commit from the downstream branch.
The RIGHT patch is the cherry-picked version on the current rebase branch.

When cherry-picks are clean, the patches should be nearly identical - only line numbers and surrounding context lines may differ due to different base states. When cherry-picks required conflict resolution, there may be meaningful differences that could indicate bugs or unintended changes.

Analyze these two patches and determine:
1. Are they semantically equivalent? (Do they make the same logical changes?)
2. If not, what specific differences exist?
3. Do any differences suggest problematic conflict resolution?

Ignore differences that are expected and harmless:
- Different line numbers (different base states cause this)
- Different context lines (surrounding unchanged code may differ)
- Whitespace-only differences in context lines

Flag differences that matter:
- Added or removed lines that change program behavior
- Modified conditions, logic, or control flow
- Missing or extra function calls
- Changed variable names or values in the actual patch content (+ and - lines)

LEFT (DOWNSTREAM) PATCH:
%s

RIGHT (REBASE BRANCH) PATCH:
%s

Respond in this exact format:

VERDICT: <EQUIVALENT or NOT_EQUIVALENT>
CONFIDENCE: <HIGH, MEDIUM, or LOW>
SUMMARY: <1-2 sentence summary of the comparison>
ISSUES:
<If NOT_EQUIVALENT, list each issue as "- <description>". If EQUIVALENT, write "None">`, leftPatch, rightPatch)
}

func parseAnalysisResponse(response string) *AnalysisResult {
	result := &AnalysisResult{
		RawResponse: response,
		Verdict:     VerdictError,
		Confidence:  ConfidenceLow,
	}

	lines := strings.Split(response, "\n")

	for i, line := range lines {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "VERDICT:") {
			verdict := strings.TrimSpace(strings.TrimPrefix(line, "VERDICT:"))
			if strings.Contains(verdict, "NOT") {
				result.Verdict = VerdictNotEquivalent
			} else if strings.Contains(verdict, "EQUIVALENT") {
				result.Verdict = VerdictEquivalent
			}
		}

		if strings.HasPrefix(line, "CONFIDENCE:") {
			conf := strings.TrimSpace(strings.TrimPrefix(line, "CONFIDENCE:"))
			switch {
			case strings.Contains(conf, "HIGH"):
				result.Confidence = ConfidenceHigh
			case strings.Contains(conf, "MEDIUM"):
				result.Confidence = ConfidenceMedium
			case strings.Contains(conf, "LOW"):
				result.Confidence = ConfidenceLow
			}
		}

		if strings.HasPrefix(line, "SUMMARY:") {
			result.Summary = strings.TrimSpace(strings.TrimPrefix(line, "SUMMARY:"))
		}

		if strings.HasPrefix(line, "ISSUES:") {
			for j := i + 1; j < len(lines); j++ {
				issueLine := strings.TrimSpace(lines[j])
				if issueLine == "" {
					continue
				}
				if issueLine == "None" || issueLine == "- None" {
					break
				}
				if strings.HasPrefix(issueLine, "- ") {
					result.Issues = append(result.Issues, strings.TrimPrefix(issueLine, "- "))
				} else if strings.HasPrefix(issueLine, "* ") {
					result.Issues = append(result.Issues, strings.TrimPrefix(issueLine, "* "))
				}
			}
		}
	}

	if result.Verdict == VerdictError {
		result.Summary = "Could not parse AI response. Raw response available."
	}

	return result
}
