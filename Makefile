.PHONY: all build run dev test clean generate templ css install-tools deps setup help db-init

# Binary name
BINARY_NAME=hateoas-app

# Go parameters with toolchain setting for compatibility
export GOTOOLCHAIN=local
export PATH := $(PATH):$(shell go env GOPATH)/bin

# Go commands
GOCMD=go
GOBUILD=$(GOCMD) build
GORUN=$(GOCMD) run
GOTEST=$(GOCMD) test
GOCLEAN=$(GOCMD) clean
GOMOD=$(GOCMD) mod

# Build the application
all: generate build

build: generate
	$(GOBUILD) -o bin/$(BINARY_NAME) ./cmd/web

# Run the application directly
run: generate
	$(GORUN) ./cmd/web

# Development mode with hot reload
dev: generate
	air

# Run tests
test:
	$(GOTEST) -v ./...

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -rf bin/
	rm -rf tmp/

# Generate templ templates (db.go is pre-generated, no sqlc needed)
generate: templ

# Generate templ templates
templ:
	templ generate

# Build Tailwind CSS (requires Node.js)
css:
	npx tailwindcss -i ./static/css/input.css -o ./static/css/output.css --minify

# Watch Tailwind CSS for changes
css-watch:
	npx tailwindcss -i ./static/css/input.css -o ./static/css/output.css --watch

# Initialize database with schema
db-init:
	mkdir -p data
	sqlite3 ./data/app.db < internal/database/schema.sql

# Install development tools (uses GOTOOLCHAIN=local for compatibility)
install-tools:
	GOTOOLCHAIN=local $(GOCMD) install github.com/a-h/templ/cmd/templ@latest
	GOTOOLCHAIN=local $(GOCMD) install github.com/air-verse/air@v1.61.0

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Full setup for new developers
setup: deps install-tools db-init generate
	@echo ""
	@echo "Setup complete!"
	@echo "1. Copy .env.example to .env and configure GitHub OAuth"
	@echo "2. Run 'make dev' to start development server"
	@echo "3. Visit http://localhost:8080"

# Help
help:
	@echo "Available targets:"
	@echo "  all           - Generate code and build"
	@echo "  build         - Build the application"
	@echo "  run           - Run the application"
	@echo "  dev           - Run with hot reload (air)"
	@echo "  test          - Run tests"
	@echo "  clean         - Clean build artifacts"
	@echo "  generate      - Generate templ templates"
	@echo "  templ         - Generate templ templates"
	@echo "  css           - Build Tailwind CSS"
	@echo "  css-watch     - Watch Tailwind CSS"
	@echo "  db-init       - Initialize database with schema"
	@echo "  install-tools - Install development tools"
	@echo "  deps          - Download dependencies"
	@echo "  setup         - Full setup for new developers"
