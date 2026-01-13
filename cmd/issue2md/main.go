// Command line tool to convert GitHub Issues/PRs/Discussions to Markdown
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/qihonggang/issue2md/internal/cli"
	"github.com/qihonggang/issue2md/internal/config"
)

func main() {
	// Load configuration from command line arguments
	cfg, err := config.LoadConfig(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(int(config.ExitCodeInvalidURL))
	}

	// Create and run application
	app := cli.NewApp(cfg, os.Stdout, os.Stderr)
	exitCode := app.Run(context.Background())

	os.Exit(int(exitCode))
}