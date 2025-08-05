.PHONY: build run test clean docker-build docker-run help postgres-setup

# Variables
BINARY_NAME=auth-service
BUILD_DIR=build
DOCKER_IMAGE=auth-service
DOCKER_TAG=latest

# Default target
all: build

# Build the application
build:
	@echo "Building auth service..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/main.go
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

# Run the application
run:
	@echo "Running auth service..."
	@go run ./cmd/main.go

# Run with hot reload (requires air)
dev:
	@echo "Running auth service with hot reload..."
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "Air not found. Installing air..."; \
		go install github.com/cosmtrek/air@latest; \
		air; \
	fi

# Run with PostgreSQL
run-postgres:
	@echo "Running auth service with PostgreSQL..."
	@export DB_DRIVER=postgres && export DB_HOST=localhost && export DB_PORT=5432 && export DB_USER=postgres && export DB_PASSWORD=password && export DB_NAME=auth_service && go run ./cmd/main.go

# Setup PostgreSQL with Docker
postgres-setup:
	@echo "Setting up PostgreSQL with Docker..."
	@docker-compose up postgres -d
	@echo "PostgreSQL is running on localhost:5432"
	@echo "Database: auth_service"
	@echo "User: postgres"
	@echo "Password: password"

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@rm -f auth.db
	@echo "Clean complete"

# Install dependencies
deps:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...

# Lint code
lint:
	@echo "Linting code..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not found. Installing..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
		golangci-lint run; \
	fi

# Docker build
docker-build:
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	@echo "Docker build complete"

# Docker run
docker-run:
	@echo "Running Docker container..."
	@docker run -p 8081:8081 --name auth-service $(DOCKER_IMAGE):$(DOCKER_TAG)

# Docker stop and remove
docker-clean:
	@echo "Stopping and removing Docker container..."
	@docker stop auth-service || true
	@docker rm auth-service || true

# Start with Docker Compose
docker-compose-up:
	@echo "Starting services with Docker Compose..."
	@docker-compose up -d

# Stop Docker Compose
docker-compose-down:
	@echo "Stopping Docker Compose services..."
	@docker-compose down

# View Docker Compose logs
docker-compose-logs:
	@echo "Viewing Docker Compose logs..."
	@docker-compose logs -f

# Generate API documentation
docs:
	@echo "Generating API documentation..."
	@if command -v swag > /dev/null; then \
		swag init -g cmd/main.go; \
	else \
		echo "swag not found. Installing..."; \
		go install github.com/swaggo/swag/cmd/swag@latest; \
		swag init -g cmd/main.go; \
	fi

# Security check
security:
	@echo "Running security checks..."
	@if command -v gosec > /dev/null; then \
		gosec ./...; \
	else \
		echo "gosec not found. Installing..."; \
		go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest; \
		gosec ./...; \
	fi

# Performance benchmark
bench:
	@echo "Running benchmarks..."
	@go test -bench=. -benchmem ./...

# Database setup
db-setup:
	@echo "Setting up database..."
	@if [ "$(DB_DRIVER)" = "postgres" ]; then \
		echo "Setting up PostgreSQL..."; \
		make postgres-setup; \
	else \
		echo "Using SQLite (default)..."; \
	fi

# Show help
help:
	@echo "Available targets:"
	@echo "  build              - Build the application"
	@echo "  run                - Run the application (SQLite)"
	@echo "  run-postgres       - Run with PostgreSQL"
	@echo "  dev                - Run with hot reload (requires air)"
	@echo "  postgres-setup     - Setup PostgreSQL with Docker"
	@echo "  db-setup           - Setup database (PostgreSQL or SQLite)"
	@echo "  test               - Run tests"
	@echo "  test-coverage      - Run tests with coverage report"
	@echo "  clean              - Clean build artifacts"
	@echo "  deps               - Install dependencies"
	@echo "  fmt                - Format code"
	@echo "  lint               - Lint code"
	@echo "  docker-build       - Build Docker image"
	@echo "  docker-run         - Run Docker container"
	@echo "  docker-clean       - Stop and remove Docker container"
	@echo "  docker-compose-up  - Start with Docker Compose"
	@echo "  docker-compose-down - Stop Docker Compose"
	@echo "  docker-compose-logs - View Docker Compose logs"
	@echo "  docs               - Generate API documentation"
	@echo "  security           - Run security checks"
	@echo "  bench              - Run performance benchmarks"
	@echo "  help               - Show this help" 