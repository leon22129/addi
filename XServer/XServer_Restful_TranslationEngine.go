package XServer

import (
	"Translator/XSERVICE/CONFIG"
	"Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"net/http"
	"strings"
	"time"

	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

// CONFIG.XEngine
// Translation Engine
type XEngineCreateRequest struct {
	VendorId       string `json:"vendor_id"       validate:"required,uuid"`
	Product        string `json:"product"         validate:"required,min_trimmed=1,max_trimmed=16"`
	ModelName      string `json:"model_name"      validate:"required,min_trimmed=1,max_trimmed=32"`
	SourceDialect  string `json:"source_dialect"  validate:"required,bcp47_language_tag"`
	TargetDialect  string `json:"target_dialect"  validate:"required,bcp47_language_tag"`
	SourceOverride string `json:"source_override" validate:"omitempty,max_trimmed=16"`
	TargetOverride string `json:"target_override" validate:"omitempty,max_trimmed=16"`
	EngineName     string `json:"name"            validate:"required,min_trimmed=1,max_trimmed=36"`
}
type TranslationEngineUpdateRequest struct {
	VendorId       *string `json:"vendor_id"       validate:"omitempty,uuid"`
	Product        *string `json:"product"         validate:"omitempty,min_trimmed=1,max_trimmed=16"`
	ModelName      *string `json:"model_name"      validate:"omitempty,min_trimmed=1,max_trimmed=32"`
	SourceDialect  *string `json:"source_dialect"  validate:"omitempty,bcp47_language_tag"`
	TargetDialect  *string `json:"target_dialect"  validate:"omitempty,bcp47_language_tag"`
	SourceOverride *string `json:"source_override" validate:"omitempty,max_trimmed=16"`
	TargetOverride *string `json:"target_override" validate:"omitempty,max_trimmed=16"`
	EngineName     *string `json:"name"            validate:"omitempty,min_trimmed=1,max_trimmed=36"`
}
type XEngineResponse struct {
	ID             string    `json:"id"`
	VendorId       string    `json:"vendor_id"`
	Product        string    `json:"product"`
	ModelName      string    `json:"model_name"`
	SourceDialect  string    `json:"source_dialect"`
	TargetDialect  string    `json:"target_dialect"`
	SourceOverride string    `json:"source_override"`
	TargetOverride string    `json:"target_override"`
	EngineName     string    `json:"name"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Rest_XEngine_Create handles the creation of a new translation engine
// It validates the request, creates a new record in the database, and returns the created record
// parameters:
// - w (http.ResponseWriter): The HTTP response writer
// - r (*http.Request): The HTTP request containing the translation engine data
// returns:  It writes the response to the HTTP response writer
// - If an error occurs, it writes an appropriate error response
func (s *TranslationServer) Rest_XEngine_Create(w http.ResponseWriter, r *http.Request, _ router.Params) {
	var req XEngineCreateRequest

	if err := s.WebBindJSONRequest(r, &req); err != nil {
		log.Err(err).Msg("Failed to bind XEngine JSON request")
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

	// Trim text fields
	req.VendorId = strings.TrimSpace(req.VendorId)
	req.Product = strings.TrimSpace(req.Product)
	req.ModelName = strings.TrimSpace(req.ModelName)
	req.SourceDialect = strings.TrimSpace(req.SourceDialect)
	req.TargetDialect = strings.TrimSpace(req.TargetDialect)
	req.SourceOverride = strings.TrimSpace(req.SourceOverride)
	req.TargetOverride = strings.TrimSpace(req.TargetOverride)
	req.EngineName = strings.TrimSpace(req.EngineName)

	// Prepare model
	record := &CONFIG.XEngine{
		VendorId:       req.VendorId,
		Product:        req.Product,
		VendorModel:    req.ModelName,
		SourceDialect:  req.SourceDialect,
		TargetDialect:  req.TargetDialect,
		SourceOverride: req.SourceOverride,
		TargetOverride: req.TargetOverride,
		EngineName:     req.EngineName,
	}
	// Save
	if err := DB.CreateRecord(r.Context(), s.db, record); err != nil {
		log.Err(err).Msg("Failed to create TranslationEngine records!")
		dbErr := shared.ParseDBError(err)

		switch dbErr.Type {
		// Check if the record already exists
		case shared.ErrDuplicateEntry:
			if strings.Contains(dbErr.Err.Error(), "translation_engine.udx_vendor_dialects") {
				s.WebResponseConflictError(w, "Translation engine with this vendor, source and target combination already exists")
				log.Err(err).Msg("Translation engine with this vendor, source and target combination already exists")
			} else {
				s.WebResponseConflictError(w, "Translation engine with this name already exists")
				log.Err(err).Msg("Translation engine with this name already exists")
			}
		default:
			errMsg := dbErr.Err.Error()
			if strings.HasPrefix(errMsg, shared.HookErrorPrefix) {
				payload := strings.TrimPrefix(errMsg, shared.HookErrorPrefix)
				parts := strings.SplitN(payload, ":", 2)
				if len(parts) == 2 {
					fieldName := strings.TrimSpace(parts[0])
					message := strings.TrimSpace(parts[1])
					s.WebResponseValidationError(w, []WebErrorDetail{{
						Field:   fieldName,
						Message: message,
					}})
					return
				}
			}
			s.WebResponseServerError(w, "Failed to create translation engine: "+dbErr.Err.Error())
			return
		}
		return
	}

	// Success
	resp := XEngineResponse{
		ID:             record.ID,
		VendorId:       record.VendorId,
		Product:        record.Product,
		ModelName:      record.VendorModel,
		SourceDialect:  record.SourceDialect,
		TargetDialect:  record.TargetDialect,
		SourceOverride: record.SourceOverride,
		TargetOverride: record.TargetOverride,
		EngineName:     record.EngineName,
		CreatedAt:      record.CreatedAt,
		UpdatedAt:      record.UpdatedAt,
	}

	s.WebResponseCreated(w, resp)
	log.Info().Msgf("Created TranslationEngine: %s", record.ID)
}

// Rest_XEngine_Update updates an existing translation engine record
// It validates the request, updates the record in the database, and returns the updated record
// parameters:
// - w (http.ResponseWriter): The HTTP response writer
// - r (*http.Request): The HTTP request containing the translation engine data
// - ps (router.Params): The URL parameters containing the Id of the translation engine to update
// returns:  It writes the response to the HTTP response writer
func (s *TranslationServer) Rest_XEngine_Update(w http.ResponseWriter, r *http.Request, ps router.Params) {
	id := ps.ByName("Id")

	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for Translation Engine Update")
		s.WebResponseValidationError(w, []WebErrorDetail{{
			Field:   "id",
			Message: "id must be a valid UUID",
		}})
		return
	}

	var req TranslationEngineUpdateRequest
	if err := s.WebBindJSONRequest(r, &req); err != nil {
		log.Err(err).Msg("Failed to bind TranslationEngine update JSON request")
		switch e := err.(type) {
		case *WebMalformedRequestError:
			s.WebResponseMalformedRequest(w, e.Error())
			return
		case *WebFieldValidationErrors:
			s.WebResponseValidationError(w, e.Details)
		default:
			s.WebResponseServerError(w, "Failed to parse update request")
			return
		}
		return
	}

	// Fetch existing record
	existing, err := DB.GetRecordById[*CONFIG.XEngine](r.Context(), s.db, id)
	if err != nil {
		log.Err(err).Msg("Failed to retrieve Translation Engine record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve translation engine")
			return
		}
	}

	updated := false

	// Helper function to update fields if present
	updateIfPresent := func(field *string, target *string) {
		if field != nil {
			*target = strings.TrimSpace(*field)
			updated = true
		}
	}

	// Apply updates
	updateIfPresent(req.VendorId, &existing.VendorId)
	updateIfPresent(req.Product, &existing.Product)
	updateIfPresent(req.ModelName, &existing.VendorModel)
	updateIfPresent(req.SourceDialect, &existing.SourceDialect)
	updateIfPresent(req.TargetDialect, &existing.TargetDialect)
	updateIfPresent(req.SourceOverride, &existing.SourceOverride)
	updateIfPresent(req.TargetOverride, &existing.TargetOverride)
	updateIfPresent(req.EngineName, &existing.EngineName)

	// Check if any field was updated
	if !updated {
		s.WebResponseValidationError(w, []WebErrorDetail{{
			Message: "No fields provided to update.",
		}})
		return
	}

	//save
	record, err := DB.UpdateRecord(r.Context(), s.db, existing)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to update Translation Engine")

		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Translation engine not found for update")
			s.WebResponseResourceNotFound(w)
		case shared.ErrDuplicateEntry:
			if strings.Contains(dbErr.Err.Error(), "translation_engine.udx_vendor_dialects") {
				s.WebResponseConflictError(w, "Translation engine with this vendor, source and target combination already exists")
				log.Err(err).Msg("Translation engine with this vendor, source and target combination already exists")
			} else {
				s.WebResponseConflictError(w, "Translation engine with this name already exists")
				log.Err(err).Msg("Translation engine with this name already exists")
			}
		default:
			if strings.HasPrefix(err.Error(), shared.HookErrorPrefix) {
				parts := strings.Split(strings.TrimPrefix(err.Error(), shared.HookErrorPrefix), ":")
				if len(parts) == 2 {
					s.WebResponseValidationError(w, []WebErrorDetail{{
						Field:   strings.TrimSpace(parts[0]),
						Message: strings.TrimSpace(parts[1]),
					}})
					return
				}
			}
			s.WebResponseServerError(w, "Failed to update translation engine: "+err.Error())
		}
		return
	}

	// Success response
	resp := XEngineResponse{
		ID:             record.ID,
		VendorId:       record.VendorId,
		Product:        record.Product,
		ModelName:      record.VendorModel,
		SourceDialect:  record.SourceDialect,
		TargetDialect:  record.TargetDialect,
		SourceOverride: record.SourceOverride,
		TargetOverride: record.TargetOverride,
		EngineName:     record.EngineName,
		CreatedAt:      record.CreatedAt,
		UpdatedAt:      record.UpdatedAt,
	}

	s.WebResponseOK(w, resp)
	log.Info().Msgf("Updated TranslationEngine: %s", record.ID)
}

// Rest_XEngine_Delete deletes a translation engine record
// If the operation succeeds, a 204 No Content response is returned.
// If the translation engine is not found, a 404 Not Found response is returned.
// If any other errors occur, a 500 Internal Server Error response is returned.
// Parameters:
// - w (http.ResponseWriter): The HTTP response writer to send the response to the client.
// - r (*http.Request): The HTTP request containing the translation engine Id to be deleted.
// - ps (router.Params): Additional parameters from the request URL, including the Id of the translation engine to be deleted.
// Returns:
// - void: Sends an HTTP response but does not return any value directly.
func (s *TranslationServer) Rest_XEngine_Delete(w http.ResponseWriter, r *http.Request, ps router.Params) {
	id := ps.ByName("Id")

	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for Translation Engine delete")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}
	// Check if the record exists
	if err := DB.DeleteRecord[*CONFIG.XEngine](r.Context(), s.db, id); err != nil {
		log.Err(err).Str("id", id).Msg("Failed to delete translation engine record")
		dbErr := shared.ParseDBError(err)

		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Translation engine record not found for deletion")
			s.WebResponseResourceNotFound(w)
		case shared.ErrForeignKeyViolation:
			log.Err(err).Str("id", id).Msg("Translation engine record cannot be deleted due to foreign key constraints")
			s.WebResponseConflictError(w, dbErr.Err.Error())
			return
		default:
			s.WebResponseServerError(w, "Failed to delete translation engine record")
		}
		return
	}
	s.WebResponseNoContent(w)
	log.Info().Str("id", id).Msg("Successfully Deleted TranslationEngine")
}

// Rest_XEngine_List lists all translation engine records
// It supports pagination and filtering based on various fields
// parameters:
// - w (http.ResponseWriter): The HTTP response writer
// - r (*http.Request): The HTTP request containing the search parameters
// - ps (router.Params): The URL parameters
// returns:  It writes the response to the HTTP response writer and If an error occurs, it writes an appropriate error response
func (s *TranslationServer) Rest_XEngine_List(w http.ResponseWriter, r *http.Request, _ router.Params) {

	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{"vendor_id", "product", "ml_model", "engine_name", "source_dialect", "target_dialect", "created_at", "updated_at"},
		AllowedOrderCols:  []string{"updated_at", "created_at", "engine_name", "vendor_id", "product", "ml_model", "source_dialect", "target_dialect"},
		OrderByDefault:    "updated_at DESC",
		MaxLimit:          100,
		DefaultLimit:      10,
	})

	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Malformed search parameters for translation engine listing")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	records, total, err := DB.GetRecords[*CONFIG.XEngine](
		r.Context(),
		s.db,
		parser.WhereClause,
		parser.OrderByClause,
		parser.Limit,
		parser.Offset,
	)

	if err != nil {
		log.Err(err).Str("order_by", parser.OrderByClause).Int64("limit", parser.Limit).Int64("page", parser.Page).Msg("Failed to query translation engines")
		s.WebResponseServerError(w, "Failed to list translation engine records")
		return
	}

	response := WebListResponse{
		Total: total,
		Limit: parser.Limit,
		Page:  parser.Page,
		Data: func() []XEngineResponse {
			out := make([]XEngineResponse, len(records))
			for i, r := range records {
				out[i] = XEngineResponse{
					ID:             r.ID,
					VendorId:       r.VendorId,
					Product:        r.Product,
					ModelName:      r.VendorModel,
					SourceDialect:  r.SourceDialect,
					TargetDialect:  r.TargetDialect,
					SourceOverride: r.SourceOverride,
					TargetOverride: r.TargetOverride,
					EngineName:     r.EngineName,
					CreatedAt:      r.CreatedAt,
					UpdatedAt:      r.UpdatedAt,
				}
			}
			return out
		}(),
	}
	s.WebResponseOK(w, response)
	log.Info().Msgf("Listed %d translation engines", total)

}
