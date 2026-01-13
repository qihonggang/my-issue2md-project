// Package converter provides Resource to Markdown conversion functionality.
package converter

import (
	"fmt"
	"strings"

	"github.com/qihonggang/issue2md/internal/github"
)

// generateComments generates the comments section of the Markdown.
func (c *Converter) generateComments(r *github.Resource) string {
	if len(r.Comments) == 0 {
		return ""
	}

	var commentBlocks []string

	for _, comment := range r.Comments {
		// Skip empty comments
		if strings.TrimSpace(comment.Body) == "" {
			continue
		}

		var b strings.Builder
		author := c.formatUser(comment.Author)
		createdAt := c.formatTime(comment.CreatedAt)
		b.WriteString(fmt.Sprintf("### %s - %s\n\n", author, createdAt))
		b.WriteString(comment.Body)
		if !strings.HasSuffix(comment.Body, "\n") {
			b.WriteString("\n")
		}

		// Reactions
		if c.options.EnableReactions && comment.Reactions != nil {
			reactions := c.formatReactions(comment.Reactions)
			if reactions != "" {
				b.WriteString(fmt.Sprintf("\n**Reactions:** %s\n", reactions))
			}
		}

		commentBlocks = append(commentBlocks, b.String())
	}

	if len(commentBlocks) == 0 {
		return ""
	}

	var b strings.Builder
	b.WriteString("\n\n---\n\n")
	b.WriteString("## Comments\n\n")
	for i, block := range commentBlocks {
		b.WriteString(block)
		// Add blank line between comments, but not after the last one
		if i < len(commentBlocks)-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}

// formatReactions formats reaction counts into a Markdown string.
func (c *Converter) formatReactions(r *github.ReactionCounts) string {
	if r == nil {
		return ""
	}

	var parts []string

	if r.ThumbsUp > 0 {
		parts = append(parts, fmt.Sprintf("👍 %d", r.ThumbsUp))
	}
	if r.ThumbsDown > 0 {
		parts = append(parts, fmt.Sprintf("👎 %d", r.ThumbsDown))
	}
	if r.Laugh > 0 {
		parts = append(parts, fmt.Sprintf("😄 %d", r.Laugh))
	}
	if r.Hooray > 0 {
		parts = append(parts, fmt.Sprintf("🎉 %d", r.Hooray))
	}
	if r.Confused > 0 {
		parts = append(parts, fmt.Sprintf("😕 %d", r.Confused))
	}
	if r.Heart > 0 {
		parts = append(parts, fmt.Sprintf("❤️ %d", r.Heart))
	}
	if r.Rocket > 0 {
		parts = append(parts, fmt.Sprintf("🚀 %d", r.Rocket))
	}
	if r.Eyes > 0 {
		parts = append(parts, fmt.Sprintf("👀 %d", r.Eyes))
	}

	return strings.Join(parts, " | ")
}
