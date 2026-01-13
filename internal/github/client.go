// Package github provides GitHub API client functionality.
package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/qihonggang/issue2md/internal/parser"
)

const (
	githubAPIURL   = "https://api.github.com"
	defaultTimeout = 30 * time.Second
)

// NewClient creates a new GitHub API client.
//
// The token parameter is an optional GitHub Personal Access Token.
// If token is an empty string, the client will access without authentication (rate limited).
func NewClient(token string) *Client {
	httpClient := &http.Client{
		Timeout: defaultTimeout,
	}

	return &Client{
		client:  httpClient,
		token:   token,
		baseURL: githubAPIURL,
	}
}

// Client represents a GitHub API client.
type Client struct {
	client  *http.Client
	token   string
	baseURL string // For testing purposes
}

// GetIssue fetches an issue from GitHub API.
func (c *Client) GetIssue(ctx context.Context, owner, repo string, number int) (*Resource, error) {
	url := fmt.Sprintf("%s/repos/%s/%s/issues/%d", c.baseURL, owner, repo, number)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, &APIError{
			StatusCode: 0,
			Message:    fmt.Sprintf("failed to create request: %v", err),
			URL:        url,
			Err:        err,
		}
	}

	// Add authorization header if token is provided
	if c.token != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.token))
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, &APIError{
			StatusCode: 0,
			Message:    fmt.Sprintf("request failed: %v", err),
			URL:        url,
			Err:        err,
		}
	}
	defer resp.Body.Close()

	// Handle error responses
	if resp.StatusCode != http.StatusOK {
		var errResp struct {
			Message string `json:"message"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
			return nil, &APIError{
				StatusCode: resp.StatusCode,
				Message:    "failed to decode error response",
				URL:        url,
				Err:        err,
			}
		}
		return nil, &APIError{
			StatusCode: resp.StatusCode,
			Message:    errResp.Message,
			URL:        url,
			Err:        fmt.Errorf("GitHub API error: %s", errResp.Message),
		}
	}

	// Parse successful response
	var issue struct {
		Number    int `json:"number"`
		Title     string `json:"title"`
		Body      string `json:"body"`
		State     string `json:"state"`
		User      struct {
			Login string `json:"login"`
		} `json:"user"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		HTMLURL   string    `json:"html_url"`
		Labels    []struct {
			Name string `json:"name"`
		} `json:"labels"`
		Milestone *struct {
			Title string `json:"title"`
		} `json:"milestone"`
		Assignees []struct {
			Login string `json:"login"`
		} `json:"assignees"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&issue); err != nil {
		return nil, &APIError{
			StatusCode: resp.StatusCode,
			Message:    fmt.Sprintf("failed to decode response: %v", err),
			URL:        url,
			Err:        err,
		}
	}

	// Convert to Resource
	resource := &Resource{
		Type:      parser.ResourceTypeIssue,
		Number:    issue.Number,
		Title:     issue.Title,
		Body:      issue.Body,
		State:     issue.State,
		Author:    issue.User.Login,
		CreatedAt: issue.CreatedAt,
		UpdatedAt: issue.UpdatedAt,
		URL:       issue.HTMLURL,
		Comments:  []Comment{}, // Empty for now, will be fetched separately
	}

	// Extract labels
	for _, label := range issue.Labels {
		resource.Labels = append(resource.Labels, label.Name)
	}

	// Extract milestone
	if issue.Milestone != nil {
		resource.Milestone = &issue.Milestone.Title
	}

	// Extract assignees
	for _, assignee := range issue.Assignees {
		resource.Assignees = append(resource.Assignees, assignee.Login)
	}

	return resource, nil
}

// FetchResource fetches a GitHub resource (Issue/PR/Discussion) based on the ParsedURL.
//
// The enableReactions parameter controls whether to fetch reaction counts for comments.
// If the resource is not found, returns an APIError with IsNotFound() == true.
func (c *Client) FetchResource(ctx context.Context, parsed *parser.ParsedURL, enableReactions bool) (*Resource, error) {
	switch parsed.Type {
	case parser.ResourceTypeIssue:
		return c.GetIssue(ctx, parsed.Owner, parsed.Repo, parsed.Number)
	case parser.ResourceTypePullRequest:
		// TODO: implement PR fetching
		return nil, &APIError{
			StatusCode: 501,
			Message:    "Pull Request fetching not yet implemented",
			URL:       parsed.BaseURL,
			Err:        fmt.Errorf("not implemented"),
		}
	case parser.ResourceTypeDiscussion:
		// TODO: implement Discussion fetching
		return nil, &APIError{
			StatusCode: 501,
			Message:    "Discussion fetching not yet implemented",
			URL:       parsed.BaseURL,
			Err:        fmt.Errorf("not implemented"),
		}
	default:
		return nil, &APIError{
			StatusCode: 400,
			Message:    fmt.Sprintf("unsupported resource type: %s", parsed.Type),
			URL:       parsed.BaseURL,
			Err:        fmt.Errorf("invalid resource type"),
		}
	}
}
