package XServer

import (
	"Translator/XSERVICE/CONFIG"
	"Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

// CONFIG.SubClientID
// SubClientID

// SubClientCreateRequest represents the request structure for creating a new subclient.
type SubClientCreateRequest struct {
	SubClientName string `json:"name"      validate:"required,entity_valid_name,min_trimmed=1,max_trimmed=100"`
	MasterKey     string `json:"client_id" validate:"required,uuid"`
	LOB           string `json:"lob"       validate:"omitempty,min_trimmed=1,max_trimmed=100"`
	Bucket        string `json:"bucket"    validate:"min_trimmed=1,max_trimmed=255"`
}

// SubClientUpdateRequest represents the request structure for updating an existing subclient.
type SubClientUpdateRequest struct {
	SubClientName *string `json:"name"      validate:"omitempty,entity_valid_name,max_trimmed=100"`
	MasterKey     *string `json:"client_id" validate:"omitempty,uuid"`
	LOB           *string `json:"lob"       validate:"omitempty,max_trimmed=100"`
	Bucket        *string `json:"bucket"    validate:"omitempty,min_trimmed=1,max_trimmed=255"`
}

// SubClientResponse represents the response structure for subclient related operations.
type SubClientResponse struct {
	ID            string `json:"id"`
	SubClientName string `json:"name"`
	MasterKey     string `json:"client_id"`
	LOB           string `json:"lob"`
	Bucket        string `json:"bucket"`
}

func (s *TranslationServer) Rest_SubClient_Get(w http.ResponseWriter, r *http.Request, params router.Params) {
	//header := w.Header()
	w.Header().Add("Access-Control-Allow-Methods", "POST, PUT, GET, OPTIONS, DELETE")
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Max-Age", "3600")
	w.Header().Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	w.Header().Set("Content-Type", "application/json")

	id := params.ByName("Id")

	record := &CONFIG.SubClient{}
	err := DB.Get(s.db, id, record)

	if err != nil {
		s.WriteWebError(w, 501, "Internal Error")
		log.Error().Err(err).Msg("Error getting SubClientID")
		return
	}

	if record == nil {
		s.WriteWebError(w, 404, "SubClientID Not Found")
		return
	}

	data, _ := json.MarshalIndent(record, "", "  ")
	w.WriteHeader(200)
	w.Write(data)
}

func (s *TranslationServer) Rest_SubClient_List(w http.ResponseWriter, r *http.Request, params router.Params) {
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{"id", "subclient_name", "master_key", "lob", "bucket", "updated_by"},
		AllowedOrderCols:  []string{"subclient_name", "master_key", "lob", "bucket", "updated_by", "updated_at"},
		OrderByDefault:    "updated_at DESC",
		MaxLimit:          100,
		DefaultLimit:      10,
	})

	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Failed to parse search parameters for subclients")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	subClients, total, err := DB.GetRecords[*CONFIG.SubClient](r.Context(), s.db, parser.WhereClause, parser.OrderByClause, parser.Limit, parser.Offset)
	if err != nil {
		log.Err(err).Msg("Failed to list subclient records")
		s.WebResponseServerError(w, "Failed to list subclient records")
		return
	}

	response := WebListResponse{
		Total: total,
		Limit: parser.Limit,
		Page:  parser.Page,
		Data: func() []SubClientResponse {
			responses := make([]SubClientResponse, len(subClients))
			for i, sc := range subClients {
				responses[i] = SubClientResponse{
					ID:            sc.ID,
					SubClientName: sc.SubClientName,
					MasterKey:     sc.MasterKey,
					LOB:           sc.LOB,
					Bucket:        sc.Bucket,
				}
			}
			return responses
		}(),
	}
	s.WebResponseOK(w, response)
}

