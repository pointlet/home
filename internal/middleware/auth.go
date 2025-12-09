// Package middleware provides HTTP middleware for the application.
package middleware

import (
	"context"
	"net/http"

	"github.com/example/hateoas-app/internal/database"
	"github.com/gorilla/sessions"
)

// contextKey is a custom type for context keys to avoid collisions.
type contextKey string

const (
	// UserContextKey is the key for storing the current user in request context.
	UserContextKey contextKey = "user"
	// SessionContextKey is the key for storing the session in request context.
	SessionContextKey contextKey = "session"
)

// Auth provides authentication middleware.
type Auth struct {
	store   sessions.Store
	queries *database.Queries
	name    string
}

// NewAuth creates a new Auth middleware instance.
func NewAuth(store sessions.Store, queries *database.Queries, sessionName string) *Auth {
	return &Auth{
		store:   store,
		queries: queries,
		name:    sessionName,
	}
}

// LoadUser is middleware that loads the current user from the session.
// It always continues to the next handler, but sets the user in context if logged in.
// Use RequireAuth for routes that require authentication.
func (a *Auth) LoadUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := a.store.Get(r, a.name)
		if err != nil {
			// Invalid session cookie - clear it and continue
			session, _ = a.store.New(r, a.name)
		}

		// Store session in context for later use
		ctx := context.WithValue(r.Context(), SessionContextKey, session)

		// Check if user is logged in
		userID, ok := session.Values["user_id"].(int64)
		if ok && userID > 0 {
			// Load user from database
			user, err := a.queries.GetUserByID(ctx, userID)
			if err == nil {
				ctx = context.WithValue(ctx, UserContextKey, &user)
			} else {
				// User no longer exists - clear session
				delete(session.Values, "user_id")
				session.Save(r, w)
			}
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireAuth is middleware that requires the user to be authenticated.
// It redirects to the login page if not authenticated.
func (a *Auth) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := GetUser(r.Context())
		if user == nil {
			// Store the original URL to redirect back after login
			session := GetSession(r.Context())
			if session != nil {
				session.Values["redirect_after_login"] = r.URL.String()
				session.Save(r, w)
			}

			// Check if this is an HTMX request
			if r.Header.Get("HX-Request") == "true" {
				// For HTMX requests, use HX-Redirect header
				w.Header().Set("HX-Redirect", "/auth/github")
				w.WriteHeader(http.StatusUnauthorized)
				return
			}

			// Regular request - redirect to login
			http.Redirect(w, r, "/auth/github", http.StatusSeeOther)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// RequireAuthFunc is a function wrapper for RequireAuth middleware.
// Useful for inline use with chi router.
func (a *Auth) RequireAuthFunc(next http.HandlerFunc) http.HandlerFunc {
	return a.RequireAuth(next).ServeHTTP
}

// GetUser retrieves the current user from the request context.
// Returns nil if no user is logged in.
func GetUser(ctx context.Context) *database.User {
	user, ok := ctx.Value(UserContextKey).(*database.User)
	if !ok {
		return nil
	}
	return user
}

// GetSession retrieves the session from the request context.
func GetSession(ctx context.Context) *sessions.Session {
	session, ok := ctx.Value(SessionContextKey).(*sessions.Session)
	if !ok {
		return nil
	}
	return session
}

// IsAuthenticated checks if a user is logged in.
func IsAuthenticated(ctx context.Context) bool {
	return GetUser(ctx) != nil
}

// MustGetUser retrieves the current user from context or panics.
// Only use in handlers protected by RequireAuth middleware.
func MustGetUser(ctx context.Context) *database.User {
	user := GetUser(ctx)
	if user == nil {
		panic("MustGetUser called without authenticated user")
	}
	return user
}
