// Package parser provides GitHub URL parsing functionality.
package parser

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// pathResult represents the result of parsing a URL path.
type pathResult struct {
	segments []string
	valid    bool
}

// ParseURL parses a GitHub URL and returns a ParsedURL.
//
// Supported URL formats:
//   - https://github.com/owner/repo/issues/123
//   - https://github.com/owner/repo/pull/456
//   - https://github.com/owner/repo/discussions/789
//
// If the URL format is invalid or not a GitHub URL, returns *InvalidURLError.
func ParseURL(urlStr string) (*ParsedURL, error) {
	parsed, err := splitAndValidatePath(urlStr)
	if err != nil {
		return nil, err
	}

	// Handle special case: owner/discussions/number format (e.g., community/discussions/1234)
	if len(parsed.segments) == 3 && parsed.segments[1] == "discussions" {
		return parseDiscussionURL(urlStr, parsed.segments)
	}

	// Standard format: owner/repo/type/number
	if len(parsed.segments) < 4 {
		return nil, &InvalidURLError{
			URL: urlStr,
			Err: fmt.Errorf("invalid path format: expected owner/repo/type/number, got %d segments", len(parsed.segments)),
		}
	}

	return parseStandardURL(urlStr, parsed.segments)
}

// splitAndValidatePath parses the URL and validates it's a GitHub URL.
func splitAndValidatePath(urlStr string) (*pathResult, error) {
	if urlStr == "" {
		return nil, &InvalidURLError{URL: urlStr, Err: fmt.Errorf("empty URL")}
	}

	parsed, err := url.Parse(urlStr)
	if err != nil {
		return nil, &InvalidURLError{URL: urlStr, Err: fmt.Errorf("failed to parse URL: %w", err)}
	}

	if !strings.HasSuffix(parsed.Host, "github.com") {
		return nil, &InvalidURLError{URL: urlStr, Err: fmt.Errorf("not a GitHub URL: host %q", parsed.Host)}
	}

	path := strings.Trim(parsed.Path, "/")
	segments := strings.Split(path, "/")

	return &pathResult{segments: segments, valid: true}, nil
}

// parseDiscussionURL handles the special owner/discussions/number format.
func parseDiscussionURL(urlStr string, segments []string) (*ParsedURL, error) {
	number, err := strconv.Atoi(segments[2])
	if err != nil {
		return nil, &InvalidURLError{URL: urlStr, Err: fmt.Errorf("invalid discussion number: %w", err)}
	}

	return &ParsedURL{
		BaseURL: urlStr,
		Owner:   segments[0],
		Repo:    segments[1],
		Type:    ResourceTypeDiscussion,
		Number:  number,
	}, nil
}

// parseStandardURL handles the standard owner/repo/type/number format.
func parseStandardURL(urlStr string, segments []string) (*ParsedURL, error) {
	owner := segments[0]
	repo := segments[1]
	resourceType := segments[2]
	numberStr := segments[3]

	rt, err := parseResourceType(resourceType)
	if err != nil {
		return nil, &InvalidURLError{URL: urlStr, Err: err}
	}

	number, err := strconv.Atoi(numberStr)
	if err != nil {
		return nil, &InvalidURLError{URL: urlStr, Err: fmt.Errorf("invalid number: %w", err)}
	}

	return &ParsedURL{
		BaseURL: urlStr,
		Owner:   owner,
		Repo:    repo,
		Type:    rt,
		Number:  number,
	}, nil
}

// parseResourceType converts a resource type string to ResourceType enum.
func parseResourceType(typeStr string) (ResourceType, error) {
	switch typeStr {
	case "issues":
		return ResourceTypeIssue, nil
	case "pull", "pulls":
		return ResourceTypePullRequest, nil
	case "discussions":
		return ResourceTypeDiscussion, nil
	default:
		return ResourceTypeUnknown, fmt.Errorf("unsupported resource type: %s", typeStr)
	}
}

// IsValidGitHubURL checks if the given string is a valid GitHub URL.
func IsValidGitHubURL(urlStr string) bool {
	_, err := ParseURL(urlStr)
	return err == nil
}

// BuildAPIURL builds the GitHub API endpoint URL from a ParsedURL.
// Returns format: https://api.github.com/repos/owner/repo/issues/123
func BuildAPIURL(parsed *ParsedURL) string {
	apiPath := apiPathForResourceType(parsed.Type)
	return fmt.Sprintf("https://api.github.com/repos/%s/%s/%s/%d",
		parsed.Owner, parsed.Repo, apiPath, parsed.Number)
}

// apiPathForResourceType returns the API path for a given resource type.
func apiPathForResourceType(t ResourceType) string {
	switch t {
	case ResourceTypeIssue:
		return "issues"
	case ResourceTypePullRequest:
		return "pulls"
	case ResourceTypeDiscussion:
		return "discussions"
	default:
		return ""
	}
}
