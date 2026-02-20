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

type ASRCreateRequest struct {
	Name            string `json:"name"             validate:"required,min_trimmed=1,max_trimmed=64,entity_valid_name"`
	VendorID        string `json:"vendor_id"        validate:"required,uuid"`
	DialectCode     string `json:"dialect_code"     validate:"required,bcp47_language_tag"`
	DialectOverride string `json:"dialect_override" validate:"omitempty,max_trimmed=16"`
	MLModel         string `json:"ml_model"         validate:"required,min_trimmed=1,max_trimmed=32"`
}
type ASRUpdateRequest struct {
	Name            *string `json:"name"             validate:"omitempty,min_trimmed=1,max_trimmed=64,entity_valid_name"`
	VendorID        *string `json:"vendor_id"        validate:"omitempty,uuid"`
	DialectCode     *string `json:"dialect_code"     validate:"omitempty,bcp47_language_tag"`
	DialectOverride *string `json:"dialect_override" validate:"omitempty,max_trimmed=16"`
	MLModel         *string `json:"ml_model"         validate:"omitempty,min_trimmed=1,max_trimmed=32"`
}
type ASRResponse struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	VendorID        string `json:"vendor_id"`
	DialectCode     string `json:"dialect_code"`
	DialectOverride string `json:"dialect_override"`
	MLModel         string `json:"ml_model"`
}

// Rest_ASR_Create handles the creation of a new ASR engine record.
// If any validation fails or errors occur, an appropriate error response is returned to the client.
// If the operation succeeds, a 201 Created response is returned with the details of the newly created ASR engine.
// added functionality to check if the ASR engine already exists, validates input data and checks existing references..
// Parameters:
// - w (http.ResponseWriter): The HTTP response writer to send the response to the client.
// - r (*http.Request): The HTTP request containing the ASR engine data to be created.
// - _ (router.Params): Additional parameters from the request URL (not used in this function).
// Returns:
// - void: Sends an HTTP response but does not return any value directly.
func (s *TranslationServer) Rest_ASR_Create(w http.ResponseWriter, r *http.Request, _ router.Params) {
	var req ASRCreateRequest

	if err := s.WebBindJSONRequest(r, &req); err != nil {
		log.Err(err).Msg("Failed to bind ASR JSON request")

		switch e := err.(type) {
		case *WebMalformedRequestError:
			s.WebResponseMalformedRequest(w, e.Error())
		case *WebFieldValidationErrors:
			s.WebResponseValidationError(w, e.Details)
		default:
			s.WebResponseServerError(w, "Failed to parse JSON request")
		}
		return
	}

	// Trim all string fields
	req.Name = strings.TrimSpace(req.Name)
	req.DialectOverride = strings.TrimSpace(req.DialectOverride)
	req.MLModel = strings.TrimSpace(req.MLModel)

	// Prepare model
	record := &CONFIG.ASRProfile{
		ASRName:         req.Name,
		VendorID:        req.VendorID,
		DialectCode:     req.DialectCode,
		DialectOverride: req.DialectOverride,
		MLModel:         req.MLModel,
	}

	//Save - Create ASR engine records - with Hooks Validations
	if err := DB.CreateRecord(r.Context(), s.db, record); err != nil {
		log.Err(err).Msg("Failed to create ASR record")
		dbErr := shared.ParseDBError(err)

		switch dbErr.Type {
		// Check if the record already exists
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("ASR engine with name %s already exists", req.Name))
			log.Err(err).Msg("ASR engine already exists")
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
		default:
			if strings.Contains(dbErr.Err.Error(), shared.HookErrorPrefix) {
				s.WebResponseValidationError(w, []WebErrorDetail{{
					Field:   "vendor_id or dialect_code",
					Message: dbErr.Err.Error(),
				}})
			} else {
				s.WebResponseServerError(w, "Failed to create ASR engine record. "+dbErr.Err.Error())
			}
		}

		return
	}
	// Build response
	resp := ASRResponse{
		ID:              record.ID,
		Name:            record.ASRName,
		VendorID:        record.VendorID,
		DialectCode:     record.DialectCode,
		DialectOverride: record.DialectOverride,
		MLModel:         record.MLModel,
	}

	log.Info().Str("id", record.ID).Msg("ASR engine created successfully" + " with Id:" + record.ID)

	s.WebResponseCreated(w, resp)
}

