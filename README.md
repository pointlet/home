# HATEOAS Web Application

A complete Go web application demonstrating HATEOAS (Hypermedia as the Engine of Application State) principles using Go, Chi router, templ templates, HTMX, and SQLite.

## Features

- **HATEOAS API**: All resources return hypermedia links for navigation and actions
- **HTMX Integration**: Smooth partial page updates without writing JavaScript
- **Type-Safe Templates**: Using templ for compile-time checked HTML templates
- **GitHub OAuth**: Authentication via GitHub with session-based auth
- **SQLite Database**: Lightweight, file-based database with type-safe queries via sqlc
- **Hot Reload**: Development server with automatic rebuild on changes

## Tech Stack

- **Go 1.22+** - Backend language
- **Chi Router** - Lightweight HTTP router
- **templ** - Type-safe HTML templating
- **HTMX 2.0** - Frontend interactivity (no build step)
- **Tailwind CSS** - Utility-first CSS framework
- **SQLite** - Database
- **sqlc** - Type-safe SQL queries
- **goose** - Database migrations
- **Air** - Hot reload for development
- **goth + gorilla/sessions** - GitHub OAuth

## Quick Start

### Prerequisites

- Go 1.22 or later
- Node.js (for Tailwind CSS, optional)

### Installation

1. Clone the repository and install tools:

```bash
make install-tools
```

2. Copy the environment file and configure:

```bash
cp .env.example .env
# Edit .env with your GitHub OAuth credentials
```

3. Set up the database and generate code:

```bash
make setup
```

4. Start the development server:

```bash
make dev
```

Visit http://localhost:8080

## Project Structure

```
.
├── cmd/web/main.go           # Application entry point
├── internal/
│   ├── config/               # Environment configuration
│   ├── database/             # Database connection & queries
│   ├── handlers/             # HTTP handlers
│   ├── middleware/           # Auth & logging middleware
│   └── services/             # Business logic layer
├── views/
│   ├── layout/               # Base HTML layout
│   ├── pages/                # Full page templates
│   ├── partials/             # HTMX fragment templates
│   └── components/           # Reusable UI components
├── static/css/               # Stylesheets
├── .air.toml                 # Hot reload configuration
├── sqlc.yaml                 # sqlc configuration
└── Makefile                  # Build commands
```

## Configuration

The application is configured via environment variables. See `.env.example` for all options:

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | 8080 |
| `HOST` | Server host | localhost |
| `DATABASE_URL` | SQLite database path | ./data/app.db |
| `SESSION_SECRET` | Session encryption key | (required in prod) |
| `GITHUB_CLIENT_ID` | GitHub OAuth client ID | |
| `GITHUB_CLIENT_SECRET` | GitHub OAuth secret | |
| `GITHUB_CALLBACK_URL` | OAuth callback URL | http://localhost:8080/auth/github/callback |
| `ENV` | Environment (development/production) | development |

## GitHub OAuth Setup

1. Go to [GitHub Developer Settings](https://github.com/settings/developers)
2. Create a new OAuth App
3. Set the callback URL to `http://localhost:8080/auth/github/callback`
4. Copy the Client ID and Secret to your `.env` file

## HATEOAS Design

All resources return hypermedia links following HATEOAS principles:

### Post Resource

```json
{
  "id": 1,
  "title": "Hello World",
  "content": "...",
  "_links": {
    "self": {"href": "/posts/1", "method": "GET"},
    "collection": {"href": "/posts", "method": "GET"},
    "author": {"href": "/users/1", "method": "GET"},
    "edit": {"href": "/posts/1/edit", "method": "GET"},
    "delete": {"href": "/posts/1", "method": "DELETE"}
  }
}
```

### Post Collection

```json
{
  "posts": [...],
  "pagination": {
    "page": 1,
    "per_page": 10,
    "total": 42,
    "total_pages": 5
  },
  "_links": {
    "self": {"href": "/posts?page=1"},
    "first": {"href": "/posts?page=1"},
    "prev": null,
    "next": {"href": "/posts?page=2"},
    "last": {"href": "/posts?page=5"},
    "create": {"href": "/posts/new", "method": "GET"}
  }
}
```

## Make Commands

| Command | Description |
|---------|-------------|
| `make dev` | Start development server with hot reload |
| `make build` | Build production binary |
| `make run` | Run the application |
| `make test` | Run tests |
| `make generate` | Generate templ and sqlc code |
| `make migrate-up` | Run database migrations |
| `make migrate-down` | Rollback last migration |
| `make css` | Build Tailwind CSS |
| `make setup` | Full setup for new developers |

## Development

### Adding a New Resource

1. Add database schema to `internal/database/schema.sql`
2. Add queries to `internal/database/queries.sql`
3. Run `make sqlc` to generate Go code
4. Create service in `internal/services/`
5. Create handler in `internal/handlers/`
6. Add templates in `views/`
7. Register routes in `cmd/web/main.go`

### Running Tests

```bash
make test
```

### Database Migrations

Create a new migration:

```bash
make migrate-create
```

Run migrations:

```bash
make migrate-up
```

## Production Deployment

1. Build the binary:

```bash
make build
```

2. Set production environment variables:

```bash
export ENV=production
export SESSION_SECRET=<strong-random-key>
export GITHUB_CLIENT_ID=<your-client-id>
export GITHUB_CLIENT_SECRET=<your-secret>
```

3. Run migrations:

```bash
make migrate-up
```

4. Start the server:

```bash
./bin/hateoas-app
```

## License

MIT License - see LICENSE file for details.
