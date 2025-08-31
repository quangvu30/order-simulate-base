# Makefile for Order Simulate

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Binary names
BINARY_NAME=order-simulate
BINARY_UNIX=$(BINARY_NAME)_unix

# Build directory
BUILD_DIR=bin

.PHONY: all build clean test deps run help

# Default target
all: test build

# Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) cmd/server/main.go

# Build for Linux
build-linux:
	@echo "Building $(BINARY_NAME) for Linux..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY_UNIX) cmd/server/main.go

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Install dependencies
deps:
	@echo "Installing dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

# Run the application
run:
	@echo "Running $(BINARY_NAME)..."
	$(GOCMD) run cmd/server/main.go

# Run with development environment
dev:
	@echo "Running in development mode..."
	ENV=development LOG_LEVEL=debug LOG_FORMAT=console $(GOCMD) run cmd/server/main.go

# Format code
fmt:
	@echo "Formatting code..."
	$(GOCMD) fmt ./...

# Lint code (requires golangci-lint)
lint:
	@echo "Linting code..."
	golangci-lint run

# Security check (requires gosec)
security:
	@echo "Running security checks..."
	gosec ./...

# Generate mocks (requires mockgen)
mocks:
	@echo "Generating mocks..."
	mockgen -source=internal/domain/repository/order_repository.go -destination=mocks/mock_order_repository.go
	mockgen -source=internal/domain/repository/market_repository.go -destination=mocks/mock_market_repository.go
	mockgen -source=internal/domain/repository/user_repository.go -destination=mocks/mock_user_repository.go

# Docker build
docker-build:
	@echo "Building Docker image..."
	docker build -t $(BINARY_NAME) .

# Docker run
docker-run:
	@echo "Running Docker container..."
	docker run -p 8080:8080 $(BINARY_NAME)

# Install development tools
install-tools:
	@echo "Installing development tools..."
	$(GOGET) -u github.com/golangci/golangci-lint/cmd/golangci-lint
	$(GOGET) -u github.com/securecodewarrior/gosec/v2/cmd/gosec
	$(GOGET) -u github.com/golang/mock/mockgen

# Show help
help:
	@echo "Available commands:"
	@echo "  build         Build the binary"
	@echo "  build-linux   Build for Linux"
	@echo "  clean         Clean build artifacts"
	@echo "  test          Run tests"
	@echo "  test-coverage Run tests with coverage"
	@echo "  deps          Install dependencies"
	@echo "  run           Run the application"
	@echo "  dev           Run in development mode"
	@echo "  fmt           Format code"
	@echo "  lint          Lint code"
	@echo "  security      Run security checks"
	@echo "  mocks         Generate mocks"
	@echo "  docker-build  Build Docker image"
	@echo "  docker-run    Run Docker container"
	@echo "  install-tools Install development tools"
	@echo "  help          Show this help message"
