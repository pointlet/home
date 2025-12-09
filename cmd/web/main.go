// Package main is the entry point for the HATEOAS web application.
// It sets up the router, middleware, and starts the HTTP server.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/hateoas-app/internal/config"
	"github.com/example/hateoas-app/internal/database"
	"github.com/example/hateoas-app/internal/handlers"
	"github.com/example/hateoas-app/internal/middleware"
	"github.com/example/hateoas-app/internal/services"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/gorilla/sessions"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if present (development)
	_ = godotenv.Load()

	// Load configuration
	cfg := config.Load()

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Printf("WARNING: Configuration validation: %v", err)
		if cfg.IsProduction {
			log.Fatal("Invalid configuration in production")
		}
	}

	// Connect to database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize schema (development only - use migrations in production)
	if cfg.IsDev {
		if err := database.InitSchema(db); err != nil {
			log.Fatalf("Failed to initialize schema: %v", err)
		}
	}

	// Create database queries
	queries := database.New(db)

	// Create session store with secure cookie settings
	store := sessions.NewCookieStore([]byte(cfg.SessionSecret))
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7, // 7 days
		HttpOnly: true,
		Secure:   cfg.IsProduction, // Secure cookies in production (HTTPS only)
		SameSite: http.SameSiteLaxMode,
	}

	// Create services
	authService := services.NewAuthService(queries)
	postService := services.NewPostService(queries, cfg.BaseURL)

	// Create auth middleware
	authMiddleware := middleware.NewAuth(store, queries, cfg.SessionName)

	// Create handlers
	homeHandler := handlers.NewHomeHandler()
	authHandler := handlers.NewAuthHandler(authService, store, cfg.SessionName, cfg)
	postsHandler := handlers.NewPostsHandler(postService)

	// Create router
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(chimw.Compress(5))

	// Load user from session for all routes
	r.Use(authMiddleware.LoadUser)

	// Serve static files
	fileServer := http.FileServer(http.Dir("static"))
	r.Handle("/static/*", http.StripPrefix("/static/", fileServer))

	// Health check endpoint
	r.Get("/health", homeHandler.HealthCheck)

	// Public routes
	r.Get("/", homeHandler.Index)

	// Authentication routes
	r.Route("/auth", func(r chi.Router) {
		// GitHub OAuth
		r.Get("/github", authHandler.BeginAuth)
		r.Get("/github/callback", authHandler.Callback)

		// Logout
		r.Post("/logout", authHandler.Logout)

		// Current user info
		r.Get("/me", authHandler.CurrentUser)
	})

	// Posts routes (public read, protected write)
	r.Route("/posts", func(r chi.Router) {
		// Public routes
		r.Get("/", postsHandler.List)
		r.Get("/{id}", postsHandler.Show)

		// Protected routes - require authentication
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware.RequireAuth)

			r.Get("/new", postsHandler.New)
			r.Post("/", postsHandler.Create)
			r.Get("/{id}/edit", postsHandler.Edit)
			r.Put("/{id}", postsHandler.Update)
			r.Delete("/{id}", postsHandler.Delete)
		})
	})

	// Create HTTP server with timeouts
	server := &http.Server{
		Addr:         cfg.Address(),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Starting server on %s", cfg.Address())
		log.Printf("Environment: %s", cfg.Env)
		if cfg.IsDev {
			log.Printf("Development mode - visit http://%s", cfg.Address())
		}

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Create shutdown context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown server gracefully
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown error: %v", err)
	}

	log.Println("Server stopped")
}
