package XServer

import (
	"encoding/json"
	"net/http"

	"github.com/rs/zerolog/log"
)

// Helper function to write JSON responses
// writeJSON writes a JSON response to the provided http.ResponseWriter.
// If an error occurs during JSON encoding, it logs the error and sends an internal server error response.
// Parameters:
//   - w: The http.ResponseWriter to write the response to.
//   - status: The HTTP status code to set for the response.
//   - data: The data to encode as JSON and include in the response.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Error().Err(err).Msg("Error encoding JSON response")
		http.Error(w, "Failed to write response", http.StatusInternalServerError)
	}
}

// APIErrorResponse represents the API output for an error response
type APIErrorResponse struct {
	Error   string      `json:"error"`
	Details ErrorDetail `json:"details"`
}

// ErrorDetail represents the details of an error response
type ErrorDetail struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

// writeMetricsError writes a metrics error response using the existing WebErrorResponse format
// This matches the acceptance criteria format exactly
func writeMetricsError(w http.ResponseWriter, error string, message string, details []WebErrorDetail, statusCode int) {
	response := WebErrorResponse{
		Error:   error,
		Message: message,
		Details: details,
	}
	writeJSON(w, statusCode, response)
}
