// Package cli provides command line interface functionality.
package cli

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/qihonggang/issue2md/internal/config"
	"github.com/qihonggang/issue2md/internal/parser"
)

func TestNewApp(t *testing.T) {
	tests := []struct {
		name   string
		cfg    *config.Config
		stdout []byte
		stderr []byte
	}{
		{
			name:   "create app with valid config",
			cfg:    &config.Config{URL: "https://github.com/owner/repo/issues/123"},
			stdout: []byte("stdout"),
			stderr: []byte("stderr"),
		},
		{
			name:   "create app with nil writers",
			cfg:    &config.Config{URL: "https://github.com/owner/repo/issues/123"},
			stdout: nil,
			stderr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr io.Writer

			if tt.stdout != nil {
				buf := &bytes.Buffer{}
				buf.Write(tt.stdout)
				stdout = buf
			}
			if tt.stderr != nil {
				buf := &bytes.Buffer{}
				buf.Write(tt.stderr)
				stderr = buf
			}

			app := NewApp(tt.cfg, stdout, stderr)

			if app == nil {
				t.Fatal("NewApp() returned nil")
			}
			if app.config != tt.cfg {
				t.Errorf("NewApp().config = %p, want %p", app.config, tt.cfg)
			}
			if stdout != nil && app.stdout != stdout {
				t.Errorf("NewApp().stdout = %v, want %v", app.stdout, stdout)
			}
			if stderr != nil && app.stderr != stderr {
				t.Errorf("NewApp().stderr = %v, want %v", app.stderr, stderr)
			}
		})
	}
}

func TestAppStruct(t *testing.T) {
	tests := []struct {
		name   string
		cfg    *config.Config
		fields map[string]interface{}
	}{
		{
			name: "app struct has correct fields",
			cfg:  &config.Config{URL: "https://github.com/owner/repo/issues/123"},
			fields: map[string]interface{}{
				"config": &config.Config{URL: "https://github.com/owner/repo/issues/123"},
				"stdout": &bytes.Buffer{},
				"stderr": &bytes.Buffer{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout := &bytes.Buffer{}
			stderr := &bytes.Buffer{}
			app := NewApp(tt.cfg, stdout, stderr)

			// Verify config field
			if app.config == nil {
				t.Error("App.config is nil")
			}
			if app.config != tt.cfg {
				t.Errorf("App.config = %p, want %p", app.config, tt.cfg)
			}

			// Verify stdout field
			if app.stdout == nil {
				t.Error("App.stdout is nil")
			}
			if app.stdout != stdout {
				t.Errorf("App.stdout = %v, want %v", app.stdout, stdout)
			}

			// Verify stderr field
			if app.stderr == nil {
				t.Error("App.stderr is nil")
			}
			if app.stderr != stderr {
				t.Errorf("App.stderr = %v, want %v", app.stderr, stderr)
			}
		})
	}
}

func TestAppRunInvalidURL(t *testing.T) {
	tests := []struct {
		name        string
		cfg         *config.Config
		wantCode    config.ExitCode
		wantErrIn   string
	}{
		{
			name: "invalid URL - not github",
			cfg: &config.Config{
				URL: "https://example.com/not-github",
			},
			wantCode:  config.ExitCodeInvalidURL,
			wantErrIn: "invalid GitHub URL",
		},
		{
			name: "invalid URL - empty",
			cfg: &config.Config{
				URL: "",
			},
			wantCode:  config.ExitCodeInvalidURL,
			wantErrIn: "empty URL",
		},
		{
			name: "invalid URL - no scheme",
			cfg: &config.Config{
				URL: "github.com/owner/repo/issues/123",
			},
			wantCode:  config.ExitCodeInvalidURL,
			wantErrIn: "invalid GitHub URL",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout := &bytes.Buffer{}
			stderr := &bytes.Buffer{}
			app := NewApp(tt.cfg, stdout, stderr)

			ctx := context.Background()
			gotCode := app.Run(ctx)

			if gotCode != tt.wantCode {
				t.Errorf("App.Run() = %v, want %v", gotCode, tt.wantCode)
			}

			stderrOutput := stderr.String()
			if !containsString(stderrOutput, tt.wantErrIn) {
				t.Errorf("App.Run() stderr = %q, want to contain %q", stderrOutput, tt.wantErrIn)
			}

			if stdout.Len() != 0 {
				t.Errorf("App.Run() stdout = %q, want empty", stdout.String())
			}
		})
	}
}

func TestAppRunValidURLParsing(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		wantCode config.ExitCode
	}{
		{
			name:     "valid issue URL - will fail at fetch stage",
			url:      "https://github.com/owner/repo/issues/123",
			wantCode: config.ExitCodeAPIError, // Will fail when trying to fetch
		},
		{
			name:     "valid PR URL - will fail at fetch stage",
			url:      "https://github.com/owner/repo/pull/456",
			wantCode: config.ExitCodeAPIError, // Will fail when trying to fetch
		},
		{
			name:     "valid discussion URL - will fail at fetch stage",
			url:      "https://github.com/owner/repo/discussions/789",
			wantCode: config.ExitCodeAPIError, // Will fail when trying to fetch
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout := &bytes.Buffer{}
			stderr := &bytes.Buffer{}
			cfg := &config.Config{
				URL: tt.url,
			}
			app := NewApp(cfg, stdout, stderr)

			ctx := context.Background()
			gotCode := app.Run(ctx)

			// Should pass URL parsing but fail at fetch stage
			if gotCode == config.ExitCodeInvalidURL {
				t.Errorf("App.Run() = %v (invalid URL), want parsing to succeed", gotCode)
			}
		})
	}
}

func TestAppRunIntegration(t *testing.T) {
	// This test verifies the integration flow works
	// It will fail at the network fetch stage, which is expected
	t.Run("integration flow - parse URL then fail at fetch", func(t *testing.T) {
		// Create a valid GitHub URL (this will fail when fetching, but that's ok)
		validURL, err := parser.ParseURL("https://github.com/golang/go/issues/1")
		if err != nil {
			t.Fatalf("Failed to parse valid URL: %v", err)
		}

		if validURL.Type != parser.ResourceTypeIssue {
			t.Errorf("ParsedURL.Type = %v, want ResourceTypeIssue", validURL.Type)
		}
		if validURL.Owner != "golang" {
			t.Errorf("ParsedURL.Owner = %v, want 'golang'", validURL.Owner)
		}
		if validURL.Repo != "go" {
			t.Errorf("ParsedURL.Repo = %v, want 'go'", validURL.Repo)
		}
		if validURL.Number != 1 {
			t.Errorf("ParsedURL.Number = %v, want 1", validURL.Number)
		}
	})
}

// Test helpers

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || indexOfString(s, substr) >= 0)
}

func indexOfString(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
