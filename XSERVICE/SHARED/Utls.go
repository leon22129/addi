package shared

import (
	"net/http"

	"github.com/google/uuid"
)

// GetUUID returns  a UUID version 4 string
func GetUUID() string {
	return uuid.New().String()
}

// Set  all the common http headers for APIs
func SetCommonHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Max-Age", "3600")
	w.Header().Set("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")
	w.Header().Set("Content-Type", "application/json")
}
