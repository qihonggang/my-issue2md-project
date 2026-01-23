# Makefile for issue2md

.PHONY: all build web test lint clean integration install help run-web

# Variables
BINARY_NAME=issue2md
BUILD_DIR=bin
GO=go
GOFLAGS=-v

# Default target
all: build

# Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/issue2md

# Build the web server binary
web:
	@echo "Building $(BINARY_NAME)-web..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-web ./cmd/issue2md-web

# Run the web server
run-web: web
	@echo "Starting web server..."
	./$(BUILD_DIR)/$(BINARY_NAME)-web

# Run tests
test:
	@echo "Running tests..."
	$(GO) test -v -race -short ./...

# Run integration tests
integration:
	@echo "Running integration tests..."
	$(GO) test -v -tags=integration ./...

# Run linters
lint:
	@echo "Running linters..."
	$(GO) vet ./...
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	fi

# Format code
fmt:
	@echo "Formatting code..."
	$(GO) fmt ./...

# Check code formatting
fmt-check:
	@echo "Checking formatting..."
	@test -z $$($(GO) fmt ./...)

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)

# Install binary to GOPATH/bin
install: build
	@echo "Installing $(BINARY_NAME)..."
	@cp $(BUILD_DIR)/$(BINARY_NAME) $(GOPATH)/bin/

# Run tests with coverage
coverage:
	@echo "Running tests with coverage..."
	$(GO) test -v -race -coverprofile=coverage.out -covermode=atomic ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

# Run all checks (test, lint, fmt)
check: test lint fmt-check

# Display help
help:
	@echo "Available targets:"
	@echo "  all         - Build the binary (default)"
	@echo "  build       - Build the CLI binary"
	@echo "  web         - Build the web server binary"
	@echo "  run-web     - Build and run the web server"
	@echo "  test        - Run unit tests"
	@echo "  integration - Run integration tests"
	@echo "  lint        - Run linters"
	@echo "  fmt         - Format code"
	@echo "  fmt-check   - Check code formatting"
	@echo "  clean       - Remove build artifacts"
	@echo "  install     - Install binary to GOPATH/bin"
	@echo "  coverage    - Run tests with coverage report"
	@echo "  check       - Run all checks (test, lint, fmt)"