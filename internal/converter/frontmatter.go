// Package converter provides Resource to Markdown conversion functionality.
package converter

import (
	"fmt"
	"strings"
	"time"

	"github.com/qihonggang/issue2md/internal/github"
)

// generateFrontmatter generates YAML frontmatter for the resource.
func (c *Converter) generateFrontmatter(r *github.Resource) string {
	var b strings.Builder

	b.WriteString("---\n")
	b.WriteString(fmt.Sprintf("title: %q\n", r.Title))
	b.WriteString(fmt.Sprintf("url: %q\n", r.URL))
	b.WriteString(fmt.Sprintf("author: %q\n", r.Author))
	b.WriteString(fmt.Sprintf("created_at: %q\n", r.CreatedAt.Format(time.RFC3339)))
	b.WriteString(fmt.Sprintf("state: %q\n", r.State))

	// Labels (optional)
	if len(r.Labels) > 0 {
		b.WriteString("labels: [")
		for i, label := range r.Labels {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(fmt.Sprintf("%q", label))
		}
		b.WriteString("]\n")
	}

	// Milestone (optional)
	if r.Milestone != nil {
		b.WriteString(fmt.Sprintf("milestone: %q\n", *r.Milestone))
	}

	// Assignees (optional)
	if len(r.Assignees) > 0 {
		b.WriteString("assignees: [")
		for i, assignee := range r.Assignees {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(fmt.Sprintf("%q", assignee))
		}
		b.WriteString("]\n")
	}

	b.WriteString("---")
	return b.String()
}
