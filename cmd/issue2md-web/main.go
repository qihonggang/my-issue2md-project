// Command issue2md-web provides a web interface for converting GitHub resources to Markdown.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/qihonggang/issue2md/internal/github"
	"github.com/qihonggang/issue2md/internal/web"
)

func main() {
	os.Exit(run())
}

func run() int {
	// Parse command line flags
	port := flag.Int("port", 8080, "Server port")
	addr := flag.String("addr", "0.0.0.0", "Bind address")
	flag.Parse()

	// Read GitHub token from environment
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		log.Println("Warning: GITHUB_TOKEN not set, API rate limits will be restricted")
	}

	// Create GitHub client
	client := github.NewClient(token)

	// Create server configuration
	config := web.DefaultServerConfig()
	config.Addr = fmt.Sprintf("%s:%d", *addr, *port)
	config.Fetcher = client

	// Create and start server
	server := web.NewServer(config)

	log.Printf("Starting issue2md web server on http://%s", config.Addr)

	if err := server.Start(context.Background()); err != nil {
		log.Printf("Server error: %v", err)
		return 1
	}

	return 0
}