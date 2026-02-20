package XServer

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	XServerContext "Translator/XServer/Context"

	"github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

type Middleware func(http.Handler) http.Handler

// PanicHandler implements the httprouter.PanicHandler signature
func (s *TranslationServer) PanicHandler(w http.ResponseWriter, r *http.Request, err interface{}) {
	log.Err(fmt.Errorf("%v", err)).Msg("Panic in handler")
	s.WebResponseServerError(w, "panic")
}

// SetRESTHeaders is a middleware that sets headers for REST API responses
func (s *TranslationServer) SetRESTHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, V1Header) {
			// already added in GlobalOPTIONS hanlder
			if r.Method != "OPTIONS" {
				// minimum required header that applys to both options and non-options requests
				w.Header().Set("Access-Control-Allow-Origin", "*")

				// Added these for convention purposes
				// These headers are not needed for non-options requests
				w.Header().Set("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
				w.Header().Set("Access-Control-Max-Age", "3600")
				w.Header().Set("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")
			}

			// Default content type for all REST API responses
			w.Header().Set("Content-Type", "application/json")
		}

		next.ServeHTTP(w, r)
	})
}

// CheckContentType is a middleware that checks if the Content-Type header is set to application/json
// for requests that start with the V1Header path prefix.
// If the Content-Type is not set correctly, it returns a 415 Unsupported Media Type error and logs the error,
// Otherwise, it passes the request to the next handler.
// parameters :  - next: the next http.Handler in the chain
// returns :- http.Handler that checks the Content-Type header
func (s *TranslationServer) CheckContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, V1Header) && (r.Method == "POST" || r.Method == "PUT" || r.Method == "PATCH") {
			contentType := strings.TrimSpace(r.Header.Get("Content-Type"))
			if !strings.HasPrefix(contentType, "application/json") && !strings.HasPrefix(contentType, "multipart/form-data") {
				log.Error().Msgf("Invalid Content-Type: %s. Expected application/json", contentType)
				http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// chain applies multiple middleware to a http.Handler in the order they are passed
func chain(h http.Handler, middlewares ...Middleware) http.Handler {
	// Apply middleware in reverse order so that the first middleware
	// in the argument list is the outermost wrapper
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}

// Use can be used as a method on your server struct
func (s *TranslationServer) Use(handler http.Handler, middlewares ...Middleware) http.Handler {
	return chain(handler, middlewares...)
}

// SetRequestContext is a middleware that adds context data to each request
// including the user email (currently set to "system"), request path.
// This context data can be accessed in handlers using the RequestContextKey.
// After authentication middleware is implemented, the user email will be populated with the actual value.
func (s *TranslationServer) SetRequestContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctxData := &XServerContext.RequestContextData{
			UserEmailAddress: "system", // Change this to the actual user email once the AuthMiddleware is implemented
			RequestPath:      r.URL.Path,
		}
		ctx := context.WithValue(r.Context(), XServerContext.RequestContextKey, ctxData)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// MetricsMiddleware wraps HTTP handlers to record API performance metrics
func (s *TranslationServer) MetricsMiddleware(handler httprouter.Handle) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
		// Skip metrics for health checks and metrics endpoint itself
		if r.URL.Path == "/metrics" || r.URL.Path == "/health" || r.URL.Path == "/ready" {
			handler(w, r, ps)
			return
		}
		// Add log at request start
		log.Debug().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Msg("API call started")

		// Extract client information from request context or headers
		clientID := r.Header.Get("X-Client-ID")
		// if clientID == "" {
		// 	clientID = "unknown"
		// }

		subClientID := r.Header.Get("X-SubClient-ID")
		// if subClientID == "" {
		// 	subClientID = "unknown"
		// }

		// Get operation name from route
		operation := strings.ReplaceAll(r.URL.Path, "/", "_")
		if operation == "" {
			operation = "root"
		}
		operation = r.Method + operation

		// Start performance timer
		var perfTimer interface{}
		if s.metricsCollector != nil && metricsEnabled && apiPerformanceMetricsEnabled {
			perfTimer = s.metricsCollector.StartServicePerformanceTimer(
				"api_call",
				"http",
				operation,
				clientID,
				subClientID,
				"", // No language code for general API calls
				"", // No model for general API calls
			)
			log.Debug().
				Str("operation", operation).
				Str("client_id", clientID).
				Str("subclient_id", subClientID).
				Msg("API metrics timer started")
		}

		// Create a custom response writer to capture status code
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Call the actual handler
		handler(rw, r, ps)

		// Record service performance
		if perfTimer != nil {
			s.metricsCollector.RecordServicePerformance(perfTimer)
		}

		// Log API call
		log.Debug().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Str("client_id", clientID).
			Str("subclient_id", subClientID).
			Int("status", rw.statusCode).
			Msg("API call completed")
	}
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
