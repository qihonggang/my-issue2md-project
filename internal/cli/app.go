// Package cli provides command line interface functionality.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/qihonggang/issue2md/internal/config"
	"github.com/qihonggang/issue2md/internal/converter"
	"github.com/qihonggang/issue2md/internal/github"
	"github.com/qihonggang/issue2md/internal/parser"
)

// App represents the CLI application.
type App struct {
	config *config.Config
	stdout io.Writer
	stderr io.Writer
}

// NewApp creates a new CLI application instance.
func NewApp(cfg *config.Config, stdout, stderr io.Writer) *App {
	return &App{
		config: cfg,
		stdout: stdout,
		stderr: stderr,
	}
}

// Run executes the CLI application workflow.
func (a *App) Run(ctx context.Context) config.ExitCode {
	// 1. Parse URL
	parsed, err := parser.ParseURL(a.config.URL)
	if err != nil {
		a.printError(err)
		return config.ExitCodeInvalidURL
	}

	// 2. Create GitHub client
	client := github.NewClient(a.config.GitHubToken)

	// 3. Fetch resource
	resource, err := client.FetchResource(ctx, parsed, a.config.EnableReactions)
	if err != nil {
		a.printError(err)
		return a.handleAPIError(err)
	}

	// 4. Convert to Markdown
	conv := converter.NewConverter(converter.Options{
		EnableReactions: a.config.EnableReactions,
		EnableUserLinks: a.config.EnableUserLinks,
	})

	markdown, err := conv.Convert(resource)
	if err != nil {
		a.printError(fmt.Errorf("failed to convert to markdown: %w", err))
		return config.ExitCodeAPIError
	}

	// 5. Output result
	if a.config.OutputFile != "" {
		if err := os.WriteFile(a.config.OutputFile, markdown, 0644); err != nil {
			a.printError(fmt.Errorf("failed to write output file: %w", err))
			return config.ExitCodeWriteError
		}
	} else {
		if _, err := a.stdout.Write(markdown); err != nil {
			a.printError(fmt.Errorf("failed to write output: %w", err))
			return config.ExitCodeWriteError
		}
	}

	return config.ExitCodeSuccess
}
