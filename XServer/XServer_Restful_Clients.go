package XServer

import (
	"Translator/XSERVICE/CONFIG"
	"Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"fmt"
	"net/http"
	"strings"

	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

// CONFIG.Client
// Client

// ClientCreateRequest represents the request structure for creating a new client.
type ClientCreateRequest struct {
	ClientName string `json:"name" validate:"required,entity_valid_name,max_trimmed=100"`
}

// ClientUpdateRequest represents the request structure for updating an existing client.
type ClientUpdateRequest struct {
	ClientName string `json:"name" validate:"required,entity_valid_name,max_trimmed=100"`
}

// ClientResponse represents the response structure for client-related operations.
type ClientResponse struct {
	ID         string `json:"id"`
	ClientName string `json:"name"`
}

// Rest_Client_Get retrieves a specific client by their ID.
// It performs ID validation and handles various error scenarios including:
// - Invalid UUID format
// - Record not found
// - Server errors
//
// Parameters:
// - w: The http.ResponseWriter to write the response to.
// - r: The incoming http.Request
// - params: Parameters returned by the router
func (s *TranslationServer) Rest_Client_Get(w http.ResponseWriter, r *http.Request, params router.Params) {
	id := params.ByName("Id")

	if err := s.Validate.Var(id, "uuid4"); err != nil {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	client, err := DB.GetRecordById[*CONFIG.Client](r.Context(), s.db, id)
	if err != nil {
		log.Err(err).Msg("Failed to get client record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to get client record")
			return
		}
	}

	response := ClientResponse{
		ID:         client.ID,
		ClientName: client.ClientName,
	}
	s.WebResponseOK(w, response)
}

// Rest_Client_List retrieves a paginated and filtered list of clients.
// It supports:
// - Filtering by client_name
// - Ordering by updated_at and client_name
// - Pagination with configurable limits (default: 10, max: 250)
//
// Parameters:
// - w: The http.ResponseWriter to write the response to.
// - r: The incoming http.Request
// - params: Parameters returned by the router
func (s *TranslationServer) Rest_Client_List(w http.ResponseWriter, r *http.Request, params router.Params) {
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{"client_name"},
		AllowedOrderCols:  []string{"updated_at", "client_name"},
		OrderByDefault:    "updated_at DESC",
		MaxLimit:          100,
		DefaultLimit:      10,
	})

	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Failed to parse search parameters for clients")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	clients, total, err := DB.GetRecords[*CONFIG.Client](r.Context(), s.db, parser.WhereClause, parser.OrderByClause, parser.Limit, parser.Offset)
	if err != nil {
		log.Err(err).Msg("Failed to list client records")
		s.WebResponseServerError(w, "Failed to list client records")
		return
	}

	response := WebListResponse{
		Total: total,
		Limit: parser.Limit,
		Page:  parser.Page,
		Data: func() []ClientResponse {
			responses := make([]ClientResponse, len(clients))
			for i, client := range clients {
				responses[i] = ClientResponse{
					ID:         client.ID,
					ClientName: client.ClientName,
				}
			}
			return responses
		}(),
	}
	s.WebResponseOK(w, response)
}

// Rest_Client_Create creates a new client in the system.
// It performs:
// - Request validation
// - Duplicate name checking
// - Database record creation
//
// Parameters:
// - w: The http.ResponseWriter to write the response to.
// - r: The  incoming http.Request
// - params: params returned by the router
func (s *TranslationServer) Rest_Client_Create(w http.ResponseWriter, r *http.Request, params router.Params) {
	var req ClientCreateRequest

	if err := s.WebBindJSONRequest(r, &req); err != nil {
		log.Err(err).Msg("Failed to bind JSON request")
		switch e := err.(type) {
		case *WebMalformedRequestError:
			s.WebResponseMalformedRequest(w, e.Error())
			return
		case *WebFieldValidationErrors:
			s.WebResponseValidationError(w, e.Details)
			return
		default:
			s.WebResponseServerError(w, "Failed to parse JSON request")
			return
		}
	}

	client := &CONFIG.Client{
		ClientName: strings.TrimSpace(req.ClientName),
	}

	if err := DB.CreateRecord(r.Context(), s.db, client); err != nil {
		log.Err(err).Msg("Failed to create client record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Client with name '%s' already exists", req.ClientName))
			return
		default:
			s.WebResponseServerError(w, "Failed to create client record")
			return
		}
	}

	response := ClientResponse{
		ID:         client.ID,
		ClientName: client.ClientName,
	}

	s.WebResponseCreated(w, response)
}

// Rest_Client_Update modifies an existing client's information.
// It performs:
// - UUID validation
// - Request payload validation
// - Existence check
// - Duplicate name validation
// - Record update
//
// Parameters:
// - w: The http.ResponseWriter to write the response to.
// - r: The  incoming http.Request
// - params: params returned by the router
func (s *TranslationServer) Rest_Client_Update(w http.ResponseWriter, r *http.Request, params router.Params) {
	id := params.ByName("Id")
	if err := s.Validate.Var(id, "uuid4"); err != nil {
		log.Err(err).Msg("id must be a valid UUID")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	var req ClientUpdateRequest
	if err := s.WebBindJSONRequest(r, &req); err != nil {
		log.Err(err).Msg("Failed to bind JSON request")
		switch e := err.(type) {
		case *WebMalformedRequestError:
			s.WebResponseMalformedRequest(w, e.Error())
			return
		case *WebFieldValidationErrors:
			s.WebResponseValidationError(w, e.Details)
			return
		default:
			s.WebResponseServerError(w, "Failed to bind JSON request")
			return
		}
	}

	existing, err := DB.GetRecordById[*CONFIG.Client](r.Context(), s.db, id)
	if err != nil {
		log.Err(err).Msg("Failed to update client record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Client with name %s already exists", req.ClientName))
			return
		default:
			s.WebResponseServerError(w, "Failed to update client record")
			return
		}
	}

	existing.ClientName = strings.TrimSpace(req.ClientName)

	updated, err := DB.UpdateRecord(r.Context(), s.db, existing)
	if err != nil {
		log.Err(err).Msg("Failed to update client record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Client with name '%s' already exists", req.ClientName))
			return
		default:
			s.WebResponseServerError(w, "Failed to update Client record")
			return
		}
	}

	response := ClientResponse{
		ID:         updated.ID,
		ClientName: updated.ClientName,
	}

	s.WebResponseOK(w, response)
}

// Rest_Client_Delete performs a soft delete of a client record.
// It performs:
// - UUID validation
// - Existence check
// - Soft deletion of the record
//
// Parameters:
// - w: The http.ResponseWriter to write the response to.
// - r: The  incoming http.Request
// - params: params returned by the router
func (s *TranslationServer) Rest_Client_Delete(w http.ResponseWriter, r *http.Request, params router.Params) {
	id := params.ByName("Id")

	if err := s.Validate.Var(id, "uuid4"); err != nil {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	if err := DB.DeleteRecord[*CONFIG.Client](r.Context(), s.db, id); err != nil {
		log.Err(err).Msg("Failed to delete client record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrForeignKeyViolation:
			log.Err(err).Str("id", id).Msg("Client cannot be deleted due to foreign key constraints")
			s.WebResponseConflictError(w, dbErr.Err.Error())
			return
		default:
			s.WebResponseServerError(w, "Failed to delete client record")
			return
		}
	}
	s.WebResponseNoContent(w)
}
