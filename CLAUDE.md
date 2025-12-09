# CLAUDE.md - Project Documentation for Claude

This document provides context for Claude to understand and work with this codebase effectively.

## Project Overview

This is a **Go HATEOAS web application** that demonstrates Hypermedia as the Engine of Application State (HATEOAS) principles. It serves HTML responses with embedded hypermedia links, allowing clients to discover and navigate the API through the responses themselves.

## Architecture

### Layer Responsibilities

1. **Handlers** (`internal/handlers/`) - HTTP request handling, input validation, response rendering
2. **Services** (`internal/services/`) - Business logic, HATEOAS link generation
3. **Database** (`internal/database/`) - Data access via sqlc-generated code
4. **Views** (`views/`) - templ templates for HTML rendering

### Key Design Decisions

1. **HATEOAS over REST**: Resources include `_links` with discoverable actions and navigation
2. **Server-rendered HTML**: Using templ + HTMX instead of JSON API + SPA
3. **Type-safe SQL**: sqlc generates Go code from SQL queries
4. **Session-based auth**: Cookies instead of JWT for simpler web app UX

## Code Patterns

### Handler Pattern

```go
func (h *PostsHandler) Show(w http.ResponseWriter, r *http.Request) {
    // 1. Parse request
    id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

    // 2. Get current user (for ownership links)
    var userID *int64
    if user := middleware.GetUser(r.Context()); user != nil {
        userID = &user.ID
    }

    // 3. Call service
    post, err := h.postService.GetPost(r.Context(), id, userID)

    // 4. Handle HTMX partial vs full page
    if r.Header.Get("HX-Request") == "true" {
        component := partials.PostDetail(post)
        templ.Handler(component).ServeHTTP(w, r)
        return
    }

    // 5. Render full page
    component := pages.PostShow(post)
    templ.Handler(component).ServeHTTP(w, r)
}
```

### HATEOAS Link Generation

Links are generated in the service layer based on:
- The resource itself (self, collection)
- The current user's permissions (edit, delete only if owner)
- Pagination state (prev, next, first, last)

### templ Template Pattern

```go
templ PostCard(post *services.Post) {
    <article id={ fmt.Sprintf("post-%d", post.ID) }>
        <h2>
            <a
                href={ templ.SafeURL(post.Links.Self.Href) }
                hx-get={ post.Links.Self.Href }
                hx-target="#posts-container"
                hx-swap="innerHTML"
            >
                { post.Title }
            </a>
        </h2>
        // ... rest of template
    </article>
}
```

## Common Tasks

### Adding a New Route

1. Add handler method in `internal/handlers/`
2. Register route in `cmd/web/main.go`
3. Add templates as needed

### Adding a Database Query

1. Add SQL to `internal/database/queries.sql`
2. Run `make sqlc` to regenerate
3. Use in service layer

### Modifying Templates

1. Edit `.templ` files in `views/`
2. Run `make templ` or `make generate`
3. Templates are type-checked at compile time

## Testing

```bash
make test
```

Tests are organized by package:
- `internal/services/` - Unit tests for business logic
- `internal/handlers/` - Integration tests with httptest

## Environment

- Development: `ENV=development` enables auto-schema init, debug logging
- Production: `ENV=production` requires OAuth credentials, secure cookies

## File Naming Conventions

- Handlers: `{resource}.go` (e.g., `posts.go`, `auth.go`)
- Services: `{resource}.go` (e.g., `posts.go`)
- Templates: `{purpose}.templ` (e.g., `posts.templ`, `pagination.templ`)

## Important Notes

1. **Generated files**: Don't edit `*_templ.go` files - they're generated from `.templ`
2. **sqlc**: The db.go file is included inline since sqlc generate requires tools not in this environment
3. **CSS**: Run `make css` after template changes if adding new Tailwind classes
4. **Auth**: Protected routes use `authMiddleware.RequireAuth` wrapper
