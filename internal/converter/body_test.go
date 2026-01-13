// Package converter provides Resource to Markdown conversion functionality.
package converter

import (
	"testing"
	"time"

	"github.com/qihonggang/issue2md/internal/github"
	"github.com/qihonggang/issue2md/internal/parser"
)

func TestGenerateBody(t *testing.T) {
	baseTime := time.Date(2026, 1, 14, 10, 30, 0, 0, time.UTC)

	tests := []struct {
		name string
		res  *github.Resource
		opts Options
		want string
	}{
		{
			name: "complete resource with all metadata",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    123,
				Title:     "Fix memory leak in connection pool",
				Author:    "gopher",
				Body:      "This is a detailed description of the bug.",
				State:     "closed",
				CreatedAt: baseTime,
				UpdatedAt: baseTime,
				URL:       "https://github.com/owner/repo/issues/123",
				Labels:    []string{"bug", "high-priority"},
				Milestone: stringPtr("v1.2.0"),
				Assignees: []string{"user1", "user2"},
				Comments:  []github.Comment{},
			},
			opts: Options{},
			want: `# [Closed] Fix memory leak in connection pool

**Metadata:** [bug] [high-priority] | Milestone: v1.2.0 | Assignees: @user1, @user2

**Created by** @gopher **on** 2026-01-14 10:30:00 UTC | **[View Original](https://github.com/owner/repo/issues/123)**

---

## Body

This is a detailed description of the bug.
`,
		},
		{
			name: "minimal resource with no optional metadata",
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
			want: `# [Open] Simple issue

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
				Title:     "Implement new feature",
				Author:    "contributor",
				Body:      "This PR implements the requested feature.",
				State:     "merged",
				CreatedAt: baseTime,
				UpdatedAt: baseTime,
				URL:       "https://github.com/owner/repo/pull/42",
				Labels:    []string{"enhancement"},
				Milestone: nil,
				Assignees: []string{"maintainer"},
				Comments:  []github.Comment{},
			},
			opts: Options{EnableUserLinks: true},
			want: `# [Merged] Implement new feature

**Metadata:** [enhancement] | Assignees: @maintainer

**Created by** [@contributor](https://github.com/contributor) **on** 2026-01-14 10:30:00 UTC | **[View Original](https://github.com/owner/repo/pull/42)**

---

## Body

This PR implements the requested feature.
`,
		},
		{
			name: "Draft PR",
			res: &github.Resource{
				Type:      parser.ResourceTypePullRequest,
				Number:    789,
				Title:     "WIP: Experimental feature",
				Author:    "developer",
				Body:      "Work in progress",
				State:     "draft",
				CreatedAt: baseTime,
				UpdatedAt: baseTime,
				URL:       "https://github.com/owner/repo/pull/789",
				Labels:    []string{},
				Milestone: nil,
				Assignees: []string{},
				Comments:  []github.Comment{},
			},
			opts: Options{},
			want: `# [Draft] WIP: Experimental feature

**Created by** @developer **on** 2026-01-14 10:30:00 UTC | **[View Original](https://github.com/owner/repo/pull/789)**

---

## Body

Work in progress
`,
		},
		{
			name: "body without trailing newline",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    1,
				Title:     "Test",
				Author:    "test",
				Body:      "Body without newline",
				State:     "open",
				CreatedAt: baseTime,
				UpdatedAt: baseTime,
				URL:       "https://github.com/owner/repo/issues/1",
				Labels:    []string{},
				Milestone: nil,
				Assignees: []string{},
				Comments:  []github.Comment{},
			},
			opts: Options{},
			want: `# [Open] Test

**Created by** @test **on** 2026-01-14 10:30:00 UTC | **[View Original](https://github.com/owner/repo/issues/1)**

---

## Body

Body without newline
`,
		},
		{
			name: "empty body",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    2,
				Title:     "Empty body test",
				Author:    "test",
				Body:      "",
				State:     "open",
				CreatedAt: baseTime,
				UpdatedAt: baseTime,
				URL:       "https://github.com/owner/repo/issues/2",
				Labels:    []string{},
				Milestone: nil,
				Assignees: []string{},
				Comments:  []github.Comment{},
			},
			opts: Options{},
			want: `# [Open] Empty body test

**Created by** @test **on** 2026-01-14 10:30:00 UTC | **[View Original](https://github.com/owner/repo/issues/2)**

---

## Body

`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewConverter(tt.opts)
			got := c.generateBody(tt.res)
			if got != tt.want {
				t.Errorf("generateBody() =\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestStateToIcon(t *testing.T) {
	tests := []struct {
		name  string
		state string
		want  string
	}{
		{
			name:  "open state",
			state: "open",
			want:  "[Open]",
		},
		{
			name:  "closed state",
			state: "closed",
			want:  "[Closed]",
		},
		{
			name:  "merged state",
			state: "merged",
			want:  "[Merged]",
		},
		{
			name:  "draft state",
			state: "draft",
			want:  "[Draft]",
		},
		{
			name:  "unknown state",
			state: "unknown",
			want:  "[unknown]",
		},
		{
			name:  "empty state",
			state: "",
			want:  "[]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stateToIcon(tt.state)
			if got != tt.want {
				t.Errorf("stateToIcon(%q) = %q, want %q", tt.state, got, tt.want)
			}
		})
	}
}

func TestFormatUser(t *testing.T) {
	tests := []struct {
		name     string
		username string
		opts     Options
		want     string
	}{
		{
			name:     "without user links",
			username: "gopher",
			opts:     Options{EnableUserLinks: false},
			want:     "@gopher",
		},
		{
			name:     "with user links",
			username: "gopher",
			opts:     Options{EnableUserLinks: true},
			want:     "[@gopher](https://github.com/gopher)",
		},
		{
			name:     "username with dash",
			username: "user-name",
			opts:     Options{EnableUserLinks: true},
			want:     "[@user-name](https://github.com/user-name)",
		},
		{
			name:     "username with numbers",
			username: "user123",
			opts:     Options{EnableUserLinks: false},
			want:     "@user123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewConverter(tt.opts)
			got := c.formatUser(tt.username)
			if got != tt.want {
				t.Errorf("formatUser(%q) = %q, want %q", tt.username, got, tt.want)
			}
		})
	}
}

func TestFormatTime(t *testing.T) {
	tests := []struct {
		name string
		time time.Time
		want string
	}{
		{
			name: "UTC time",
			time: time.Date(2026, 1, 14, 10, 30, 0, 0, time.UTC),
			want: "2026-01-14 10:30:00 UTC",
		},
		{
			name: "different time zone (should convert to UTC)",
			time: time.Date(2026, 1, 14, 18, 30, 0, 0, time.FixedZone("CST", 8*3600)),
			want: "2026-01-14 10:30:00 UTC",
		},
		{
			name: "midnight UTC",
			time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			want: "2026-01-01 00:00:00 UTC",
		},
		{
			name: "end of year",
			time: time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC),
			want: "2026-12-31 23:59:59 UTC",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewConverter(Options{})
			got := c.formatTime(tt.time)
			if got != tt.want {
				t.Errorf("formatTime(%v) = %q, want %q", tt.time, got, tt.want)
			}
		})
	}
}
