package handlers

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/example/hateoas-app/views/pages"
)

// HomeHandler handles the home page.
type HomeHandler struct{}

// NewHomeHandler creates a new HomeHandler.
func NewHomeHandler() *HomeHandler {
	return &HomeHandler{}
}

// Index displays the home page.
// GET /
func (h *HomeHandler) Index(w http.ResponseWriter, r *http.Request) {
	component := pages.Home()
	templ.Handler(component).ServeHTTP(w, r)
}

// HealthCheck returns a simple health check response.
// GET /health
func (h *HomeHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
