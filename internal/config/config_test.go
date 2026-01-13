// Package config provides configuration management functionality.
package config

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		envToken    string
		want        *Config
		wantErr     bool
		errContains string
	}{
		{
			name: "valid URL only",
			args: []string{"https://github.com/owner/repo/issues/123"},
			want: &Config{
				URL:             "https://github.com/owner/repo/issues/123",
				GitHubToken:     "",
				OutputFile:      "",
				EnableReactions: false,
				EnableUserLinks: false,
			},
			wantErr: false,
		},
		{
			name: "valid URL with output flag",
			args: []string{"-o", "output.md", "https://github.com/owner/repo/issues/123"},
			want: &Config{
				URL:             "https://github.com/owner/repo/issues/123",
				GitHubToken:     "",
				OutputFile:      "output.md",
				EnableReactions: false,
				EnableUserLinks: false,
			},
			wantErr: false,
		},
		{
			name: "valid URL with output flag long form",
			args: []string{"-output", "output.md", "https://github.com/owner/repo/issues/123"},
			want: &Config{
				URL:             "https://github.com/owner/repo/issues/123",
				GitHubToken:     "",
				OutputFile:      "output.md",
				EnableReactions: false,
				EnableUserLinks: false,
			},
			wantErr: false,
		},
		{
			name: "valid URL with enable-reactions flag",
			args: []string{"-enable-reactions", "https://github.com/owner/repo/issues/123"},
			want: &Config{
				URL:             "https://github.com/owner/repo/issues/123",
				GitHubToken:     "",
				OutputFile:      "",
				EnableReactions: true,
				EnableUserLinks: false,
			},
			wantErr: false,
		},
		{
			name: "valid URL with enable-user-links flag",
			args: []string{"-enable-user-links", "https://github.com/owner/repo/issues/123"},
			want: &Config{
				URL:             "https://github.com/owner/repo/issues/123",
				GitHubToken:     "",
				OutputFile:      "",
				EnableReactions: false,
				EnableUserLinks: true,
			},
			wantErr: false,
		},
		{
			name: "valid URL with all flags",
			args: []string{
				"-enable-reactions",
				"-enable-user-links",
				"-o", "output.md",
				"https://github.com/owner/repo/issues/123",
			},
			want: &Config{
				URL:             "https://github.com/owner/repo/issues/123",
				GitHubToken:     "",
				OutputFile:      "output.md",
				EnableReactions: true,
				EnableUserLinks: true,
			},
			wantErr: false,
		},
		{
			name: "valid URL with positional output file",
			args: []string{"https://github.com/owner/repo/issues/123", "output.md"},
			want: &Config{
				URL:             "https://github.com/owner/repo/issues/123",
				GitHubToken:     "",
				OutputFile:      "output.md",
				EnableReactions: false,
				EnableUserLinks: false,
			},
			wantErr: false,
		},
		{
			name:        "missing URL argument",
			args:        []string{},
			want:        nil,
			wantErr:     true,
			errContains: "missing required argument",
		},
		{
			name:        "invalid flag",
			args:        []string{"-invalid-flag"},
			want:        nil,
			wantErr:     true,
			errContains: "flag provided but not defined",
		},
		{
			name: "valid URL with GitHub token from env",
			args: []string{"https://github.com/owner/repo/issues/123"},
			envToken: "ghp_test_token",
			want: &Config{
				URL:             "https://github.com/owner/repo/issues/123",
				GitHubToken:     "ghp_test_token",
				OutputFile:      "",
				EnableReactions: false,
				EnableUserLinks: false,
			},
			wantErr: false,
		},
		{
			name:        "output file specified both as flag and positional",
			args:        []string{"-o", "flag.md", "https://github.com/owner/repo/issues/123", "positional.md"},
			want:        nil,
			wantErr:     true,
			errContains: "output file specified both as flag and positional argument",
		},
		{
			name:        "invalid URL - not github",
			args:        []string{"https://example.com/not-github"},
			want:        nil,
			wantErr:     true,
			errContains: "invalid GitHub URL",
		},
		{
			name: "valid URL with http scheme",
			args: []string{"http://github.com/owner/repo/issues/123"},
			want: &Config{
				URL:             "http://github.com/owner/repo/issues/123",
				GitHubToken:     "",
				OutputFile:      "",
				EnableReactions: false,
				EnableUserLinks: false,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Always clear and restore GITHUB_TOKEN
			originalToken := os.Getenv("GITHUB_TOKEN")
			os.Unsetenv("GITHUB_TOKEN")

			// Set environment variable if needed for this test
			if tt.envToken != "" {
				os.Setenv("GITHUB_TOKEN", tt.envToken)
			}

			// Restore original value after test
			defer func() {
				if originalToken != "" {
					os.Setenv("GITHUB_TOKEN", originalToken)
				} else {
					os.Unsetenv("GITHUB_TOKEN")
				}
			}()

			got, err := LoadConfig(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("LoadConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil && tt.errContains != "" {
				if !contains(err.Error(), tt.errContains) {
					t.Errorf("LoadConfig() error = %v, want error containing %q", err, tt.errContains)
				}
				return
			}
			if !tt.wantErr && !configEqual(got, tt.want) {
				t.Errorf("LoadConfig() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name        string
		cfg         *Config
		wantErr     bool
		errContains string
	}{
		{
			name: "valid config with https URL",
			cfg: &Config{
				URL: "https://github.com/owner/repo/issues/123",
			},
			wantErr: false,
		},
		{
			name: "valid config with http URL",
			cfg: &Config{
				URL: "http://github.com/owner/repo/issues/123",
			},
			wantErr: false,
		},
		{
			name: "empty URL",
			cfg: &Config{
				URL: "",
			},
			wantErr:     true,
			errContains: "URL cannot be empty",
		},
		{
			name: "invalid URL - not github",
			cfg: &Config{
				URL: "https://example.com/not-github",
			},
			wantErr:     true,
			errContains: "invalid GitHub URL",
		},
		{
			name: "invalid URL - gitlab",
			cfg: &Config{
				URL: "https://gitlab.com/owner/repo/issues/123",
			},
			wantErr:     true,
			errContains: "invalid GitHub URL",
		},
		{
			name: "invalid URL - no scheme",
			cfg: &Config{
				URL: "github.com/owner/repo/issues/123",
			},
			wantErr:     true,
			errContains: "invalid GitHub URL",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Config.Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil && tt.errContains != "" {
				if !contains(err.Error(), tt.errContains) {
					t.Errorf("Config.Validate() error = %v, want error containing %q", err, tt.errContains)
				}
			}
		})
	}
}

func TestExitCodeValues(t *testing.T) {
	tests := []struct {
		name  string
		code  ExitCode
		value int
	}{
		{"ExitCodeSuccess", ExitCodeSuccess, 0},
		{"ExitCodeInvalidURL", ExitCodeInvalidURL, 1},
		{"ExitCodeNotFound", ExitCodeNotFound, 2},
		{"ExitCodeUnauthorized", ExitCodeUnauthorized, 3},
		{"ExitCodeRateLimited", ExitCodeRateLimited, 4},
		{"ExitCodeTimeout", ExitCodeTimeout, 5},
		{"ExitCodeWriteError", ExitCodeWriteError, 6},
		{"ExitCodeAPIError", ExitCodeAPIError, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if int(tt.code) != tt.value {
				t.Errorf("%s = %d, want %d", tt.name, tt.code, tt.value)
			}
		})
	}
}

// Helper functions

func configEqual(a, b *Config) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.URL == b.URL &&
		a.GitHubToken == b.GitHubToken &&
		a.OutputFile == b.OutputFile &&
		a.EnableReactions == b.EnableReactions &&
		a.EnableUserLinks == b.EnableUserLinks
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || indexOf(s, substr) >= 0)
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
