// Package cli provides command line interface functionality.
package cli

import (
	"bytes"
	"errors"
	"fmt"
	"testing"

	"github.com/qihonggang/issue2md/internal/config"
	"github.com/qihonggang/issue2md/internal/github"
)

func TestHandleAPIError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode config.ExitCode
	}{
		{
			name:     "404 not found error",
			err: &github.APIError{
				StatusCode: 404,
				Message:    "Not Found",
				URL:        "https://api.github.com/repos/owner/repo/issues/999",
			},
			wantCode: config.ExitCodeNotFound,
		},
		{
			name: "401 unauthorized error",
			err: &github.APIError{
				StatusCode: 401,
				Message:    "Unauthorized",
				URL:        "https://api.github.com/repos/owner/repo/issues/123",
			},
			wantCode: config.ExitCodeUnauthorized,
		},
		{
			name: "429 rate limited error",
			err: &github.APIError{
				StatusCode: 429,
				Message:    "Rate limited",
				URL:        "https://api.github.com/repos/owner/repo/issues/123",
			},
			wantCode: config.ExitCodeRateLimited,
		},
		{
			name: "500 internal server error",
			err: &github.APIError{
				StatusCode: 500,
				Message:    "Internal Server Error",
				URL:        "https://api.github.com/repos/owner/repo/issues/123",
			},
			wantCode: config.ExitCodeAPIError,
		},
		{
			name: "generic error (not APIError)",
			err: &github.APIError{
				StatusCode: 503,
				Message:    "Service Unavailable",
				URL:        "https://api.github.com/repos/owner/repo/issues/123",
			},
			wantCode: config.ExitCodeAPIError,
		},
		{
			name:     "non-APIError returns APIError exit code",
			err:      errors.New("not an APIError"),
			wantCode: config.ExitCodeAPIError,
		},
		{
			name:     "nil error",
			err:      nil,
			wantCode: config.ExitCodeAPIError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := &App{}
			gotCode := app.handleAPIError(tt.err)
			if gotCode != tt.wantCode {
				t.Errorf("App.handleAPIError() = %v, want %v", gotCode, tt.wantCode)
			}
		})
	}
}

func TestPrintError(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		wantInErr string
	}{
		{
			name:      "simple error",
			err:       errors.New("test error"),
			wantInErr: "test error",
		},
		{
			name:      "error with message",
			err:       fmt.Errorf("failed to fetch: %w", errors.New("network error")),
			wantInErr: "failed to fetch",
		},
		{
			name:      "APIError",
			err: &github.APIError{
				StatusCode: 404,
				Message:    "Not Found",
				URL:        "https://api.github.com/repos/owner/repo/issues/999",
			},
			wantInErr: "GitHub API error (status 404)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stderr := &bytes.Buffer{}
			app := &App{stderr: stderr}
			app.printError(tt.err)

			output := stderr.String()
			if !containsString(output, tt.wantInErr) {
				t.Errorf("printError() output = %q, want to contain %q", output, tt.wantInErr)
			}
			if !containsString(output, "error:") {
				t.Errorf("printError() output = %q, want to contain 'error:' prefix", output)
			}
		})
	}
}

func TestFormatErrorForOutput(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		wantInErr string
	}{
		{
			name:      "simple error",
			err:       errors.New("test error"),
			wantInErr: "test error",
		},
		{
			name:      "error with newline",
			err:       fmt.Errorf("error with newline"),
			wantInErr: "error with newline",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			formatErrorForOutput(buf, tt.err)

			output := buf.String()
			if !containsString(output, tt.wantInErr) {
				t.Errorf("formatErrorForOutput() output = %q, want to contain %q", output, tt.wantInErr)
			}
			if !containsString(output, "error:") {
				t.Errorf("formatErrorForOutput() output = %q, want to contain 'error:' prefix", output)
			}
		})
	}
}
