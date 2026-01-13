// Package parser provides GitHub URL parsing and type identification functionality.
package parser

import "fmt"

// ResourceType represents the type of GitHub resource.
type ResourceType int

const (
	ResourceTypeUnknown ResourceType = iota
	ResourceTypeIssue
	ResourceTypePullRequest
	ResourceTypeDiscussion
)

// String returns the string representation of the resource type.
func (t ResourceType) String() string {
	switch t {
	case ResourceTypeIssue:
		return "issue"
	case ResourceTypePullRequest:
		return "pull"
	case ResourceTypeDiscussion:
		return "discussion"
	default:
		return "unknown"
	}
}

// ParsedURL represents a parsed GitHub URL.
type ParsedURL struct {
	BaseURL string       // Original URL
	Owner   string       // Repository owner
	Repo    string       // Repository name
	Type    ResourceType // Resource type
	Number  int          // Issue/PR/Discussion number
}

// InvalidURLError represents an invalid URL format error.
type InvalidURLError struct {
	URL string
	Err error
}

// Error returns the error message.
func (e *InvalidURLError) Error() string {
	return fmt.Sprintf("invalid GitHub URL: %s: %v", e.URL, e.Err)
}

// Unwrap returns the underlying error.
func (e *InvalidURLError) Unwrap() error {
	return e.Err
}