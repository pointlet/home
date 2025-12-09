// Package handlers provides HTTP handlers for the application.
package handlers

import (
	"fmt"
	"log"
	"net/http"

	"github.com/example/hateoas-app/internal/config"
	"github.com/example/hateoas-app/internal/middleware"
	"github.com/example/hateoas-app/internal/services"
	"github.com/gorilla/sessions"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/github"
)

// AuthHandler handles authentication routes.
type AuthHandler struct {
	authService *services.AuthService
	store       sessions.Store
	sessionName string
	config      *config.Config
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(
	authService *services.AuthService,
	store sessions.Store,
	sessionName string,
	cfg *config.Config,
) *AuthHandler {
	// Configure goth with GitHub provider
	goth.UseProviders(
		github.New(
			cfg.GitHubClientID,
			cfg.GitHubClientSecret,
			cfg.GitHubCallbackURL,
			"user:email", // Request email scope
		),
	)

	// Configure gothic to use our session store
	gothic.Store = store

	return &AuthHandler{
		authService: authService,
		store:       store,
		sessionName: sessionName,
		config:      cfg,
	}
}

// BeginAuth initiates the GitHub OAuth flow.
// GET /auth/github
func (h *AuthHandler) BeginAuth(w http.ResponseWriter, r *http.Request) {
	// Check if already logged in
	if middleware.IsAuthenticated(r.Context()) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// Start OAuth flow - gothic handles the provider from the URL
	gothic.BeginAuthHandler(w, r)
}

// Callback handles the OAuth callback from GitHub.
// GET /auth/github/callback
func (h *AuthHandler) Callback(w http.ResponseWriter, r *http.Request) {
	// Complete the OAuth flow
	gothUser, err := gothic.CompleteUserAuth(w, r)
	if err != nil {
		log.Printf("OAuth callback error: %v", err)
		http.Error(w, "Authentication failed", http.StatusUnauthorized)
		return
	}

	// Find or create user in our database
	user, err := h.authService.FindOrCreateUser(r.Context(), gothUser)
	if err != nil {
		log.Printf("Failed to create/update user: %v", err)
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	// Create session
	session, err := h.store.Get(r, h.sessionName)
	if err != nil {
		// Invalid session - create new one
		session, _ = h.store.New(r, h.sessionName)
	}

	// Store user ID in session
	session.Values["user_id"] = user.ID

	// Get redirect URL from session (set before OAuth redirect)
	redirectURL := "/"
	if redirect, ok := session.Values["redirect_after_login"].(string); ok && redirect != "" {
		redirectURL = redirect
		delete(session.Values, "redirect_after_login")
	}

	// Save session
	if err := session.Save(r, w); err != nil {
		log.Printf("Failed to save session: %v", err)
		http.Error(w, "Failed to create session", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

// Logout logs out the current user.
// POST /auth/logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	session, err := h.store.Get(r, h.sessionName)
	if err == nil {
		// Clear all session values
		session.Values = make(map[interface{}]interface{})
		session.Options.MaxAge = -1 // Delete the cookie
		session.Save(r, w)
	}

	// Also clear gothic's session
	gothic.Logout(w, r)

	// Check if this is an HTMX request
	if r.Header.Get("HX-Request") == "true" {
		// Use HX-Redirect for full page refresh
		w.Header().Set("HX-Redirect", "/")
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// CurrentUser returns information about the current user.
// GET /auth/me
func (h *AuthHandler) CurrentUser(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r.Context())
	if user == nil {
		http.Error(w, "Not authenticated", http.StatusUnauthorized)
		return
	}

	// Return user info (could be JSON or HTML based on Accept header)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<div class="user-info">
		<img src="%s" alt="%s" class="avatar">
		<span>%s</span>
	</div>`, user.AvatarURL.String, user.Username, user.Username)
}
