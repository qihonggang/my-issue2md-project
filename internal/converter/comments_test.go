// Package converter provides Resource to Markdown conversion functionality.
package converter

import (
	"strings"
	"testing"
	"time"

	"github.com/qihonggang/issue2md/internal/github"
	"github.com/qihonggang/issue2md/internal/parser"
)

func TestGenerateComments(t *testing.T) {
	baseTime := time.Date(2026, 1, 14, 10, 30, 0, 0, time.UTC)

	tests := []struct {
		name string
		res  *github.Resource
		opts Options
		want string
	}{
		{
			name: "multiple comments without reactions",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    123,
				Title:     "Test issue",
				Author:    "author",
				Body:      "Body",
				State:     "open",
				CreatedAt: baseTime,
				UpdatedAt: baseTime,
				URL:       "https://github.com/owner/repo/issues/123",
				Labels:    []string{},
				Milestone: nil,
				Assignees: []string{},
				Comments: []github.Comment{
					{
						ID:        1,
						Author:    "commenter1",
						Body:      "First comment",
						CreatedAt: baseTime.Add(1 * time.Hour),
						UpdatedAt: baseTime.Add(1 * time.Hour),
						Reactions: nil,
						IsAnswer:  false,
					},
					{
						ID:        2,
						Author:    "commenter2",
						Body:      "Second comment",
						CreatedAt: baseTime.Add(2 * time.Hour),
						UpdatedAt: baseTime.Add(2 * time.Hour),
						Reactions: nil,
						IsAnswer:  false,
					},
				},
			},
			opts: Options{EnableReactions: false},
			want: `

---

## Comments

### @commenter1 - 2026-01-14 11:30:00 UTC

First comment

### @commenter2 - 2026-01-14 12:30:00 UTC

Second comment
`,
		},
		{
			name: "comments with reactions enabled",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    456,
				Title:     "Test issue",
				Author:    "author",
				Body:      "Body",
				State:     "open",
				CreatedAt: baseTime,
				UpdatedAt: baseTime,
				URL:       "https://github.com/owner/repo/issues/456",
				Labels:    []string{},
				Milestone: nil,
				Assignees: []string{},
				Comments: []github.Comment{
					{
						ID:        1,
						Author:    "commenter1",
						Body:      "Great work!",
						CreatedAt: baseTime.Add(1 * time.Hour),
						UpdatedAt: baseTime.Add(1 * time.Hour),
						Reactions: &github.ReactionCounts{
							ThumbsUp: 5,
							Heart:    3,
							Rocket:   1,
						},
						IsAnswer: false,
					},
				},
			},
			opts: Options{EnableReactions: true},
			want: `

---

## Comments

### @commenter1 - 2026-01-14 11:30:00 UTC

Great work!

**Reactions:** 👍 5 | ❤️ 3 | 🚀 1
`,
		},
		{
			name: "comments with user links enabled",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    789,
				Title:     "Test issue",
				Author:    "author",
				Body:      "Body",
				State:     "open",
				CreatedAt: baseTime,
				UpdatedAt: baseTime,
				URL:       "https://github.com/owner/repo/issues/789",
				Labels:    []string{},
				Milestone: nil,
				Assignees: []string{},
				Comments: []github.Comment{
					{
						ID:        1,
						Author:    "user1",
						Body:      "Comment with user link",
						CreatedAt: baseTime.Add(1 * time.Hour),
						UpdatedAt: baseTime.Add(1 * time.Hour),
						Reactions: nil,
						IsAnswer:  false,
					},
				},
			},
			opts: Options{EnableUserLinks: true},
			want: `

---

## Comments

### [@user1](https://github.com/user1) - 2026-01-14 11:30:00 UTC

Comment with user link
`,
		},
		{
			name: "no comments",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    1,
				Title:     "Test issue",
				Author:    "author",
				Body:      "Body",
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
			want: "",
		},
		{
			name: "comments with empty bodies should be skipped",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    2,
				Title:     "Test issue",
				Author:    "author",
				Body:      "Body",
				State:     "open",
				CreatedAt: baseTime,
				UpdatedAt: baseTime,
				URL:       "https://github.com/owner/repo/issues/2",
				Labels:    []string{},
				Milestone: nil,
				Assignees: []string{},
				Comments: []github.Comment{
					{
						ID:        1,
						Author:    "commenter1",
						Body:      "Valid comment",
						CreatedAt: baseTime.Add(1 * time.Hour),
						UpdatedAt: baseTime.Add(1 * time.Hour),
						Reactions: nil,
						IsAnswer:  false,
					},
					{
						ID:        2,
						Author:    "commenter2",
						Body:      "",
						CreatedAt: baseTime.Add(2 * time.Hour),
						UpdatedAt: baseTime.Add(2 * time.Hour),
						Reactions: nil,
						IsAnswer:  false,
					},
					{
						ID:        3,
						Author:    "commenter3",
						Body:      "   ",
						CreatedAt: baseTime.Add(3 * time.Hour),
						UpdatedAt: baseTime.Add(3 * time.Hour),
						Reactions: nil,
						IsAnswer:  false,
					},
					{
						ID:        4,
						Author:    "commenter4",
						Body:      "Another valid comment",
						CreatedAt: baseTime.Add(4 * time.Hour),
						UpdatedAt: baseTime.Add(4 * time.Hour),
						Reactions: nil,
						IsAnswer:  false,
					},
				},
			},
			opts: Options{},
			want: `

---

## Comments

### @commenter1 - 2026-01-14 11:30:00 UTC

Valid comment

### @commenter4 - 2026-01-14 14:30:00 UTC

Another valid comment
`,
		},
		{
			name: "comment without trailing newline",
			res: &github.Resource{
				Type:      parser.ResourceTypeIssue,
				Number:    3,
				Title:     "Test issue",
				Author:    "author",
				Body:      "Body",
				State:     "open",
				CreatedAt: baseTime,
				UpdatedAt: baseTime,
				URL:       "https://github.com/owner/repo/issues/3",
				Labels:    []string{},
				Milestone: nil,
				Assignees: []string{},
				Comments: []github.Comment{
					{
						ID:        1,
						Author:    "commenter1",
						Body:      "Comment without newline",
						CreatedAt: baseTime.Add(1 * time.Hour),
						UpdatedAt: baseTime.Add(1 * time.Hour),
						Reactions: nil,
						IsAnswer:  false,
					},
				},
			},
			opts: Options{},
			want: `

---

## Comments

### @commenter1 - 2026-01-14 11:30:00 UTC

Comment without newline
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewConverter(tt.opts)
			got := c.generateComments(tt.res)
			if got != tt.want {
				t.Errorf("generateComments() =\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestFormatReactions(t *testing.T) {
	tests := []struct {
		name string
		r    *github.ReactionCounts
		want string
	}{
		{
			name: "all reactions present",
			r: &github.ReactionCounts{
				ThumbsUp:   10,
				ThumbsDown: 2,
				Laugh:      5,
				Hooray:     3,
				Confused:   1,
				Heart:      8,
				Rocket:     4,
				Eyes:       6,
			},
			want: "👍 10 | 👎 2 | 😄 5 | 🎉 3 | 😕 1 | ❤️ 8 | 🚀 4 | 👀 6",
		},
		{
			name: "only some reactions",
			r: &github.ReactionCounts{
				ThumbsUp: 5,
				Heart:    3,
			},
			want: "👍 5 | ❤️ 3",
		},
		{
			name: "single reaction type",
			r: &github.ReactionCounts{
				ThumbsUp: 1,
			},
			want: "👍 1",
		},
		{
			name: "no reactions",
			r: &github.ReactionCounts{
				ThumbsUp:   0,
				ThumbsDown: 0,
				Laugh:      0,
				Hooray:     0,
				Confused:   0,
				Heart:      0,
				Rocket:     0,
				Eyes:       0,
			},
			want: "",
		},
		{
			name: "nil reactions",
			r:    nil,
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewConverter(Options{})
			got := c.formatReactions(tt.r)
			if got != tt.want {
				t.Errorf("formatReactions() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGenerateCommentsWithReactionsDisabled(t *testing.T) {
	baseTime := time.Date(2026, 1, 14, 10, 30, 0, 0, time.UTC)

	res := &github.Resource{
		Type:      parser.ResourceTypeIssue,
		Number:    123,
		Title:     "Test issue",
		Author:    "author",
		Body:      "Body",
		State:     "open",
		CreatedAt: baseTime,
		UpdatedAt: baseTime,
		URL:       "https://github.com/owner/repo/issues/123",
		Labels:    []string{},
		Milestone: nil,
		Assignees: []string{},
		Comments: []github.Comment{
			{
				ID:        1,
				Author:    "commenter1",
				Body:      "Comment with reactions",
				CreatedAt: baseTime.Add(1 * time.Hour),
				UpdatedAt: baseTime.Add(1 * time.Hour),
				Reactions: &github.ReactionCounts{
					ThumbsUp: 5,
					Heart:    3,
				},
				IsAnswer: false,
			},
		},
	}

	c := NewConverter(Options{EnableReactions: false})
	got := c.generateComments(res)

	// Should not include reactions
	if strings.Contains(got, "Reactions:") {
		t.Error("generateComments() should not include reactions when EnableReactions is false")
	}
}
