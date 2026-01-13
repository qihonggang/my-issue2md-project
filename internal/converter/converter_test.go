// Package converter provides Resource to Markdown conversion functionality.
package converter

import (
	"testing"
	"time"

	"github.com/qihonggang/issue2md/internal/github"
	"github.com/qihonggang/issue2md/internal/parser"
)

func TestNewConverter(t *testing.T) {
	tests := []struct {
		name string
		opts Options
		want string
	}{
		{
			name: "default timezone",
			opts: Options{
				EnableReactions: false,
				EnableUserLinks: false,
				TimeZone:        "",
			},
			want: "UTC",
		},
		{
			name: "explicit timezone",
			opts: Options{
				EnableReactions: false,
				EnableUserLinks: false,
				TimeZone:        "Asia/Shanghai",
			},
			want: "Asia/Shanghai",
		},
		{
			name: "empty timezone defaults to UTC",
			opts: Options{
				EnableReactions: true,
				EnableUserLinks: true,
				TimeZone:        "",
			},
			want: "UTC",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewConverter(tt.opts)
			if c.options.TimeZone != tt.want {
				t.Errorf("NewConverter().options.TimeZone = %q, want %q", c.options.TimeZone, tt.want)
			}
		})
	}
}

func TestConvert(t *testing.T) {
	baseTime := time.Date(2026, 1, 14, 10, 30, 0, 0, time.UTC)

	tests := []struct {
		name string
		res  *github.Resource
		opts Options
		want string
	}{
		{
			name: "complete issue with comments and reactions",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    123,
				Title:     "Fix memory leak in connection pool",
				Author:    "gopher",
				Body:      "This is a bug fix for the memory leak issue.",
				State:     "closed",
				CreatedAt: baseTime,
				UpdatedAt: baseTime,
				URL:       "https://github.com/owner/repo/issues/123",
				Labels:    []string{"bug", "high-priority"},
				Milestone: stringPtr("v1.2.0"),
				Assignees: []string{"user1", "user2"},
				Comments: []github.Comment{
					{
						ID:        1,
						Author:    "commenter1",
						Body:      "Great fix!",
						CreatedAt: baseTime.Add(1 * time.Hour),
						UpdatedAt: baseTime.Add(1 * time.Hour),
						Reactions: &github.ReactionCounts{
							ThumbsUp: 5,
							Heart:    3,
						},
						IsAnswer: false,
					},
					{
						ID:        2,
						Author:    "commenter2",
						Body:      "Thank you for working on this.",
						CreatedAt: baseTime.Add(2 * time.Hour),
						UpdatedAt: baseTime.Add(2 * time.Hour),
						Reactions: &github.ReactionCounts{
							ThumbsUp: 2,
							Hooray:   1,
						},
						IsAnswer: false,
					},
				},
			},
			opts: Options{EnableReactions: true},
			want: `---
title: "Fix memory leak in connection pool"
url: "https://github.com/owner/repo/issues/123"
author: "gopher"
created_at: "2026-01-14T10:30:00Z"
state: "closed"
labels: ["bug", "high-priority"]
milestone: "v1.2.0"
assignees: ["user1", "user2"]
---

# [Closed] Fix memory leak in connection pool

**Metadata:** [bug] [high-priority] | Milestone: v1.2.0 | Assignees: @user1, @user2

**Created by** @gopher **on** 2026-01-14 10:30:00 UTC | **[View Original](https://github.com/owner/repo/issues/123)**

---

## Body

This is a bug fix for the memory leak issue.


---

## Comments

### @commenter1 - 2026-01-14 11:30:00 UTC

Great fix!

**Reactions:** 👍 5 | ❤️ 3

### @commenter2 - 2026-01-14 12:30:00 UTC

Thank you for working on this.

**Reactions:** 👍 2 | 🎉 1
`,
		},
		{
			name: "minimal issue without comments",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    456,
				Title:     "Simple issue",
				Author:    "dev",
				Body:      "Just a simple issue",
				State:     "open",
				CreatedAt: baseTime,
				UpdatedAt: baseTime,
				URL:       "https://github.com/owner/repo/issues/456",
				Labels:    []string{},
				Milestone: nil,
				Assignees: []string{},
				Comments:  []github.Comment{},
			},
			opts: Options{},
			want: `---
title: "Simple issue"
url: "https://github.com/owner/repo/issues/456"
author: "dev"
created_at: "2026-01-14T10:30:00Z"
state: "open"
---

# [Open] Simple issue

**Created by** @dev **on** 2026-01-14 10:30:00 UTC | **[View Original](https://github.com/owner/repo/issues/456)**

---

## Body

Just a simple issue
`,
		},
		{
			name: "PR with user links enabled",
			res: &github.Resource{
				Type:      parser.ResourceTypePullRequest,
				Number:    42,
				Title:     "Implement user authentication",
				Author:    "contributor",
				Body:      "This PR adds OAuth2 authentication.",
				State:     "merged",
				CreatedAt: baseTime,
				UpdatedAt: baseTime,
				URL:       "https://github.com/owner/repo/pull/42",
				Labels:    []string{"enhancement", "security"},
				Milestone: nil,
				Assignees: []string{"maintainer"},
				Comments: []github.Comment{
					{
						ID:        1,
						Author:    "reviewer",
						Body:      "LGTM, thanks!",
						CreatedAt: baseTime.Add(1 * time.Hour),
						UpdatedAt: baseTime.Add(1 * time.Hour),
						Reactions: nil,
						IsAnswer:  false,
					},
				},
			},
			opts: Options{EnableUserLinks: true},
			want: `---
title: "Implement user authentication"
url: "https://github.com/owner/repo/pull/42"
author: "contributor"
created_at: "2026-01-14T10:30:00Z"
state: "merged"
labels: ["enhancement", "security"]
assignees: ["maintainer"]
---

# [Merged] Implement user authentication

**Metadata:** [enhancement] [security] | Assignees: @maintainer

**Created by** [@contributor](https://github.com/contributor) **on** 2026-01-14 10:30:00 UTC | **[View Original](https://github.com/owner/repo/pull/42)**

---

## Body

This PR adds OAuth2 authentication.


---

## Comments

### [@reviewer](https://github.com/reviewer) - 2026-01-14 11:30:00 UTC

LGTM, thanks!
`,
		},
		{
			name: "discussion with answer",
			res: &github.Resource{
				Type:      parser.ResourceTypeDiscussion,
				Number:    789,
				Title:     "Best practices for error handling?",
				Author:    "newbie",
				Body:      "What's the best way to handle errors in Go?",
				State:     "open",
				CreatedAt: baseTime,
				UpdatedAt: baseTime,
				URL:       "https://github.com/community/discussions/789",
				Labels:    []string{"question"},
				Milestone: nil,
				Assignees: []string{},
				Comments: []github.Comment{
					{
						ID:        1,
						Author:    "expert",
						Body:      "Use fmt.Errorf with %w for error wrapping.",
						CreatedAt: baseTime.Add(1 * time.Hour),
						UpdatedAt: baseTime.Add(1 * time.Hour),
						Reactions: &github.ReactionCounts{
							ThumbsUp: 10,
							Heart:    5,
						},
						IsAnswer: true,
					},
				},
			},
			opts: Options{EnableReactions: true},
			want: `---
title: "Best practices for error handling?"
url: "https://github.com/community/discussions/789"
author: "newbie"
created_at: "2026-01-14T10:30:00Z"
state: "open"
labels: ["question"]
---

# [Open] Best practices for error handling?

**Metadata:** [question]

**Created by** @newbie **on** 2026-01-14 10:30:00 UTC | **[View Original](https://github.com/community/discussions/789)**

---

## Body

What's the best way to handle errors in Go?


---

## Comments

### @expert - 2026-01-14 11:30:00 UTC

Use fmt.Errorf with %w for error wrapping.

**Reactions:** 👍 10 | ❤️ 5
`,
		},
		{
			name: "empty body with comments",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    1,
				Title:     "Issue with no description",
				Author:    "user",
				Body:      "",
				State:     "open",
				CreatedAt: baseTime,
				UpdatedAt: baseTime,
				URL:       "https://github.com/owner/repo/issues/1",
				Labels:    []string{},
				Milestone: nil,
				Assignees: []string{},
				Comments: []github.Comment{
					{
						ID:        1,
						Author:    "commenter",
						Body:      "Please add more details",
						CreatedAt: baseTime.Add(1 * time.Hour),
						UpdatedAt: baseTime.Add(1 * time.Hour),
						Reactions: nil,
						IsAnswer:  false,
					},
				},
			},
			opts: Options{},
			want: `---
title: "Issue with no description"
url: "https://github.com/owner/repo/issues/1"
author: "user"
created_at: "2026-01-14T10:30:00Z"
state: "open"
---

# [Open] Issue with no description

**Created by** @user **on** 2026-01-14 10:30:00 UTC | **[View Original](https://github.com/owner/repo/issues/1)**

---

## Body



---

## Comments

### @commenter - 2026-01-14 11:30:00 UTC

Please add more details
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewConverter(tt.opts)
			got, err := c.Convert(tt.res)
			if err != nil {
				t.Fatalf("Convert() error = %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("Convert() =\n%q\nwant:\n%q", string(got), tt.want)
			}
		})
	}
}

func TestConvertIntegration(t *testing.T) {
	// Integration test that verifies the complete conversion flow
	baseTime := time.Date(2026, 1, 14, 10, 30, 0, 0, time.UTC)

	res := &github.Resource{
		Type:      parser.ResourceTypeIssue,
		Number:    123,
		Title:     "Test Issue",
		Author:    "testuser",
		Body:      "This is a test issue with multiple comments.",
		State:     "open",
		CreatedAt: baseTime,
		UpdatedAt: baseTime.Add(2 * time.Hour),
		URL:       "https://github.com/test/repo/issues/123",
		Labels:    []string{"test", "example"},
		Milestone: stringPtr("v1.0"),
		Assignees: []string{"assignee1", "assignee2"},
		Comments: []github.Comment{
			{
				ID:        1,
				Author:    "commenter1",
				Body:      "First comment",
				CreatedAt: baseTime.Add(30 * time.Minute),
				UpdatedAt: baseTime.Add(30 * time.Minute),
				Reactions: &github.ReactionCounts{
					ThumbsUp:   3,
					ThumbsDown: 1,
					Laugh:      2,
					Hooray:     1,
					Confused:   0,
					Heart:      4,
					Rocket:     0,
					Eyes:       1,
				},
				IsAnswer: false,
			},
			{
				ID:        2,
				Author:    "commenter2",
				Body:      "Second comment with a lot more text to test formatting",
				CreatedAt: baseTime.Add(1 * time.Hour),
				UpdatedAt: baseTime.Add(1 * time.Hour),
				Reactions: nil,
				IsAnswer:  false,
			},
		},
	}

	c := NewConverter(Options{
		EnableReactions: true,
		EnableUserLinks: false,
	})

	markdown, err := c.Convert(res)
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}

	// Verify the markdown contains expected sections
	markdownStr := string(markdown)

	// Check frontmatter
	if !contains(markdownStr, "---") {
		t.Error("Convert() should contain frontmatter delimiters")
	}
	if !contains(markdownStr, `title: "Test Issue"`) {
		t.Error("Convert() should contain title in frontmatter")
	}
	if !contains(markdownStr, `labels: ["test", "example"]`) {
		t.Error("Convert() should contain labels in frontmatter")
	}

	// Check body
	if !contains(markdownStr, "# [Open] Test Issue") {
		t.Error("Convert() should contain title with state")
	}
	if !contains(markdownStr, "**Metadata:** [test] [example]") {
		t.Error("Convert() should contain metadata line")
	}
	if !contains(markdownStr, "## Body") {
		t.Error("Convert() should contain body section")
	}

	// Check comments
	if !contains(markdownStr, "## Comments") {
		t.Error("Convert() should contain comments section")
	}
	if !contains(markdownStr, "@commenter1") {
		t.Error("Convert() should contain first commenter")
	}
	if !contains(markdownStr, "@commenter2") {
		t.Error("Convert() should contain second commenter")
	}

	// Check reactions
	if !contains(markdownStr, "**Reactions:**") {
		t.Error("Convert() should contain reactions when enabled")
	}
	if !contains(markdownStr, "👍 3") {
		t.Error("Convert() should contain thumbs up reaction")
	}
	if !contains(markdownStr, "❤️ 4") {
		t.Error("Convert() should contain heart reaction")
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Helper function to create string pointer
func stringPtr(s string) *string {
	return &s
}
