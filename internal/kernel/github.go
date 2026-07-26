package kernel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type EvidenceDraft struct {
	SourceType       string          `json:"source_type"`
	ExternalURI      string          `json:"external_uri"`
	ExternalRef      string          `json:"external_ref"`
	Summary          string          `json:"summary"`
	ValidationStatus string          `json:"validation_status"`
	Snapshot         json.RawMessage `json:"snapshot"`
}

type GitHubConnector interface {
	Collect(context.Context, string, string) ([]EvidenceDraft, error)
}

type GitHubConnectorFunc func(context.Context, string, string) ([]EvidenceDraft, error)

func (collect GitHubConnectorFunc) Collect(
	ctx context.Context,
	pullRequestURL string,
	token string,
) ([]EvidenceDraft, error) {
	return collect(ctx, pullRequestURL, token)
}

type githubConnector struct {
	apiBase string
	client  *http.Client
}

func NewGitHubConnector(apiBase string, client *http.Client) GitHubConnector {
	if apiBase == "" {
		apiBase = "https://api.github.com"
	}
	if client == nil {
		client = http.DefaultClient
	}
	return &githubConnector{apiBase: strings.TrimRight(apiBase, "/"), client: client}
}

func (connector *githubConnector) Collect(
	ctx context.Context,
	pullRequestURL string,
	token string,
) ([]EvidenceDraft, error) {
	owner, repository, number, err := parsePullRequestURL(pullRequestURL)
	if err != nil {
		return nil, err
	}
	var pull struct {
		Number  int    `json:"number"`
		Title   string `json:"title"`
		State   string `json:"state"`
		Merged  bool   `json:"merged"`
		HTMLURL string `json:"html_url"`
		Head    struct {
			SHA string `json:"sha"`
		} `json:"head"`
	}
	if err := connector.get(ctx, fmt.Sprintf("/repos/%s/%s/pulls/%s", owner, repository, number), token, &pull); err != nil {
		return nil, err
	}
	var reviews []struct {
		ID      int    `json:"id"`
		State   string `json:"state"`
		HTMLURL string `json:"html_url"`
	}
	if err := connector.get(ctx, fmt.Sprintf("/repos/%s/%s/pulls/%s/reviews", owner, repository, number), token, &reviews); err != nil {
		return nil, err
	}
	var checks struct {
		CheckRuns []struct {
			ID         int    `json:"id"`
			Name       string `json:"name"`
			Status     string `json:"status"`
			Conclusion string `json:"conclusion"`
			HTMLURL    string `json:"html_url"`
		} `json:"check_runs"`
	}
	if pull.Head.SHA == "" {
		return nil, errors.New("GitHub pull request has no head SHA")
	}
	if err := connector.get(ctx, fmt.Sprintf("/repos/%s/%s/commits/%s/check-runs", owner, repository, pull.Head.SHA), token, &checks); err != nil {
		return nil, err
	}
	drafts := []EvidenceDraft{draftFrom(
		"github_pr", pull.HTMLURL, fmt.Sprint(pull.Number),
		"PR："+pull.Title, verifiedIf(pull.Merged), pull,
	)}
	reviewVerified := false
	reviewURI := pull.HTMLURL
	for _, review := range reviews {
		if review.State == "APPROVED" {
			reviewVerified = true
			reviewURI = review.HTMLURL
			break
		}
	}
	drafts = append(drafts, draftFrom(
		"github_review", reviewURI, fmt.Sprint(pull.Number),
		"代码审查", verifiedIf(reviewVerified), reviews,
	))
	pipelineVerified := len(checks.CheckRuns) > 0
	for _, check := range checks.CheckRuns {
		if check.Status != "completed" || check.Conclusion != "success" {
			pipelineVerified = false
		}
	}
	drafts = append(drafts, draftFrom(
		"github_pipeline", pull.HTMLURL, pull.Head.SHA,
		"流水线检查", verifiedIf(pipelineVerified), checks,
	))
	for _, check := range checks.CheckRuns {
		drafts = append(drafts, draftFrom(
			"test_result", check.HTMLURL, fmt.Sprint(check.ID),
			check.Name, verifiedIf(check.Status == "completed" && check.Conclusion == "success"), check,
		))
	}
	return drafts, nil
}

func draftFrom(
	sourceType string,
	uri string,
	ref string,
	summary string,
	status string,
	snapshot any,
) EvidenceDraft {
	raw, _ := json.Marshal(snapshot)
	return EvidenceDraft{
		SourceType: sourceType, ExternalURI: uri, ExternalRef: ref,
		Summary: summary, ValidationStatus: status, Snapshot: raw,
	}
}

func verifiedIf(ok bool) string {
	if ok {
		return "verified"
	}
	return "failed"
}

func parsePullRequestURL(raw string) (string, string, string, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", "", "", err
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if parsed.Host != "github.com" || len(parts) != 4 || parts[2] != "pull" || parts[3] == "" {
		return "", "", "", errors.New("pull request URL must match https://github.com/{owner}/{repo}/pull/{number}")
	}
	return parts[0], parts[1], parts[3], nil
}

func (connector *githubConnector) get(
	ctx context.Context,
	path string,
	token string,
	target any,
) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, connector.apiBase+path, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := connector.client.Do(request)
	if err != nil {
		return fmt.Errorf("request GitHub evidence: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub evidence request returned %d", response.StatusCode)
	}
	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		return fmt.Errorf("decode GitHub evidence: %w", err)
	}
	return nil
}
