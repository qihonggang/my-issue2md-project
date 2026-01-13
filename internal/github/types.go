// Package github provides GitHub API interaction functionality.
package github

import (
	"fmt"
	"time"

	"github.com/qihonggang/issue2md/internal/parser"
)

// Comment represents a GitHub comment.
type Comment struct {
	ID        int64            // Comment ID
	Author    string           // Author username
	Body      string           // Comment body (Markdown format)
	CreatedAt time.Time        // Created at
	UpdatedAt time.Time        // Updated at
	Reactions *ReactionCounts  // Reaction counts (optional)
	IsAnswer  bool             // Whether this is an accepted answer (Discussions only)
}

// ReactionCounts represents reaction counts for a comment.
type ReactionCounts struct {
	ThumbsUp   int // 👍
	ThumbsDown int // 👎
	Laugh      int // 😄
	Hooray     int // 🎉
	Confused   int // 😕
	Heart      int // ❤️
	Rocket     int // 🚀
	Eyes       int // 👀
}

// Resource represents complete data for a GitHub resource.
type Resource struct {
	Type      parser.ResourceType // Resource type
	Number    int                  // Number
	Title     string               // Title
	Author    string               // Creator username
	Body      string               // Body content (Markdown format)
	State     string               // State: "open", "closed", "merged", "draft"
	CreatedAt time.Time            // Created at
	UpdatedAt time.Time            // Updated at
	URL       string               // Original URL
	Labels    []string             // Label list
	Milestone *string              // Milestone (optional)
	Assignees []string             // Assignee list
	Comments  []Comment            // Comment list (chronological order)
}

// APIError represents an error returned by the GitHub API.
type APIError struct {
	StatusCode int    // HTTP status code
	Message    string // Error message
	URL        string // Requested URL
	Err        error  // Underlying error
}

// Error returns the error message.
func (e *APIError) Error() string {
	return fmt.Sprintf("GitHub API error (status %d): %s for %s", e.StatusCode, e.Message, e.URL)
}

// Unwrap returns the underlying error.
func (e *APIError) Unwrap() error {
	return e.Err
}

// IsNotFound returns true if the error is a 404 Not Found.
func (e *APIError) IsNotFound() bool {
	return e.StatusCode == 404
}

// IsUnauthorized returns true if the error is a 401 Unauthorized.
func (e *APIError) IsUnauthorized() bool {
	return e.StatusCode == 401
}

// IsRateLimited returns true if the error is a 429 Rate Limited.
func (e *APIError) IsRateLimited() bool {
	return e.StatusCode == 429
}
