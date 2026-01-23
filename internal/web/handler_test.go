// Package web provides HTTP server functionality for issue2md.
package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/qihonggang/issue2md/internal/github"
	"github.com/qihonggang/issue2md/internal/parser"
)

// mockFetcher is a test double for GitHub resource fetching.
type mockFetcher struct {
	resource *github.Resource
	err      error
}

func (m *mockFetcher) FetchResource(ctx context.Context, parsed *parser.ParsedURL, enableReactions bool) (*github.Resource, error) {
	return m.resource, m.err
}

func TestHandler_Health(t *testing.T) {
	t.Parallel()

	h := NewHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	expected := `{"status":"ok"}`
	if got := strings.TrimSpace(rec.Body.String()); got != expected {
		t.Errorf("expected body %q, got %q", expected, got)
	}

	contentType := rec.Header().Get("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		t.Errorf("expected Content-Type to contain application/json, got %q", contentType)
	}
}

func TestHandler_Index(t *testing.T) {
	t.Parallel()

	h := NewHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	body := rec.Body.String()
	requiredElements := []string{
		"<form",
		"url",
		"issue2md",
	}

	for _, elem := range requiredElements {
		if !strings.Contains(body, elem) {
			t.Errorf("expected body to contain %q", elem)
		}
	}

	contentType := rec.Header().Get("Content-Type")
	if !strings.Contains(contentType, "text/html") {
		t.Errorf("expected Content-Type to contain text/html, got %q", contentType)
	}
}

func TestHandler_Convert(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		formData       url.Values
		fetcher        ResourceFetcher
		wantStatusCode int
		wantContains   []string
		wantNotContain []string
	}{
		{
			name:           "empty URL returns 400",
			formData:       url.Values{"url": {""}},
			fetcher:        nil,
			wantStatusCode: http.StatusBadRequest,
			wantContains:   []string{"URL"},
		},
		{
			name:           "invalid URL returns 400",
			formData:       url.Values{"url": {"not-a-github-url"}},
			fetcher:        nil,
			wantStatusCode: http.StatusBadRequest,
			wantContains:   []string{"GitHub"},
		},
		{
			name:     "not found resource returns 404",
			formData: url.Values{"url": {"https://github.com/owner/repo/issues/999999"}},
			fetcher: &mockFetcher{
				resource: nil,
				err: &github.APIError{
					StatusCode: 404,
					Message:    "Not Found",
					URL:        "https://api.github.com/repos/owner/repo/issues/999999",
				},
			},
			wantStatusCode: http.StatusNotFound,
			wantContains:   []string{"找不到"},
		},
		{
			name:     "rate limited returns 429",
			formData: url.Values{"url": {"https://github.com/owner/repo/issues/1"}},
			fetcher: &mockFetcher{
				resource: nil,
				err: &github.APIError{
					StatusCode: 429,
					Message:    "API rate limit exceeded",
					URL:        "https://api.github.com/repos/owner/repo/issues/1",
				},
			},
			wantStatusCode: http.StatusTooManyRequests,
			wantContains:   []string{"频繁"},
		},
		{
			name:     "successful conversion returns 200 with markdown",
			formData: url.Values{"url": {"https://github.com/owner/repo/issues/123"}},
			fetcher: &mockFetcher{
				resource: &github.Resource{
					Type:   parser.ResourceTypeIssue,
					Number: 123,
					Title:  "Test Issue",
					Author: "testuser",
					Body:   "This is a test issue body.",
					State:  "open",
					URL:    "https://github.com/owner/repo/issues/123",
				},
				err: nil,
			},
			wantStatusCode: http.StatusOK,
			wantContains:   []string{"Test Issue", "testuser", "---"},
		},
		{
			name: "conversion with reactions enabled",
			formData: url.Values{
				"url":              {"https://github.com/owner/repo/issues/123"},
				"enable_reactions": {"on"},
			},
			fetcher: &mockFetcher{
				resource: &github.Resource{
					Type:   parser.ResourceTypeIssue,
					Number: 123,
					Title:  "Test Issue with Reactions",
					Author: "testuser",
					Body:   "Test body",
					State:  "open",
					URL:    "https://github.com/owner/repo/issues/123",
				},
				err: nil,
			},
			wantStatusCode: http.StatusOK,
			wantContains:   []string{"Test Issue with Reactions"},
		},
		{
			name: "conversion with user links enabled",
			formData: url.Values{
				"url":               {"https://github.com/owner/repo/issues/123"},
				"enable_user_links": {"on"},
			},
			fetcher: &mockFetcher{
				resource: &github.Resource{
					Type:   parser.ResourceTypeIssue,
					Number: 123,
					Title:  "Test Issue with Links",
					Author: "testuser",
					Body:   "Test body",
					State:  "open",
					URL:    "https://github.com/owner/repo/issues/123",
				},
				err: nil,
			},
			wantStatusCode: http.StatusOK,
			wantContains:   []string{"https://github.com/testuser"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := NewHandler(tt.fetcher)
			req := httptest.NewRequest(http.MethodPost, "/convert", strings.NewReader(tt.formData.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()

			h.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatusCode {
				t.Errorf("expected status %d, got %d", tt.wantStatusCode, rec.Code)
			}

			body := rec.Body.String()
			for _, want := range tt.wantContains {
				if !strings.Contains(body, want) {
					t.Errorf("expected body to contain %q, got %q", want, body)
				}
			}

			for _, notWant := range tt.wantNotContain {
				if strings.Contains(body, notWant) {
					t.Errorf("expected body NOT to contain %q", notWant)
				}
			}
		})
	}
}

func TestHandler_MethodNotAllowed(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{"POST to index", http.MethodPost, "/"},
		{"GET to convert", http.MethodGet, "/convert"},
		{"PUT to health", http.MethodPut, "/health"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := NewHandler(nil)
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			h.ServeHTTP(rec, req)

			// For GET /convert, we redirect to index
			if tt.method == http.MethodGet && tt.path == "/convert" {
				if rec.Code != http.StatusSeeOther && rec.Code != http.StatusMethodNotAllowed {
					t.Errorf("expected redirect or method not allowed for GET /convert, got %d", rec.Code)
				}
				return
			}

			if rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
			}
		})
	}
}

func TestHandler_NotFound(t *testing.T) {
	t.Parallel()

	h := NewHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/nonexistent", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}