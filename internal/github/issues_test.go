// Package github provides tests for GitHub Issues API functionality.
package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/qihonggang/issue2md/internal/parser"
)

func TestGetIssue(t *testing.T) {
	// Create a mock server that returns a sample GitHub Issue response
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request method and path
		if r.Method != http.MethodGet {
			t.Errorf("expected GET request, got %s", r.Method)
		}

		// Check that the path contains the expected API endpoint
		// The actual implementation will use go-github which constructs the URL
		w.Header().Set("Content-Type", "application/json")

		// Return a mock GitHub Issue response
		mockIssue := map[string]interface{}{
			"id":    123456789,
			"number": 123,
			"title":  "Test Issue Title",
			"body":   "This is a test issue body",
			"state":  "open",
			"user": map[string]interface{}{
				"login": "testuser",
			},
			"created_at": "2026-01-14T10:00:00Z",
			"updated_at": "2026-01-14T11:00:00Z",
			"html_url":   "https://github.com/testowner/testrepo/issues/123",
			"labels": []map[string]interface{}{
				{"name": "bug"},
				{"name": "enhancement"},
			},
			"milestone": map[string]interface{}{
				"title": "v1.0.0",
			},
			"assignees": []map[string]interface{}{
				{"login": "assignee1"},
				{"login": "assignee2"},
			},
		}

		json.NewEncoder(w).Encode(mockIssue)
	}))
	defer mockServer.Close()

	// Create a client with a custom HTTP client that points to the mock server
	client := &Client{
		client:  mockServer.Client(),
		token:   "",
		baseURL: mockServer.URL,
	}

	ctx := context.Background()
	resource, err := client.GetIssue(ctx, "testowner", "testrepo", 123)

	if err != nil {
		t.Fatalf("GetIssue() error = %v", err)
	}

	if resource == nil {
		t.Fatal("GetIssue() returned nil resource")
	}

	// Verify the returned resource matches the mock data
	if resource.Type != parser.ResourceTypeIssue {
		t.Errorf("GetIssue().Type = %v, want %v", resource.Type, parser.ResourceTypeIssue)
	}

	if resource.Number != 123 {
		t.Errorf("GetIssue().Number = %v, want %v", resource.Number, 123)
	}

	if resource.Title != "Test Issue Title" {
		t.Errorf("GetIssue().Title = %q, want %q", resource.Title, "Test Issue Title")
	}

	if resource.Author != "testuser" {
		t.Errorf("GetIssue().Author = %q, want %q", resource.Author, "testuser")
	}

	if resource.Body != "This is a test issue body" {
		t.Errorf("GetIssue().Body = %q, want %q", resource.Body, "This is a test issue body")
	}

	if resource.State != "open" {
		t.Errorf("GetIssue().State = %q, want %q", resource.State, "open")
	}

	expectedURL := "https://github.com/testowner/testrepo/issues/123"
	if resource.URL != expectedURL {
		t.Errorf("GetIssue().URL = %q, want %q", resource.URL, expectedURL)
	}

	// Verify labels
	if len(resource.Labels) != 2 {
		t.Errorf("GetIssue().Labels length = %v, want %v", len(resource.Labels), 2)
	} else {
		if resource.Labels[0] != "bug" || resource.Labels[1] != "enhancement" {
			t.Errorf("GetIssue().Labels = %v, want [bug enhancement]", resource.Labels)
		}
	}

	// Verify milestone
	if resource.Milestone == nil {
		t.Error("GetIssue().Milestone is nil, want v1.0.0")
	} else if *resource.Milestone != "v1.0.0" {
		t.Errorf("GetIssue().Milestone = %q, want %q", *resource.Milestone, "v1.0.0")
	}

	// Verify assignees
	if len(resource.Assignees) != 2 {
		t.Errorf("GetIssue().Assignees length = %v, want %v", len(resource.Assignees), 2)
	} else {
		if resource.Assignees[0] != "assignee1" || resource.Assignees[1] != "assignee2" {
			t.Errorf("GetIssue().Assignees = %v, want [assignee1 assignee2]", resource.Assignees)
		}
	}

	// Verify timestamps
	expectedTime, _ := time.Parse(time.RFC3339, "2026-01-14T10:00:00Z")
	if !resource.CreatedAt.Equal(expectedTime) {
		t.Errorf("GetIssue().CreatedAt = %v, want %v", resource.CreatedAt, expectedTime)
	}
}

func TestGetIssue_NotFound(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		mockError := map[string]interface{}{
			"message": "Not Found",
		}
		json.NewEncoder(w).Encode(mockError)
	}))
	defer mockServer.Close()

	client := &Client{
		client:  mockServer.Client(),
		token:   "",
		baseURL: mockServer.URL,
	}

	ctx := context.Background()
	resource, err := client.GetIssue(ctx, "testowner", "testrepo", 999)

	if err == nil {
		t.Error("GetIssue() expected error for 404, got nil")
	}

	if resource != nil {
		t.Error("GetIssue() returned resource on error, expected nil")
	}

	// Verify it's an APIError with IsNotFound() == true
	if apiErr, ok := err.(*APIError); ok {
		if !apiErr.IsNotFound() {
			t.Errorf("Error.IsNotFound() = false, want true")
		}
	} else {
		t.Errorf("Error type = %T, want *APIError", err)
	}
}

func TestGetIssue_ServerError(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		mockError := map[string]interface{}{
			"message": "Internal Server Error",
		}
		json.NewEncoder(w).Encode(mockError)
	}))
	defer mockServer.Close()

	client := &Client{
		client:  mockServer.Client(),
		token:   "",
		baseURL: mockServer.URL,
	}

	ctx := context.Background()
	resource, err := client.GetIssue(ctx, "testowner", "testrepo", 123)

	if err == nil {
		t.Error("GetIssue() expected error for 500, got nil")
	}

	if resource != nil {
		t.Error("GetIssue() returned resource on error, expected nil")
	}
}