package router

import (
	"net/http"

	"github.com/utkarshIsAProgrammer/go_tasks/internal/handler"
)

// New creates and configures the application's HTTP router.
// It returns a ServeMux that handles incoming HTTP requests.
func New() *http.ServeMux {

	// Create a new HTTP request multiplexer (router).
	mux := http.NewServeMux()

	// Register the HealthHandler for GET requests to /health.
	// Unsupported methods for this path automatically receive 405.
	mux.HandleFunc("GET /health", handler.HealthHandler)

	// Register the AboutHandler for GET requests to /about.
	// Unsupported methods for this path automatically receive 405.
	mux.HandleFunc("GET /about", handler.AboutHandler)

	// Return the configured router to the application.
	return mux
}