// ListASREngine handles the listing of ASR engines based on SEARCH parameters.
// If any errors occur during the process, an appropriate error response is returned to the client.
// If the operation succeeds, a 200 OK response is returned with the list of ASR engines.
// Added pagination and ordering of the results..
// Parameters:
// - w (http.ResponseWriter): The HTTP response writer to send the response to the client.
// - r (*http.Request): The HTTP request containing the search parameters.
// - _ (router.Params): Additional parameters from the request URL (not used in this function).
// Returns:
// - void: Sends an HTTP response but does not return any value directly.
func (s *TranslationServer) Rest_ASR_List(w http.ResponseWriter, r *http.Request, _ router.Params) {
	// Parse search parameters
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{"asr_name", "vendor_id", "dialect_code", "ml_model"},
		AllowedOrderCols:  []string{"asr_name", "updated_at", "vendor_id", "dialect_code", "ml_model", "dialect_override"},
		OrderByDefault:    "updated_at DESC",
		MaxLimit:          100,
		DefaultLimit:      10,
	})

	// Parse the query parameters and trying to validate..
	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Malformed search parameters for ASR engine")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}
	//
	// Get records from the database..
	records, total, err := DB.GetRecords[*CONFIG.ASRProfile](r.Context(), s.db, parser.WhereClause, parser.OrderByClause, parser.Limit, parser.Offset)
	if err != nil {
		log.Err(err).Msg("Failed to query ASR engines")
		s.WebResponseServerError(w, "Failed to list ASR engine records - DB Error")
		return
	}

	response := WebListResponse{
		Total: total,
		Limit: parser.Limit,
		Page:  parser.Page,
		Data: func() []ASRResponse {
			out := make([]ASRResponse, len(records))
			for i, r := range records {
				out[i] = ASRResponse{
					ID:              r.ID,
					Name:            r.ASRName,
					VendorID:        r.VendorID,
					DialectCode:     r.DialectCode,
					DialectOverride: r.DialectOverride,
					MLModel:         r.MLModel,
				}
			}
			return out
		}(),
	}

	log.Info().Msgf("ASR engine records retrieved successfully: %d records", len(records))
	s.WebResponseOK(w, response)
}

