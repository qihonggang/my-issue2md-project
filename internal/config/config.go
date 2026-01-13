// Package config provides configuration management functionality.
package config

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

// ExitCode defines error exit codes (corresponding to spec.md section 4.2).
type ExitCode int

const (
	ExitCodeSuccess      ExitCode = 0
	ExitCodeInvalidURL   ExitCode = 1
	ExitCodeNotFound     ExitCode = 2
	ExitCodeUnauthorized ExitCode = 3
	ExitCodeRateLimited  ExitCode = 4
	ExitCodeTimeout      ExitCode = 5
	ExitCodeWriteError   ExitCode = 6
	ExitCodeAPIError     ExitCode = 7
)

// Config represents the application configuration.
type Config struct {
	GitHubToken     string  // GitHub Personal Access Token (from environment variable)
	URL             string  // GitHub URL to convert
	OutputFile      string  // Output file path, empty string means stdout
	EnableReactions bool    // Whether to include reactions
	EnableUserLinks bool    // Whether to render usernames as links
}

// LoadConfig loads configuration from command line arguments and environment variables.
func LoadConfig(args []string) (*Config, error) {
	cfg := &Config{}

	// Create flag set
	fs := flag.NewFlagSet("issue2md", flag.ContinueOnError)
	fs.BoolVar(&cfg.EnableReactions, "enable-reactions", false, "Include reaction counts")
	fs.BoolVar(&cfg.EnableUserLinks, "enable-user-links", false, "Render usernames as links")
	fs.StringVar(&cfg.OutputFile, "o", "", "Output file path (default: stdout)")
	fs.StringVar(&cfg.OutputFile, "output", "", "Output file path (default: stdout)")

	// Parse arguments
	if err := fs.Parse(args); err != nil {
		return nil, fmt.Errorf("failed to parse flags: %w", err)
	}

	// Get positional arguments (URL)
	remaining := fs.Args()
	if len(remaining) == 0 {
		return nil, fmt.Errorf("missing required argument: <url>")
	}

	cfg.URL = remaining[0]

	// Check for second positional argument (output file)
	if len(remaining) > 1 {
		if cfg.OutputFile != "" {
			return nil, fmt.Errorf("output file specified both as flag and positional argument")
		}
		cfg.OutputFile = remaining[1]
	}

	// Read GitHub Token from environment variable
	cfg.GitHubToken = os.Getenv("GITHUB_TOKEN")

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Validate checks if the configuration is valid.
func (cfg *Config) Validate() error {
	if cfg.URL == "" {
		return fmt.Errorf("URL cannot be empty")
	}

	if !strings.HasPrefix(cfg.URL, "https://github.com/") &&
		!strings.HasPrefix(cfg.URL, "http://github.com/") {
		return fmt.Errorf("invalid GitHub URL: %s", cfg.URL)
	}

	return nil
}
