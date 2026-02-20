package XServer

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

var (
	ErrCustomDuplicateEntry = errors.New("duplicate entry")
	// Add other custom errors types that are not GORM and MySQL errors
)

const (
	// Define API error Response types
	ErrMsgBadRequest   = "Bad Request"
	ErrMsgNotFound     = "Not Found"
	ErrMsgIntServerErr = "Internal Server Error"
	ErrMsgConflictErr  = "Conflict Error"
)

const (
	// Define DB error types
	ErrDefault = iota
	ErrRecordNotFound
	ErrDuplicateEntry
	ErrForeignKeyViolation
)

// errorResponse represents the structure of the error response.
type ErrorResponse struct {
	Error   string      `json:"error"`
	Details interface{} `json:"details"`
}

// Description:
// writeJSON writes a JSON response with the given status, data, and headers.
//
// Parameters:
// - ctx: The context for the operation, with a timeout of 3 seconds.
// - w: The http.ResponseWriter to write the response to.
// - status: The HTTP status code to set for the response.
// - data: The data to encode as JSON.
// - headers: Additional headers to include in the response.
func (ts *TranslationServer) writeJSON(ctx context.Context, w http.ResponseWriter, status int, data interface{}, headers http.Header) error {
	const DefaultTimeout = 10 * time.Second
	ctx, cancel := context.WithTimeout(ctx, DefaultTimeout)
	defer cancel()

	jsonResponse, err := json.Marshal(data)
	if err != nil {
		log.Error().Err(err).Msg("Failed to format JSON response")
		return err
	}

	for key, value := range headers {
		w.Header()[key] = value
	}
	w.Header().Set("Content-Type", "application/json")

	select {
	case <-ctx.Done():
		log.Error().Msg("Write JSON operation timed out")
		return ctx.Err()
	default:
		w.WriteHeader(status)
		_, writeErr := w.Write(jsonResponse)
		if writeErr != nil {
			log.Error().Err(writeErr).Msg("Failed to write JSON response")
			return writeErr
		}
	}
	return nil
}

// Description:
// errorResponse sends a JSON response with the specified error message, details, and status code.
//
// Parameters:
// - ctx: The context for the operation.
// - w: The http.ResponseWriter to write the response to.
// - err: The error message to include in the response.
// - details: Additional details about the error.
// - statusCode: The HTTP status code to set for the response.
func (ts *TranslationServer) errorResponse(ctx context.Context, w http.ResponseWriter, errMsg string, details interface{}, statusCode int) {
	// If details is an error type, convert it to string
	if err, ok := details.(error); ok {
		details = err.Error()
	}

	if err := ts.writeJSON(ctx, w, statusCode, ErrorResponse{
		Error:   errMsg,
		Details: details,
	}, nil); err != nil {
		log.Error().Err(err).Msg("Could not send error response")
		w.WriteHeader(http.StatusInternalServerError)
	}
}

// Description:
// badRequestResponse sends a 400 Bad Request response with the specified error message.
//
// Parameters:
// - ctx: The context for the operation.
// - writer: The http.ResponseWriter to write the response to.
// - err: The error that occurred.
func (ts *TranslationServer) badRequestResponse(ctx context.Context, w http.ResponseWriter, details interface{}) {
	ts.errorResponse(ctx, w, ErrMsgBadRequest, details, http.StatusBadRequest)
}

// Description:
// notFoundResponse sends a 404 Not Found response indicating the requested resource could not be found.
//
// Parameters:
// - ctx: The context for the operation.
// - writer: The http.ResponseWriter to write the response to.
// - err: The error that occurred.
func (ts *TranslationServer) notFoundResponse(ctx context.Context, w http.ResponseWriter, details interface{}) {
	ts.errorResponse(ctx, w, ErrMsgNotFound, details, http.StatusNotFound)
}

// Description:
// internalServerErrorResponse sends a 500 Internal Server Error response with the specified error message.
//
// Parameters:
// - ctx: The context for the operation.
// - writer: The http.ResponseWriter to write the response to.
// - err: The error that occurred.
func (ts *TranslationServer) internalServerErrorResponse(ctx context.Context, w http.ResponseWriter, details interface{}) {
	ts.errorResponse(ctx, w, ErrMsgIntServerErr, details, http.StatusInternalServerError)
}

// Description:
// conflictResponse sends a 409 Conflict error response.
//
// Parameters:
// - ctx: The context for the operation.
// - w: The http.ResponseWriter to write the response to.
// - details: Additional details about the error.
func (ts *TranslationServer) conflictResponse(ctx context.Context, w http.ResponseWriter, details interface{}) {
	ts.errorResponse(ctx, w, ErrMsgConflictErr, details, http.StatusConflict)
}

// DBError represents a structured database error with a custom error type.
type DBError struct {
	Type int   // Custom error type e.g 0 = ErrDefault, 1 = ErrRecordNotFound ...
	Err  error // Original Error from the driver
}

// Error implements the error interface for DBError
func (e *DBError) Error() string {
	if e.Err != nil {
		log.Error().
			Err(e.Err).
			Msg("Database error occurred")
		return e.Err.Error()
	}

	// Log for the case where there's no underlying error
	log.Error().
		Msg("Unknown database error")
	return "unknown database error"
}

// Unwrap allows errors to expose their underlying cause
func (e *DBError) Unwrap() error {
	return e.Err
}

// Description:
// ParseError parses a given error and maps it to a custom DBError type.
//
// Parameters:
// - err: The error to parse.
//
// Returns:
// - A pointer to a DBError struct containing the mapped error type.
func ParseError(err error) *DBError {
	if err == nil {
		return nil
	}

	// GORM and Custom Errors
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return &DBError{Type: ErrRecordNotFound, Err: err}
	case errors.Is(err, ErrCustomDuplicateEntry):
		return &DBError{Type: ErrDuplicateEntry, Err: err}
	}

	// Handle MySQL-specific error codes
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		switch mysqlErr.Number {
		case 1062:
			return &DBError{Type: ErrDuplicateEntry, Err: err}
		case 1451, 1452:
			return &DBError{Type: ErrForeignKeyViolation, Err: err}
		default:
			return &DBError{Type: ErrDefault, Err: err}
		}
	}
	return &DBError{Type: ErrDefault, Err: err}
}
