package handler

import (
	"encoding/json"
	"log"
	"net/http"
)

// HealthResponse defines the structure of the JSON response
// returned by the HealthHandler.
type HealthResponse struct {
	Status string `json:"status"` // Application health status in JSON.
}

// HealthHandler handles requests to the /health endpoint.
func HealthHandler(w http.ResponseWriter, r *http.Request) {

	// Set the response Content-Type to indicate that we're returning JSON.
	w.Header().Set("Content-Type", "application/json")

	// Create the response data with the current application status.
	response := HealthResponse{
		Status: "ok",
	}

	// Encode the response struct as JSON and write it to the HTTP response.
	if err := json.NewEncoder(w).Encode(response); err != nil {

		// Log the encoding error for debugging.
		log.Printf("Error in the health handler: %v", err)
		return
	}
}
