// Package converter provides Resource to Markdown conversion functionality.
package converter

import (
	"fmt"
	"strings"
	"time"

	"github.com/qihonggang/issue2md/internal/github"
)

// generateBody generates the main body section of the Markdown.
func (c *Converter) generateBody(r *github.Resource) string {
	var b strings.Builder

	// Title line with state icon
	stateIcon := stateToIcon(r.State)
	b.WriteString(fmt.Sprintf("# %s %s\n\n", stateIcon, r.Title))

	// Metadata line
	var metadata []string
	if len(r.Labels) > 0 {
		var labels []string
		for _, label := range r.Labels {
			labels = append(labels, fmt.Sprintf("[%s]", label))
		}
		metadata = append(metadata, strings.Join(labels, " "))
	}
	if r.Milestone != nil {
		metadata = append(metadata, fmt.Sprintf("Milestone: %s", *r.Milestone))
	}
	if len(r.Assignees) > 0 {
		assignees := make([]string, len(r.Assignees))
		for i, a := range r.Assignees {
			assignees[i] = "@" + a
		}
		metadata = append(metadata, fmt.Sprintf("Assignees: %s", strings.Join(assignees, ", ")))
	}

	if len(metadata) > 0 {
		b.WriteString(fmt.Sprintf("**Metadata:** %s\n\n", strings.Join(metadata, " | ")))
	}

	// Creation info line
	author := c.formatUser(r.Author)
	createdAt := c.formatTime(r.CreatedAt)
	b.WriteString(fmt.Sprintf("**Created by** %s **on** %s | **[View Original](%s)**\n\n",
		author, createdAt, r.URL))

	b.WriteString("---\n\n")
	b.WriteString("## Body\n\n")
	b.WriteString(r.Body)
	if r.Body != "" && !strings.HasSuffix(r.Body, "\n") {
		b.WriteString("\n")
	}

	return b.String()
}

// stateToIcon converts a state string to an icon/badge.
func stateToIcon(state string) string {
	switch state {
	case "open":
		return "[Open]"
	case "closed":
		return "[Closed]"
	case "merged":
		return "[Merged]"
	case "draft":
		return "[Draft]"
	default:
		return fmt.Sprintf("[%s]", state)
	}
}

// formatUser formats a username according to the converter options.
func (c *Converter) formatUser(username string) string {
	if c.options.EnableUserLinks {
		return fmt.Sprintf("[@%s](https://github.com/%s)", username, username)
	}
	return "@" + username
}

// formatTime formats a timestamp according to the converter options.
func (c *Converter) formatTime(t time.Time) string {
	// Always use UTC for consistency
	return t.UTC().Format("2006-01-02 15:04:05 UTC")
}
