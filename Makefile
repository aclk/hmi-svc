# VLM HMI Backend v2 Makefile

# Variables
BINARY_NAME=vlm-hmi-backend
MAIN_PATH=./cmd/server
BUILD_DIR=./build
CONFIG_FILE=config.yaml

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=$(GOCMD) fmt

# Build flags
LDFLAGS=-ldflags "-s -w"
BUILD_FLAGS=-trimpath

.PHONY: all build clean test deps fmt vet run dev docker help

# Default target
all: clean deps test build

# Build the application
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

# Build for multiple platforms
build-all: clean deps test
	@echo "Building for multiple platforms..."
	@mkdir -p $(BUILD_DIR)
	
	# Windows
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(MAIN_PATH)
	
	# Linux
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(MAIN_PATH)
	
	# macOS
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(MAIN_PATH)
	GOOS=darwin GOARCH=arm64 $(GOBUILD) $(BUILD_FLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 $(MAIN_PATH)
	
	@echo "Multi-platform build complete"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	@rm -rf $(BUILD_DIR)
	@rm -f $(BINARY_NAME)
	@echo "Clean complete"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy
	@echo "Dependencies updated"

# Format code
fmt:
	@echo "Formatting code..."
	$(GOFMT) ./...
	@echo "Code formatted"

# Vet code
vet:
	@echo "Vetting code..."
	$(GOCMD) vet ./...
	@echo "Code vetted"

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...
	@echo "Tests complete"

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -cover ./...
	$(GOTEST) -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run the application in development mode
dev:
	@echo "Starting development server..."
	@if [ ! -f $(CONFIG_FILE) ]; then \
		echo "Config file not found. Copying from example..."; \
		cp config.example.yaml $(CONFIG_FILE); \
	fi
	$(GOCMD) run $(MAIN_PATH)

# Run the built application
run: build
	@echo "Starting $(BINARY_NAME)..."
	@if [ ! -f $(CONFIG_FILE) ]; then \
		echo "Config file not found. Copying from example..."; \
		cp config.example.yaml $(CONFIG_FILE); \
	fi
	./$(BUILD_DIR)/$(BINARY_NAME)

# Install the application
install: build
	@echo "Installing $(BINARY_NAME)..."
	@cp $(BUILD_DIR)/$(BINARY_NAME) $(GOPATH)/bin/
	@echo "Installation complete"

# Generate Swagger documentation
swagger:
	@echo "Generating Swagger documentation..."
	@which swag > /dev/null || (echo "Installing swag..." && $(GOGET) github.com/swaggo/swag/cmd/swag@latest)
	swag init -g cmd/server/main.go -o ./api/swagger
	@echo "Swagger documentation generated"

# Docker build
docker:
	@echo "Building Docker image..."
	docker build -t $(BINARY_NAME):latest .
	@echo "Docker image built: $(BINARY_NAME):latest"

# Docker run
docker-run:
	@echo "Running Docker container..."
	docker run -p 8080:8080 --name $(BINARY_NAME) $(BINARY_NAME):latest

# Docker stop and remove
docker-clean:
	@echo "Stopping and removing Docker container..."
	-docker stop $(BINARY_NAME)
	-docker rm $(BINARY_NAME)

# Create release package
release: clean build-all
	@echo "Creating release package..."
	@mkdir -p $(BUILD_DIR)/release
	@cp $(BUILD_DIR)/$(BINARY_NAME)-* $(BUILD_DIR)/release/
	@cp config.example.yaml $(BUILD_DIR)/release/
	@cp README.md $(BUILD_DIR)/release/
	@cp -r docs $(BUILD_DIR)/release/
	@cd $(BUILD_DIR) && tar -czf $(BINARY_NAME)-release.tar.gz release/
	@echo "Release package created: $(BUILD_DIR)/$(BINARY_NAME)-release.tar.gz"

# Setup development environment
setup:
	@echo "Setting up development environment..."
	@if [ ! -f $(CONFIG_FILE) ]; then \
		echo "Creating config file from example..."; \
		cp config.example.yaml $(CONFIG_FILE); \
	fi
	$(GOMOD) download
	$(GOMOD) tidy
	@echo "Development environment setup complete"

# Setup development environment with security
setup-secure:
	@echo "Setting up secure development environment..."
	@chmod +x ./scripts/setup-dev-env.sh
	@./scripts/setup-dev-env.sh
	$(GOMOD) download
	$(GOMOD) tidy
	@echo "Secure development environment setup complete"

# Validate security configuration
validate-security:
	@echo "Validating security configuration..."
	@chmod +x ./scripts/validate-security-config.sh
	@./scripts/validate-security-config.sh

# Test security configuration
test-security:
	@echo "Running security configuration tests..."
	$(GOTEST) -v ./internal/infrastructure/config -run "TestJWTSecretValidation|TestProductionModeValidation|TestNoDefaultSecrets"
	@echo "Security tests complete"

# Lint code (requires golangci-lint)
lint:
	@echo "Linting code..."
	@which golangci-lint > /dev/null || (echo "Please install golangci-lint: https://golangci-lint.run/usage/install/" && exit 1)
	golangci-lint run
	@echo "Linting complete"

# Security scan (requires gosec)
security:
	@echo "Running security scan..."
	@which gosec > /dev/null || (echo "Installing gosec..." && $(GOGET) github.com/securecodewarrior/gosec/v2/cmd/gosec@latest)
	gosec ./...
	@echo "Security scan complete"

# Benchmark tests
benchmark:
	@echo "Running benchmarks..."
	$(GOTEST) -bench=. -benchmem ./...
	@echo "Benchmarks complete"

# Check for resource leaks
check-leaks:
	@echo "Checking for resource leaks..."
	@chmod +x ./scripts/check_resource_leaks.sh
	@./scripts/check_resource_leaks.sh
	@echo "Resource leak check complete"

# Update dependencies
update:
	@echo "Updating dependencies..."
	$(GOGET) -u ./...
	$(GOMOD) tidy
	@echo "Dependencies updated"

# Show help
help:
	@echo "Available targets:"
	@echo "  build              - Build the application"
	@echo "  build-all          - Build for multiple platforms"
	@echo "  clean              - Clean build artifacts"
	@echo "  deps               - Download dependencies"
	@echo "  fmt                - Format code"
	@echo "  vet                - Vet code"
	@echo "  test               - Run tests"
	@echo "  test-coverage      - Run tests with coverage"
	@echo "  test-security      - Run security configuration tests"
	@echo "  dev                - Run in development mode"
	@echo "  run                - Build and run the application"
	@echo "  install            - Install the application"
	@echo "  swagger            - Generate Swagger documentation"
	@echo "  docker             - Build Docker image"
	@echo "  docker-run         - Run Docker container"
	@echo "  docker-clean       - Stop and remove Docker container"
	@echo "  release            - Create release package"
	@echo "  setup              - Setup development environment"
	@echo "  setup-secure       - Setup secure development environment (recommended)"
	@echo "  validate-security  - Validate security configuration"
	@echo "  lint               - Lint code (requires golangci-lint)"
	@echo "  security           - Run security scan (requires gosec)"
	@echo "  benchmark          - Run benchmark tests"
	@echo "  check-leaks        - Check for resource leaks"
	@echo "  update             - Update dependencies"
	@echo "  help               - Show this help message"
