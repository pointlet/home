.PHONY: all build run dev test clean generate templ css install-tools deps setup help db-init

# Binary name
BINARY_NAME=hateoas-app

# Go commands
GOCMD=go
GOBUILD=$(GOCMD) build
GORUN=$(GOCMD) run
GOTEST=$(GOCMD) test
GOCLEAN=$(GOCMD) clean
GOMOD=$(GOCMD) mod

# Ensure go tools are in PATH
export PATH := $(PATH):$(HOME)/go/bin:/root/go/bin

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

# Install development tools
# Uses shell to properly set GOTOOLCHAIN environment variable
install-tools:
	@echo "Installing templ..."
	@GOTOOLCHAIN=local go install github.com/a-h/templ/cmd/templ@latest || \
		(echo "Trying to download templ binary directly..." && \
		curl -sL https://github.com/a-h/templ/releases/latest/download/templ_Linux_x86_64.tar.gz | tar xz -C /tmp && \
		mv /tmp/templ $(shell go env GOPATH)/bin/templ)
	@echo "Installing air..."
	@GOTOOLCHAIN=local go install github.com/air-verse/air@v1.61.0 || \
		(echo "Air install failed, trying older version..." && \
		GOTOOLCHAIN=local go install github.com/air-verse/air@v1.52.0)
	@echo "Tools installed successfully!"

# Alternative: Download pre-built binaries directly
install-tools-binary:
	@echo "Downloading templ binary..."
	@mkdir -p $(shell go env GOPATH)/bin
	@curl -sL https://github.com/a-h/templ/releases/latest/download/templ_Linux_x86_64.tar.gz | tar xz -C /tmp
	@mv /tmp/templ $(shell go env GOPATH)/bin/templ
	@chmod +x $(shell go env GOPATH)/bin/templ
	@echo "Downloading air binary..."
	@curl -sL https://github.com/air-verse/air/releases/download/v1.61.0/air_1.61.0_linux_amd64.tar.gz | tar xz -C /tmp
	@mv /tmp/air $(shell go env GOPATH)/bin/air
	@chmod +x $(shell go env GOPATH)/bin/air
	@echo "Tools installed successfully!"
	@echo "templ version:" && templ version
	@echo "air version:" && air -v

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Full setup for new developers
setup: deps install-tools-binary db-init generate
	@echo ""
	@echo "Setup complete!"
	@echo "1. Copy .env.example to .env and configure GitHub OAuth"
	@echo "2. Run 'make dev' to start development server"
	@echo "3. Visit http://localhost:8080"

# Help
help:
	@echo "Available targets:"
	@echo "  all              - Generate code and build"
	@echo "  build            - Build the application"
	@echo "  run              - Run the application"
	@echo "  dev              - Run with hot reload (air)"
	@echo "  test             - Run tests"
	@echo "  clean            - Clean build artifacts"
	@echo "  generate         - Generate templ templates"
	@echo "  templ            - Generate templ templates"
	@echo "  css              - Build Tailwind CSS"
	@echo "  css-watch        - Watch Tailwind CSS"
	@echo "  db-init          - Initialize database with schema"
	@echo "  install-tools    - Install dev tools via go install"
	@echo "  install-tools-binary - Install dev tools via binary download"
	@echo "  deps             - Download dependencies"
	@echo "  setup            - Full setup for new developers"
