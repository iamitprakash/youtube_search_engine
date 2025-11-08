# YouTube Search Engine Makefile

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt
BINARY_NAME=youtube-search-engine

# Build flags
LDFLAGS=-ldflags="-s -w"

.PHONY: all build clean test test-coverage test-verbose run deps fmt lint help

all: deps fmt test build

# Build the application
build:
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) -v

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html

# Run all tests
test:
	$(GOTEST) -v ./test/...

# Run tests with coverage
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./test/...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run tests with verbose output and race detection
test-verbose:
	$(GOTEST) -v -race -coverprofile=coverage.out ./test/...

# Run tests and show coverage in terminal
test-cover-func:
	$(GOTEST) -v -coverprofile=coverage.out ./test/...
	$(GOCMD) tool cover -func=coverage.out

# Run benchmarks
bench:
	$(GOTEST) -v -bench=. -benchmem ./test/...

# Run the application in development mode
run:
	@echo "Starting YouTube Search Engine in development mode..."
	@echo "Make sure to set YOUTUBE_API_KEY environment variable"
	GIN_MODE=debug $(GOCMD) run .

# Run the application in production mode
run-prod: build
	@echo "Starting YouTube Search Engine in production mode..."
	@echo "Make sure to set YOUTUBE_API_KEY environment variable"
	./$(BINARY_NAME)

# Install/update dependencies
deps:
	$(GOMOD) tidy
	$(GOMOD) verify

# Update dependencies
deps-update:
	$(GOGET) -u ./...
	$(GOMOD) tidy

# Format code
fmt:
	$(GOFMT) ./...

# Check formatting
fmt-check:
	@test -z "$$($(GOFMT) -l .)" || (echo "Code not formatted, run 'make fmt'" && exit 1)

# Lint code (requires golangci-lint to be installed)
lint:
	@which golangci-lint > /dev/null || (echo "golangci-lint not installed. Install with: curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b \$$(go env GOPATH)/bin v1.54.2" && exit 1)
	golangci-lint run

# Security check (requires gosec to be installed)
security:
	@which gosec > /dev/null || (echo "gosec not installed. Install with: go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest" && exit 1)
	gosec ./...

# Check for vulnerabilities (requires govulncheck)
vuln-check:
	@which govulncheck > /dev/null || (echo "govulncheck not installed. Install with: go install golang.org/x/vuln/cmd/govulncheck@latest" && exit 1)
	govulncheck ./...

# Development setup
dev-setup:
	@echo "Setting up development environment..."
	$(GOMOD) tidy
	@echo "Installing development tools..."
	$(GOGET) github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	$(GOGET) github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
	$(GOGET) golang.org/x/vuln/cmd/govulncheck@latest
	@echo "Creating example environment file..."
	@cp config.env.example config.env 2>/dev/null || true
	@echo ""
	@echo "Development setup complete!"
	@echo "Don't forget to:"
	@echo "1. Get a YouTube API key from Google Cloud Console"
	@echo "2. Set YOUTUBE_API_KEY environment variable"
	@echo "3. Run 'make run' to start the development server"

# Docker build
docker-build:
	docker build -t youtube-search-engine .

# Docker run
docker-run:
	docker run -p 8080:8080 -e YOUTUBE_API_KEY=${YOUTUBE_API_KEY} youtube-search-engine

# Generate mocks (requires mockery)
generate-mocks:
	@which mockery > /dev/null || (echo "mockery not installed. Install with: go install github.com/vektra/mockery/v2@latest" && exit 1)
	mockery --all

# Full CI pipeline
ci: deps fmt-check lint test-coverage security vuln-check

# Performance profiling
profile-cpu:
	$(GOTEST) -cpuprofile=cpu.prof -bench=. ./test/...
	$(GOCMD) tool pprof cpu.prof

profile-mem:
	$(GOTEST) -memprofile=mem.prof -bench=. ./test/...
	$(GOCMD) tool pprof mem.prof

# Show test results in browser
test-report: test-coverage
	@which xdg-open > /dev/null && xdg-open coverage.html || \
	 which open > /dev/null && open coverage.html || \
	 echo "Please open coverage.html in your browser"

# Help
help:
	@echo "YouTube Search Engine - Available Commands:"
	@echo ""
	@echo "Build Commands:"
	@echo "  build         Build the application binary"
	@echo "  clean         Remove build artifacts"
	@echo ""
	@echo "Test Commands:"
	@echo "  test          Run all tests"
	@echo "  test-coverage Run tests with coverage report"
	@echo "  test-verbose  Run tests with verbose output and race detection"
	@echo "  test-cover-func Show coverage by function"
	@echo "  bench         Run benchmarks"
	@echo "  test-report   Generate and open coverage report in browser"
	@echo ""
	@echo "Development Commands:"
	@echo "  run           Run application in development mode"
	@echo "  run-prod      Run application in production mode"
	@echo "  dev-setup     Set up development environment"
	@echo ""
	@echo "Quality Commands:"
	@echo "  fmt           Format code"
	@echo "  fmt-check     Check code formatting"
	@echo "  lint          Run linter"
	@echo "  security      Run security checks"
	@echo "  vuln-check    Check for known vulnerabilities"
	@echo ""
	@echo "Dependencies:"
	@echo "  deps          Install/update dependencies"
	@echo "  deps-update   Update all dependencies"
	@echo ""
	@echo "Docker Commands:"
	@echo "  docker-build  Build Docker image"
	@echo "  docker-run    Run Docker container"
	@echo ""
	@echo "Other Commands:"
	@echo "  generate-mocks Generate mock files"
	@echo "  profile-cpu   Run CPU profiling"
	@echo "  profile-mem   Run memory profiling"
	@echo "  ci            Run full CI pipeline"
	@echo "  help          Show this help message"
	@echo ""
	@echo "Example Usage:"
	@echo "  make dev-setup              # First time setup"
	@echo "  export YOUTUBE_API_KEY=...  # Set your API key"
	@echo "  make run                    # Start development server"
	@echo "  make test-coverage          # Run tests with coverage"
