.PHONY: build run clean docker-build docker-run deps test format help

# Variables
BINARY_NAME=downloadbot
DOCKER_IMAGE=youtube-bot
GO_FILES=$(shell find . -name "*.go" -type f)

# Default target
all: check-deps build

# Build the binary
build: deps check-deps
	@echo "Building $(BINARY_NAME)..."
	@go build -o $(BINARY_NAME) .

# Run the bot locally (requires TELEGRAM_BOT_TOKEN env var and yt-dlp)
run: build
	@echo "Starting YouTube Download Bot..."
	@./$(BINARY_NAME)

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

# Check system dependencies
check-deps:
	@echo "Checking system dependencies..."
	@which yt-dlp > /dev/null || (echo "ERROR: yt-dlp is not installed. Please install it first:" && echo "  pip install yt-dlp" && echo "  or visit: https://github.com/yt-dlp/yt-dlp" && exit 1)
	@echo "✓ yt-dlp found"

# Install system dependencies
install-deps:
	@echo "Installing system dependencies..."
	@pip install yt-dlp || (echo "Failed to install yt-dlp. Try manual installation:" && echo "https://github.com/yt-dlp/yt-dlp")

# Clean up
clean:
	@echo "Cleaning up..."
	@rm -f $(BINARY_NAME)
	@rm -rf temp/
	@go clean

# Format Go code
format:
	@echo "Formatting Go code..."
	@go fmt ./...

# Run tests
test:
	@echo "Running tests..."
	@go test ./...

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE) .

# Run with Docker Compose
docker-run:
	@echo "Starting bot with Docker Compose..."
	@docker-compose up -d

# Stop Docker Compose
docker-stop:
	@echo "Stopping Docker Compose..."
	@docker-compose down

# View Docker logs
docker-logs:
	@docker-compose logs -f

# Development setup
dev-setup: install-deps
	@echo "Setting up development environment..."
	@go mod download
	@go mod tidy
	@cp .env.example .env
	@mkdir -p cookies temp
	@echo "✓ Development environment setup complete!"
	@echo "Next steps:"
	@echo "1. Set your TELEGRAM_BOT_TOKEN in .env file"
	@echo "2. Optional: Place cookies.txt in cookies/ directory"
	@echo "3. Run: make run"

# Cross-compile for different platforms
build-linux:
	@echo "Building for Linux..."
	@GOOS=linux GOARCH=amd64 go build -o $(BINARY_NAME)-linux .

build-windows:
	@echo "Building for Windows..."
	@GOOS=windows GOARCH=amd64 go build -o $(BINARY_NAME).exe .

build-mac:
	@echo "Building for macOS..."
	@GOOS=darwin GOARCH=amd64 go build -o $(BINARY_NAME)-mac .

# Build for all platforms
build-all: build-linux build-windows build-mac

# Install dependencies for development
install-tools:
	@echo "Installing development tools..."
	@go install golang.org/x/tools/cmd/goimports@latest
	@go install honnef.co/go/tools/cmd/staticcheck@latest

# Lint the code
lint: install-tools
	@echo "Running linters..."
	@goimports -w .
	@go vet ./...
	@staticcheck ./...

# Security check
security:
	@echo "Running security checks..."
	@go list -json -m all | docker run --rm -i sonatypecommunity/nancy:latest sleuth

# Full check (format, lint, test)
check: format lint test
	@echo "All checks passed!"

# Help
help:
	@echo "Available targets:"
	@echo "  build         Build the binary"
	@echo "  run           Run the bot locally"
	@echo "  clean         Clean up build artifacts"
	@echo "  deps          Download Go dependencies"
	@echo "  check-deps    Check system dependencies (yt-dlp)"
	@echo "  install-deps  Install system dependencies"
	@echo "  format        Format Go code"
	@echo "  test          Run tests"
	@echo "  docker-build  Build Docker image"
	@echo "  docker-run    Run with Docker Compose"
	@echo "  docker-stop   Stop Docker Compose"
	@echo "  docker-logs   View Docker logs"
	@echo "  dev-setup     Set up development environment"
	@echo "  build-all     Build for all platforms"
	@echo "  lint          Run linters"
	@echo "  check         Run all checks"
	@echo "  help          Show this help"
