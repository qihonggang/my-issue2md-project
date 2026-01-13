// Package converter provides Resource to Markdown conversion functionality.
package converter

import (
	"strings"
	"testing"
	"time"

	"github.com/qihonggang/issue2md/internal/github"
	"github.com/qihonggang/issue2md/internal/parser"
)

func TestGenerateFrontmatter(t *testing.T) {
	tests := []struct {
		name string
		res  *github.Resource
		want string
	}{
		{
			name: "complete resource with all fields",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    123,
				Title:     "Fix memory leak in connection pool",
				Author:    "gopher",
				Body:      "This is a bug fix",
				State:     "closed",
				CreatedAt: time.Date(2026, 1, 14, 10, 30, 0, 0, time.UTC),
				UpdatedAt: time.Date(2026, 1, 14, 11, 0, 0, 0, time.UTC),
				URL:       "https://github.com/owner/repo/issues/123",
				Labels:    []string{"bug", "high-priority"},
				Milestone: stringPtr("v1.2.0"),
				Assignees: []string{"user1", "user2"},
				Comments:  []github.Comment{},
			},
			want: `---
title: "Fix memory leak in connection pool"
url: "https://github.com/owner/repo/issues/123"
author: "gopher"
created_at: "2026-01-14T10:30:00Z"
state: "closed"
labels: ["bug", "high-priority"]
milestone: "v1.2.0"
assignees: ["user1", "user2"]
---`,
		},
		{
			name: "minimal resource with only required fields",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    456,
				Title:     "Simple issue",
				Author:    "dev",
				Body:      "Body text",
				State:     "open",
				CreatedAt: time.Date(2026, 1, 14, 10, 30, 0, 0, time.UTC),
				UpdatedAt: time.Date(2026, 1, 14, 10, 30, 0, 0, time.UTC),
				URL:       "https://github.com/owner/repo/issues/456",
				Labels:    []string{},
				Milestone: nil,
				Assignees: []string{},
				Comments:  []github.Comment{},
			},
			want: `---
title: "Simple issue"
url: "https://github.com/owner/repo/issues/456"
author: "dev"
created_at: "2026-01-14T10:30:00Z"
state: "open"
---`,
		},
		{
			name: "resource with labels but no milestone or assignees",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    789,
				Title:     "Feature request",
				Author:    "contributor",
				Body:      "Please add this feature",
				State:     "open",
				CreatedAt: time.Date(2026, 1, 14, 10, 30, 0, 0, time.UTC),
				UpdatedAt: time.Date(2026, 1, 14, 10, 30, 0, 0, time.UTC),
				URL:       "https://github.com/owner/repo/issues/789",
				Labels:    []string{"enhancement"},
				Milestone: nil,
				Assignees: []string{},
				Comments:  []github.Comment{},
			},
			want: `---
title: "Feature request"
url: "https://github.com/owner/repo/issues/789"
author: "contributor"
created_at: "2026-01-14T10:30:00Z"
state: "open"
labels: ["enhancement"]
---`,
		},
		{
			name: "PR with milestone but no labels or assignees",
			res: &github.Resource{
				Type:      parser.ResourceTypePullRequest,
				Number:    42,
				Title:     "Implement feature",
				Author:    "developer",
				Body:      "Implementation",
				State:     "merged",
				CreatedAt: time.Date(2026, 1, 14, 9, 0, 0, 0, time.UTC),
				UpdatedAt: time.Date(2026, 1, 14, 10, 0, 0, 0, time.UTC),
				URL:       "https://github.com/owner/repo/pull/42",
				Labels:    []string{},
				Milestone: stringPtr("v2.0"),
				Assignees: []string{},
				Comments:  []github.Comment{},
			},
			want: `---
title: "Implement feature"
url: "https://github.com/owner/repo/pull/42"
author: "developer"
created_at: "2026-01-14T09:00:00Z"
state: "merged"
milestone: "v2.0"
---`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewConverter(Options{})
			got := c.generateFrontmatter(tt.res)
			if got != tt.want {
				t.Errorf("generateFrontmatter() =\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestGenerateFrontmatterEdgeCases(t *testing.T) {
	tests := []struct {
		name string
		res  *github.Resource
		want string
	}{
		{
			name: "empty label slice",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    1,
				Title:     "Test",
				Author:    "test",
				Body:      "Test body",
				State:     "open",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				URL:       "https://github.com/owner/repo/issues/1",
				Labels:    []string{},
				Milestone: nil,
				Assignees: []string{},
				Comments:  []github.Comment{},
			},
			want: `---
title: "Test"
url: "https://github.com/owner/repo/issues/1"
author: "test"
created_at: "PLACEHOLDER"
state: "open"
---`,
		},
		{
			name: "nil milestone",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    2,
				Title:     "Test 2",
				Author:    "test2",
				Body:      "Test body 2",
				State:     "closed",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				URL:       "https://github.com/owner/repo/issues/2",
				Labels:    []string{"bug"},
				Milestone: nil,
				Assignees: []string{},
				Comments:  []github.Comment{},
			},
			want: `---
title: "Test 2"
url: "https://github.com/owner/repo/issues/2"
author: "test2"
created_at: "PLACEHOLDER"
state: "closed"
labels: ["bug"]
---`,
		},
		{
			name: "empty assignees slice",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    3,
				Title:     "Test 3",
				Author:    "test3",
				Body:      "Test body 3",
				State:     "open",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				URL:       "https://github.com/owner/repo/issues/3",
				Labels:    []string{},
				Milestone: stringPtr("v1.0"),
				Assignees: []string{},
				Comments:  []github.Comment{},
			},
			want: `---
title: "Test 3"
url: "https://github.com/owner/repo/issues/3"
author: "test3"
created_at: "PLACEHOLDER"
state: "open"
milestone: "v1.0"
---`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewConverter(Options{})
			got := c.generateFrontmatter(tt.res)

			// Replace timestamp for comparison since we used time.Now()
			want := strings.ReplaceAll(tt.want, "PLACEHOLDER", tt.res.CreatedAt.Format(time.RFC3339))

			if got != want {
				t.Errorf("generateFrontmatter() =\n%q\nwant:\n%q", got, want)
			}
		})
	}
}
