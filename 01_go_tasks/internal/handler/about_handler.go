package handler

import (
	"encoding/json"
	"log"
	"net/http"
)

// AboutResponse defines the structure of the JSON response
// returned by the AboutHandler.
type AboutResponse struct {
	Name        string `json:"name"`        // Application name in JSON.
	Version     string `json:"version"`     // Application version in JSON.
	Description string `json:"description"` // Short description of the application.
}

// AboutHandler handles requests to the /about endpoint.
func AboutHandler(w http.ResponseWriter, r *http.Request) {

	// Set the response Content-Type to indicate that we're returning JSON.
	w.Header().Set("Content-Type", "application/json")

	// Create the response data containing application information.
	response := AboutResponse{
		Name:        "Go tasks",
		Version:     "1.0.0",
		Description: "A REST Api for managing tasks",
	}

	// Encode the response struct as JSON and write it to the HTTP response.
	// Encode automatically writes the JSON data to ResponseWriter.
	if err := json.NewEncoder(w).Encode(response); err != nil {

		// Log the encoding error for debugging.
		log.Printf("Error in the about handler: %v", err)
		return
	}
}
