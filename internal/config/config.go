// Package config provides environment-based configuration for the application.
// It loads settings from environment variables with sensible defaults for development.
package config

import (
	"os"
	"strconv"
)

// Config holds all application configuration values.
// Values are loaded from environment variables at startup.
type Config struct {
	// Server settings
	Port    int
	Host    string
	BaseURL string

	// Database
	DatabaseURL string

	// Session
	SessionSecret string
	SessionName   string

	// GitHub OAuth
	GitHubClientID     string
	GitHubClientSecret string
	GitHubCallbackURL  string

	// Environment
	Env         string
	IsDev       bool
	IsProduction bool
}

// Load reads configuration from environment variables.
// It provides sensible defaults for development environments.
func Load() *Config {
	env := getEnv("ENV", "development")

	return &Config{
		// Server
		Port:    getEnvInt("PORT", 8080),
		Host:    getEnv("HOST", "localhost"),
		BaseURL: getEnv("BASE_URL", "http://localhost:8080"),

		// Database
		DatabaseURL: getEnv("DATABASE_URL", "./data/app.db"),

		// Session - IMPORTANT: Change in production!
		SessionSecret: getEnv("SESSION_SECRET", "dev-secret-change-me"),
		SessionName:   getEnv("SESSION_NAME", "hateoas_session"),

		// GitHub OAuth
		GitHubClientID:     getEnv("GITHUB_CLIENT_ID", ""),
		GitHubClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),
		GitHubCallbackURL:  getEnv("GITHUB_CALLBACK_URL", "http://localhost:8080/auth/github/callback"),

		// Environment
		Env:          env,
		IsDev:        env == "development",
		IsProduction: env == "production",
	}
}

// getEnv retrieves an environment variable or returns a default value.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt retrieves an environment variable as an integer or returns a default.
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

// Address returns the full address string for the HTTP server.
func (c *Config) Address() string {
	return c.Host + ":" + strconv.Itoa(c.Port)
}

// Validate checks that required configuration values are set.
// Returns an error if critical values are missing in production.
func (c *Config) Validate() error {
	// In production, we require OAuth credentials
	if c.IsProduction {
		if c.GitHubClientID == "" || c.GitHubClientSecret == "" {
			return ErrMissingOAuthCredentials
		}
		if c.SessionSecret == "dev-secret-change-me" {
			return ErrInsecureSessionSecret
		}
	}
	return nil
}

// Configuration errors
type ConfigError string

func (e ConfigError) Error() string { return string(e) }

const (
	ErrMissingOAuthCredentials = ConfigError("GitHub OAuth credentials are required in production")
	ErrInsecureSessionSecret   = ConfigError("session secret must be changed in production")
)