// Rest_ASR_Update handles the update of an existing ASR engine record.
// If the operation succeeds, a 200 OK response is returned with the details of the updated ASR engine.
// added functionality to check if the ASR engine already exists, validates input data and checks existing references..
// and handles the update of the ASR engine record in the database.
// Parameters:
// - w (http.ResponseWriter): The HTTP response writer to send the response to the client.
// - r (*http.Request): The HTTP request containing the ASR engine data to be updated.
// - ps (router.Params): Additional parameters from the request URL, including the Id of the ASR engine to be updated.
// Returns:
// - void: Sends an HTTP response but does not return any value directly.
func (s *TranslationServer) Rest_ASR_Update(w http.ResponseWriter, r *http.Request, ps router.Params) {
	id := ps.ByName("Id")

	//First thing, I need to do the.. UUID check
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for ASR update")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	var req ASRUpdateRequest
	if err := s.WebBindJSONRequest(r, &req); err != nil {
		log.Err(err).Msg("Failed to bind ASR update JSON request")
		switch e := err.(type) {
		case *WebMalformedRequestError:
			s.WebResponseMalformedRequest(w, e.Error())
		case *WebFieldValidationErrors:
			s.WebResponseValidationError(w, e.Details)
		default:
			s.WebResponseServerError(w, "Failed to parse JSON request")
		}
		return
	}

	//I need to fetch the existing ASR record first..so..
	existing, err := DB.GetRecordById[*CONFIG.ASRProfile](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve ASR engine record")
		if dbErr.Type == shared.ErrRecordNotFound {
			log.Err(err).Str("id", id).Msg("ASR engine not found for update")
			s.WebResponseResourceNotFound(w)
		} else {
			s.WebResponseServerError(w, "Failed to retrieve ASR engine record")
		}
		return
	}
	updated := false

	updateIfPresent := func(field *string, target *string) {
		if field != nil {
			*target = strings.TrimSpace(*field)
			updated = true
		}
	}

	updateIfPresent(req.Name, &existing.ASRName)
	updateIfPresent(req.VendorID, &existing.VendorID)
	updateIfPresent(req.DialectCode, &existing.DialectCode)
	updateIfPresent(req.DialectOverride, &existing.DialectOverride)
	updateIfPresent(req.MLModel, &existing.MLModel)

	// Check if any fields were updated
	if !updated {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Message: "No fields provided to update.",
			},
		})
		return
	}

	// Save - Update ASR engine records - with Hooks Validations
	record, err := DB.UpdateRecord(r.Context(), s.db, existing)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to update ASR engine")

		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("ASR engine with name %s already exists", *req.Name))
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("ASR engine not found for update")
			s.WebResponseResourceNotFound(w)
		default:
			if strings.Contains(dbErr.Err.Error(), shared.HookErrorPrefix) {
				s.WebResponseValidationError(w, []WebErrorDetail{{
					Field:   "vendor_id or dialect_code",
					Message: dbErr.Err.Error(),
				}})
			} else {
				s.WebResponseServerError(w, "Failed to update ASR engine: "+dbErr.Err.Error())
			}
		}
		return
	}

	// Logging success
	log.Info().Str("id", record.ID).Msg("ASR engine updated successfully" + " with ID:" + id)

	// Response
	resp := ASRResponse{
		ID:              record.ID,
		Name:            record.ASRName,
		VendorID:        record.VendorID,
		DialectCode:     record.DialectCode,
		DialectOverride: record.DialectOverride,
		MLModel:         record.MLModel,
	}

	s.WebResponseOK(w, resp)
}

// Rest_ASR_Delete handles the deletion of an ASR engine record.
// If the operation succeeds, a 204 No Content response is returned.
// If the ASR engine is not found, a 404 Not Found response is returned.
// If any other errors occur, a 500 Internal Server Error response is returned.
// Parameters:
// - w (http.ResponseWriter): The HTTP response writer to send the response to the client.
// - r (*http.Request): The HTTP request containing the ASR engine Id to be deleted.
// - ps (router.Params): Additional parameters from the request URL, including the Id of the ASR engine to be deleted.
// Returns:
// - void: Sends an HTTP response but does not return any value directly.
func (s *TranslationServer) Rest_ASR_Delete(w http.ResponseWriter, r *http.Request, ps router.Params) {
	id := ps.ByName("Id")

	//UUID check
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for ASR delete")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Delete ASR engine record
	if err := DB.DeleteRecord[*CONFIG.ASRProfile](r.Context(), s.db, id); err != nil {
		log.Err(err).Str("id", id).Msg("Failed to delete ASR engine record")
		dbErr := shared.ParseDBError(err)

		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("ASR engine record not found for deletion")
			s.WebResponseResourceNotFound(w)
		case shared.ErrForeignKeyViolation:
			log.Err(err).Str("id", id).Msg("ASR engine cannot be deleted due to foreign key constraints")
			s.WebResponseConflictError(w, dbErr.Err.Error())
			return
		default:
			s.WebResponseServerError(w, "Failed to delete ASR engine record")
		}
		return
	}
	log.Info().Str("id", id).Msg("ASR engine record soft-deleted successfully")
	s.WebResponseNoContent(w)
}
