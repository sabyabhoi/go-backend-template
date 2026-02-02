.PHONY: all build run test clean sqlc migrate-up migrate-down migrate-force lint fmt help

# Load .env file if it exists
ifneq (,$(wildcard ./.env))
    include .env
    export
endif

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GORUN=$(GOCMD) run
GOTEST=$(GOCMD) test
GOCLEAN=$(GOCMD) clean
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt

# Tools (check PATH first, fallback to ~/go/bin)
SQLC=$(shell which sqlc 2>/dev/null || echo $(HOME)/go/bin/sqlc)
GOLANGCI_LINT=$(shell which golangci-lint 2>/dev/null || echo $(HOME)/go/bin/golangci-lint)
MIGRATE=$(shell which migrate 2>/dev/null || echo $(HOME)/go/bin/migrate)

# Binary name
BINARY_NAME=server
BINARY_DIR=bin

# Main package
MAIN_PACKAGE=./cmd/server

# Default target
all: build

## build: Build the application
build:
	@echo "Building..."
	@mkdir -p $(BINARY_DIR)
	$(GOBUILD) -o $(BINARY_DIR)/$(BINARY_NAME) $(MAIN_PACKAGE)
	@echo "Build complete: $(BINARY_DIR)/$(BINARY_NAME)"

## run: Run the application
run:
	@echo "Running..."
	$(GORUN) $(MAIN_PACKAGE)

## test: Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v -race -cover ./...

## test-coverage: Run tests with coverage report
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## clean: Clean build files
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf $(BINARY_DIR)
	rm -f coverage.out coverage.html

## sqlc: Generate sqlc code
sqlc:
	@echo "Generating sqlc code..."
	$(SQLC) generate
	@echo "sqlc code generated"

## tidy: Run go mod tidy
tidy:
	@echo "Tidying modules..."
	$(GOMOD) tidy

## deps: Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download

## fmt: Format code
fmt:
	@echo "Formatting code..."
	$(GOFMT) -s -w .

## lint: Run linter (requires golangci-lint)
lint:
	@echo "Running linter..."
	$(GOLANGCI_LINT) run

## migrate-up: Run database migrations
migrate-up:
	@echo "Running migrations..."
	$(MIGRATE) -path sql/schema -database "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)" up

## migrate-down: Rollback database migrations (1 step)
migrate-down:
	@echo "Rolling back migrations..."
	$(MIGRATE) -path sql/schema -database "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)" down 1

## migrate-force: Force set migration version (use with caution)
migrate-force:
	@echo "Forcing migration version to $(VERSION)..."
	$(MIGRATE) -path sql/schema -database "postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)" force $(VERSION)

## db-create: Create the database (PostgreSQL)
db-create:
	@echo "Creating database..."
	@echo "Run: createdb backend_template"
	@echo "Or: psql -U postgres -c 'CREATE DATABASE backend_template;'"

## db-drop: Drop the database (PostgreSQL)
db-drop:
	@echo "Dropping database..."
	@echo "Run: dropdb backend_template"
	@echo "Or: psql -U postgres -c 'DROP DATABASE backend_template;'"

## db-reset: Reset database (drop and recreate)
db-reset: db-drop db-create migrate-up

## docker-build: Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t backend-template:latest .

## docker-run: Run with Docker Compose
docker-run:
	@echo "Running with Docker Compose..."
	docker-compose up -d

## docker-stop: Stop Docker Compose
docker-stop:
	@echo "Stopping Docker Compose..."
	docker-compose down

## install-tools: Install development tools
install-tools:
	@echo "Installing development tools..."
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	@echo "Tools installed"

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'
