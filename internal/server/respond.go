package server

import (
	"encoding/json"
	"net/http"
)

// writeJSON writes the given value as a JSON response with the specified HTTP status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json") // Set the Content-Type header to application/json
	w.WriteHeader(status)                              // Write the HTTP status code to the response
	enc := json.NewEncoder(w)                          // Create a new JSON encoder that writes to the response writer
	enc.SetIndent("", "  ")                            // Set indentation for the JSON output for better readability
	// Encode the value as JSON and write it to the response
	if err := enc.Encode(v); err != nil {
		http.Error(w, "Failed to encode JSON response", http.StatusInternalServerError)
	}
}

// writeError writes an error message as a JSON response with the specified HTTP status code.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