// Rest_SubClient_Create creates a new subclient in the system.
// It performs:
// - Request validation
// - Duplicate name checking
// - Database record creation
//
// Parameters:
// - w: The http.ResponseWriter to write the response to.
// - r: The  incoming http.Request
// - params: params returned by the router
func (s *TranslationServer) Rest_SubClient_Create(w http.ResponseWriter, r *http.Request, params router.Params) {
	var req SubClientCreateRequest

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

	subClient := &CONFIG.SubClient{
		SubClientName: strings.TrimSpace(req.SubClientName),
		MasterKey:     strings.TrimSpace(req.MasterKey),
		LOB:           strings.TrimSpace(req.LOB),
		Bucket:        strings.TrimSpace(req.Bucket),
	}

	if err := DB.CreateRecord(r.Context(), s.db, subClient); err != nil {
		log.Err(err).Msg("Failed to create SubClient record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Sub-client with name %s already exists", req.SubClientName))
			return
		default:
			if strings.HasPrefix(err.Error(), shared.HookErrorPrefix) {
				s.WebResponseValidationError(w, []WebErrorDetail{{
					Field:   "client_id",
					Message: dbErr.Err.Error(),
				}})
				return
			}
			s.WebResponseServerError(w, "Failed to create SubClient record")
			return
		}
	}

	response := SubClientResponse{
		ID:            subClient.ID,
		SubClientName: subClient.SubClientName,
		MasterKey:     subClient.MasterKey,
		LOB:           subClient.LOB,
		Bucket:        subClient.Bucket,
	}

	s.WebResponseCreated(w, response)
}

// Rest_SubClient_Update modifies an existing subclient's information.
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
func (s *TranslationServer) Rest_SubClient_Update(w http.ResponseWriter, r *http.Request, params router.Params) {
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

	var req SubClientUpdateRequest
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

	existing, err := DB.GetRecordById[*CONFIG.SubClient](r.Context(), s.db, id)
	if err != nil {
		log.Err(err).Msg("Failed to update subclient record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Sub-client with name '%s' already exists", *req.SubClientName))
			return
		default:
			if strings.HasPrefix(err.Error(), shared.HookErrorPrefix) {
				s.WebResponseValidationError(w, []WebErrorDetail{{
					Field:   "client_id",
					Message: dbErr.Err.Error(),
				}})
				return
			}
			s.WebResponseServerError(w, "Failed to update Sub-client record")
			return
		}
	}

	updated := false

	updateIfPresent := func(field *string, target *string) {
		if field != nil {
			*target = strings.TrimSpace(*field)
			updated = true
		}
	}

	updateIfPresent(req.SubClientName, &existing.SubClientName)
	updateIfPresent(req.MasterKey, &existing.MasterKey)
	updateIfPresent(req.LOB, &existing.LOB)
	updateIfPresent(req.Bucket, &existing.Bucket)

	// Check if any fields were updated
	if !updated {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Message: "No fields provided to update.",
			},
		})
		return
	}

	record, err := DB.UpdateRecord(r.Context(), s.db, existing)
	if err != nil {
		log.Err(err).Msg("Failed to update subclient record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Sub-client with name '%s' already exists", *req.SubClientName))
			return
		default:
			if strings.HasPrefix(err.Error(), shared.HookErrorPrefix) {
				s.WebResponseValidationError(w, []WebErrorDetail{{
					Field:   "client_id",
					Message: dbErr.Err.Error(),
				}})
				return
			}
			s.WebResponseServerError(w, "Failed to update Sub-client record")
			return
		}
	}

	response := SubClientResponse{
		ID:            record.ID,
		SubClientName: record.SubClientName,
		MasterKey:     record.MasterKey,
		LOB:           record.LOB,
		Bucket:        record.Bucket,
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_SubClient_Delete(w http.ResponseWriter, r *http.Request, params router.Params) {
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

	if err := DB.DeleteRecord[*CONFIG.SubClient](r.Context(), s.db, id); err != nil {
		log.Err(err).Msg("Failed to delete subclient record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrForeignKeyViolation:
			log.Err(err).Str("id", id).Msg("SubClient cannot be deleted due to foreign key constraints")
			s.WebResponseConflictError(w, dbErr.Err.Error())
			return
		default:
			s.WebResponseServerError(w, "Failed to delete subclient record")
			return
		}
	}
	s.WebResponseNoContent(w)
}
