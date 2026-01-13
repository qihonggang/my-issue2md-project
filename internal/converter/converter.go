// Package converter provides Resource to Markdown conversion functionality.
package converter

import (
	"bytes"

	"github.com/qihonggang/issue2md/internal/github"
)

// Options controls Markdown conversion behavior.
type Options struct {
	EnableReactions bool   // Whether to include reactions
	EnableUserLinks bool   // Whether to render usernames as links
	TimeZone        string // Time zone (e.g., "UTC", "Asia/Shanghai"), defaults to UTC
}

// Converter is responsible for converting Resource to Markdown.
type Converter struct {
	options Options
}

// NewConverter creates a new Converter with the given options.
// If opts.TimeZone is empty, it defaults to "UTC".
func NewConverter(opts Options) *Converter {
	if opts.TimeZone == "" {
		opts.TimeZone = "UTC"
	}
	return &Converter{options: opts}
}

// Convert converts a Resource to Markdown format.
// The returned byte slice contains the complete Markdown document.
func (c *Converter) Convert(resource *github.Resource) ([]byte, error) {
	var buf bytes.Buffer

	// 1. Write YAML frontmatter
	buf.WriteString(c.generateFrontmatter(resource))
	buf.WriteString("\n\n")

	// 2. Write body
	buf.WriteString(c.generateBody(resource))

	// 3. Write comments (if any)
	comments := c.generateComments(resource)
	if comments != "" {
		buf.WriteString(comments)
	}

	return buf.Bytes(), nil
}
