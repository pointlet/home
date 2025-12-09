.PHONY: all build run dev test clean generate migrate-up migrate-down migrate-create sqlc templ css install-tools

# Binary name
BINARY_NAME=hateoas-app

# Go parameters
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
dev:
	air

# Run tests
test:
	$(GOTEST) -v ./...

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -rf bin/
	rm -rf tmp/

# Generate all code (templ + sqlc)
generate: templ sqlc

# Generate templ templates
templ:
	templ generate

# Generate sqlc code
sqlc:
	sqlc generate

# Build Tailwind CSS
css:
	npx tailwindcss -i ./static/css/input.css -o ./static/css/output.css --minify

# Watch Tailwind CSS for changes
css-watch:
	npx tailwindcss -i ./static/css/input.css -o ./static/css/output.css --watch

# Database migrations
migrate-up:
	goose -dir internal/database/migrations sqlite3 ./data/app.db up

migrate-down:
	goose -dir internal/database/migrations sqlite3 ./data/app.db down

migrate-create:
	@read -p "Migration name: " name; \
	goose -dir internal/database/migrations create $$name sql

migrate-status:
	goose -dir internal/database/migrations sqlite3 ./data/app.db status

# Initialize database with schema
db-init:
	mkdir -p data
	sqlite3 ./data/app.db < internal/database/schema.sql

# Install development tools
install-tools:
	go install github.com/a-h/templ/cmd/templ@latest
	go install github.com/air-verse/air@latest
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	go install github.com/pressly/goose/v3/cmd/goose@latest

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Full setup for new developers
setup: install-tools deps db-init generate
	@echo "Setup complete! Run 'make dev' to start development server."

# Help
help:
	@echo "Available targets:"
	@echo "  all           - Generate code and build"
	@echo "  build         - Build the application"
	@echo "  run           - Run the application"
	@echo "  dev           - Run with hot reload (air)"
	@echo "  test          - Run tests"
	@echo "  clean         - Clean build artifacts"
	@echo "  generate      - Generate templ and sqlc code"
	@echo "  templ         - Generate templ templates"
	@echo "  sqlc          - Generate sqlc code"
	@echo "  css           - Build Tailwind CSS"
	@echo "  css-watch     - Watch Tailwind CSS"
	@echo "  migrate-up    - Run database migrations"
	@echo "  migrate-down  - Rollback last migration"
	@echo "  migrate-create- Create new migration"
	@echo "  db-init       - Initialize database with schema"
	@echo "  install-tools - Install development tools"
	@echo "  deps          - Download dependencies"
	@echo "  setup         - Full setup for new developers"
