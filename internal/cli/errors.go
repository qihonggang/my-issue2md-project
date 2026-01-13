// Package cli provides command line interface functionality.
package cli

import (
	"fmt"
	"io"

	"github.com/qihonggang/issue2md/internal/config"
	"github.com/qihonggang/issue2md/internal/github"
)

// printError prints a formatted error message to stderr.
func (a *App) printError(err error) {
	fmt.Fprintf(a.stderr, "error: %v\n", err)
}

// handleAPIError converts API errors to their corresponding exit codes.
func (a *App) handleAPIError(err error) config.ExitCode {
	if apiErr, ok := err.(*github.APIError); ok {
		if apiErr.IsNotFound() {
			return config.ExitCodeNotFound
		}
		if apiErr.IsUnauthorized() {
			return config.ExitCodeUnauthorized
		}
		if apiErr.IsRateLimited() {
			return config.ExitCodeRateLimited
		}
	}
	return config.ExitCodeAPIError
}

// formatErrorForOutput formats an error for output to a writer.
// This is a utility function that can be used in tests.
func formatErrorForOutput(w io.Writer, err error) {
	fmt.Fprintf(w, "error: %v\n", err)
}
