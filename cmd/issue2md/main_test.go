// Command line tool to convert GitHub Issues/PRs/Discussions to Markdown
package main

import (
	"context"
	"os"
	"testing"

	"github.com/qihonggang/issue2md/internal/cli"
	"github.com/qihonggang/issue2md/internal/config"
)

func TestMainFunction(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantExit    int
		wantErrIn   string
		setupFunc   func() func()
	}{
		{
			name:      "missing URL argument",
			args:      []string{},
			wantExit:  1,
			wantErrIn: "missing required argument",
		},
		{
			name:      "invalid URL",
			args:      []string{"https://example.com/not-github"},
			wantExit:  1,
			wantErrIn: "invalid GitHub URL",
		},
		{
			name:      "valid URL format (will fail at fetch)",
			args:      []string{"https://github.com/owner/repo/issues/123"},
			wantExit:  2, // NotFound exit code (404 from API)
		},
		{
			name:      "valid URL with output flag",
			args:      []string{"https://github.com/owner/repo/issues/123", "-o", "/tmp/test.md"},
			wantExit:  2, // NotFound exit code (404 from API)
		},
		{
			name:      "valid URL with enable-reactions flag",
			args:      []string{"https://github.com/owner/repo/issues/123", "-enable-reactions"},
			wantExit:  2, // NotFound exit code (404 from API)
		},
		{
			name:      "valid URL with enable-user-links flag",
			args:      []string{"https://github.com/owner/repo/issues/123", "-enable-user-links"},
			wantExit:  2, // NotFound exit code (404 from API)
		},
		{
			name:      "valid URL with all flags",
			args:      []string{
				"https://github.com/owner/repo/issues/123",
				"-enable-reactions",
				"-enable-user-links",
				"-o", "/tmp/test.md",
			},
			wantExit: 2, // NotFound exit code (404 from API)
		},
		{
			name: "valid URL with GitHub token",
			args: []string{"https://github.com/owner/repo/issues/123"},
			setupFunc: func() func() {
				// Set a dummy token
				os.Setenv("GITHUB_TOKEN", "ghp_dummy_token")
				return func() {
					os.Unsetenv("GITHUB_TOKEN")
				}
			},
			wantExit: 3, // Unauthorized exit code (401 from API with bad token)
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			if tt.setupFunc != nil {
				cleanup := tt.setupFunc()
				defer cleanup()
			}

			// Load config
			cfg, err := config.LoadConfig(tt.args)
			if tt.wantErrIn != "" && err != nil {
				// Expected error at config load stage
				if !containsString(err.Error(), tt.wantErrIn) {
					t.Errorf("LoadConfig() error = %v, want to contain %q", err, tt.wantErrIn)
				}
				return
			}
			if err != nil {
				t.Fatalf("LoadConfig() unexpected error = %v", err)
			}

			// Create and run app
			app := cli.NewApp(cfg, os.Stdout, os.Stderr)
			ctx := context.Background()
			exitCode := app.Run(ctx)

			if exitCode != config.ExitCode(tt.wantExit) {
				t.Errorf("main() exitCode = %v, want %v", exitCode, tt.wantExit)
			}
		})
	}
}

func TestE2EValidURLParsing(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		wantPass bool
	}{
		{
			name:     "parse issue URL successfully",
			url:      "https://github.com/owner/repo/issues/123",
			wantPass: true,
		},
		{
			name:     "parse PR URL successfully",
			url:      "https://github.com/owner/repo/pull/456",
			wantPass: true,
		},
		{
			name:     "parse discussion URL successfully",
			url:      "https://github.com/owner/repo/discussions/789",
			wantPass: true,
		},
		{
			name:     "fail to parse invalid URL",
			url:      "https://example.com/not-github",
			wantPass: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := config.LoadConfig([]string{tt.url})
			passed := err == nil

			if tt.wantPass != passed {
				t.Errorf("E2E test URL parsing = %v, want %v (err: %v)", passed, tt.wantPass, err)
			}

			if tt.wantPass && cfg == nil {
				t.Error("E2E test config is nil when expected to pass")
			}
		})
	}
}

// Helper function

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
