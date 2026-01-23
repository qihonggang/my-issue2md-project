// Package web provides HTTP server functionality for issue2md.
package web

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// ServerConfig holds configuration for the HTTP server.
type ServerConfig struct {
	Addr        string          // Address to listen on (e.g., ":8080")
	Fetcher     ResourceFetcher // GitHub resource fetcher
	ReadTimeout time.Duration   // Read timeout
	WriteTimeout time.Duration  // Write timeout
}

// DefaultServerConfig returns default server configuration.
func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		Addr:         ":8080",
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
	}
}

// Server represents the HTTP server.
type Server struct {
	httpServer *http.Server
	config     ServerConfig
}

// NewServer creates a new Server with the given configuration.
func NewServer(config ServerConfig) *Server {
	handler := NewHandler(config.Fetcher)

	httpServer := &http.Server{
		Addr:         config.Addr,
		Handler:      handler,
		ReadTimeout:  config.ReadTimeout,
		WriteTimeout: config.WriteTimeout,
	}

	return &Server{
		httpServer: httpServer,
		config:     config,
	}
}

// Start starts the server and blocks until shutdown signal is received.
// It handles graceful shutdown on SIGINT or SIGTERM.
func (s *Server) Start(ctx context.Context) error {
	// Channel to receive errors from the server
	errCh := make(chan error, 1)

	// Start the server in a goroutine
	go func() {
		log.Printf("Server starting on %s", s.config.Addr)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- fmt.Errorf("server error: %w", err)
		}
	}()

	// Set up signal handling for graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Wait for context cancellation, signal, or server error
	select {
	case <-ctx.Done():
		log.Println("Context cancelled, shutting down...")
	case sig := <-sigCh:
		log.Printf("Received signal %v, shutting down...", sig)
	case err := <-errCh:
		return err
	}

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown error: %w", err)
	}

	log.Println("Server stopped gracefully")
	return nil
}

// Shutdown gracefully shuts down the server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}