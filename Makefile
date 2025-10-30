# OLM v1 MCP Server Makefile

.PHONY: build clean test fmt lint deps tidy

# Build the binary
build:
	@echo "Building olmv1-mcp-server..."
	@mkdir -p bin
	@go build -o bin/olmv1-mcp-server ./cmd/olmv1-mcp-server

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download

# Update dependencies
tidy:
	@echo "Tidying dependencies..."
	@go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Run linter
lint:
	@echo "Running linter..."
	@golangci-lint run

# Run tests
test:
	@echo "Running tests..."
	@go test ./...

# Install the binary
install: build
	@echo "Installing olmv1-mcp-server..."
	@cp bin/olmv1-mcp-server $(GOPATH)/bin/

# Development helpers
dev-build: fmt tidy build

# Quick validation
validate: fmt lint test

.DEFAULT_GOAL := build