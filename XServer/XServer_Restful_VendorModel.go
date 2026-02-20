package XServer

import (
	"Translator/XSERVICE/CONFIG"
	CONFIGQUERY "Translator/XSERVICE/CONFIG/QUERY"
	"Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
	"gorm.io/datatypes"
)

// VendorModelUpdateRequest defines the structure for updating vendor models with optional fields for partial updates
type VendorModelUpdateRequest struct {
	VendorID             *string         `json:"vendor_id"              validate:"omitempty,uuid"`
	Name                 *string         `json:"name"                   validate:"omitempty,min_trimmed=1,max_trimmed=255"`
	ModelName            *string         `json:"model_name"             validate:"omitempty,min_trimmed=1,max_trimmed=255"`
	ServiceType          *string         `json:"service_type"           validate:"omitempty,oneof=ASR TTS Translation"`
	Gender               *string         `json:"gender"                 validate:"required_if=ServiceType TTS,excluded_if=ServiceType ASR,excluded_if=ServiceType Translation,omitempty,oneof=male female neutral"`
	Active               *bool           `json:"active"                 validate:"omitempty,required"`
	Description          *string         `json:"description"            validate:"omitempty,max_trimmed=500"`
	VendorSpecificConfig *datatypes.JSON `json:"vendor_specific_config"`
	SupportedDialects    *[]string       `json:"supported_dialects"     validate:"omitempty,unique,dive,bcp47_language_tag"`
}

// VendorModelResponse defines the structure for vendor model API responses
// CONFIG.VendorModel

// VendorModelCreateRequest represents the request structure for creating a new VendorModel.
type VendorModelCreateRequest struct {
	VendorID    string  `json:"vendor_id"        validate:"required,uuid"`
	Name        string  `json:"name"             validate:"required,max_trimmed=255"`
	ModelName   string  `json:"model_name"       validate:"required,max_trimmed=255"`
	ServiceType string  `json:"service_type"     validate:"required,oneof=ASR TTS Translation"`
	Gender      *string `json:"gender"           validate:"required_if=ServiceType TTS,excluded_if=ServiceType ASR,excluded_if=ServiceType Translation,omitempty,oneof=male female neutral"`
	Description string  `json:"description"      validate:"max_trimmed=500"`
	Active      *bool   `json:"active"           validate:"required"`

	VendorSpecificConfig datatypes.JSON `json:"vendor_specific_config"`
	SupportedDialects    datatypes.JSON `json:"supported_dialects"`
}

// VendorModelResponse represents the response structure for VendorModel.
type VendorModelResponse struct {
	ID                   string         `json:"id"`
	VendorID             string         `json:"vendor_id"`
	VendorName           string         `json:"vendor_name"`
	Name                 string         `json:"name"`
	ModelName            string         `json:"model_name"`
	ServiceType          string         `json:"service_type"`
	Gender               *string        `json:"gender"`
	Description          string         `json:"description"`
	Active               bool           `json:"active"`
	VendorSpecificConfig datatypes.JSON `json:"vendor_specific_config"`
	SupportedDialects    datatypes.JSON `json:"supported_dialects"`
	UpdatedBy            string         `json:"updated_by"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
}

// Rest_VendorModel_Update handles PUT /api/v1/vendor_models/{id} endpoint for updating existing vendor models
// It validates the API request and performs partial updates.
// Parameters:
// - w: The http.ResponseWriter to write the response to
// - r: The incoming http.Request
// - params: params returned by the router containing the vendor model ID
func (s *TranslationServer) Rest_VendorModel_Update(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	// Extract and validate UUID from path parameter
	id := params.ByName("Id")
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for VendorModel update")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Parse and validate request body
	var req VendorModelUpdateRequest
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

	// Retrieve existing vendor model by ID
	existingVendorModel, err := DB.GetRecordById[*CONFIG.VendorModel](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve vendor model record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("VendorModel not found for update")
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve vendor model record")
			return
		}
	}

	// Track if any fields were updated for validation and admin logging
	updated := false

	// Helper functions for partial update logic with change tracking
	updateIfPresent := func(field *string, target *string) {
		if field != nil {
			*target = strings.TrimSpace(*field)
			updated = true
		}
	}

	updateIfPresentBool := func(field *bool, target *bool) {
		if field != nil {
			*target = *field
			updated = true
		}
	}

	// Apply partial updates only for provided fields with change tracking
	updateIfPresent(req.VendorID, &existingVendorModel.VendorID)
	updateIfPresent(req.Name, &existingVendorModel.Name)
	updateIfPresent(req.ModelName, &existingVendorModel.ModelName)
	if req.ServiceType != nil {
		trimmedServiceType := strings.TrimSpace(*req.ServiceType)
		existingVendorModel.ServiceType = CONFIG.ServiceType(trimmedServiceType)
		updated = true
		if (*req.ServiceType != string(CONFIG.ServiceTypeTTS)) || (*req.ServiceType == string(CONFIG.ServiceTypeTTS) && req.Gender != nil) {
			existingVendorModel.Gender = req.Gender
			updated = true
		}
	}
	updateIfPresentBool(req.Active, &existingVendorModel.Active)
	updateIfPresent(req.Description, &existingVendorModel.Description)
	if req.VendorSpecificConfig != nil {
		existingVendorModel.VendorSpecificConfig = *req.VendorSpecificConfig
		updated = true
	}
	if req.SupportedDialects != nil {
		m, _ := json.Marshal(req.SupportedDialects)

		existingVendorModel.SupportedDialects = datatypes.JSON(m)
		updated = true
	}

	// Check if any fields were updated
	if !updated {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Message: "No fields provided to update.",
			},
		})
		return
	}

	// Update vendor model in the database
	updatedVendorModel, err := DB.UpdateRecord(r.Context(), s.db, existingVendorModel)
	if err != nil {
		log.Err(err).Msg("Failed to update vendor model record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, "Vendor model with same vendor, model name, and service type already exists")
			return
		default:
			if strings.HasPrefix(err.Error(), shared.HookErrorPrefix) {
				payload := strings.TrimPrefix(err.Error(), shared.HookErrorPrefix)
				parts := strings.SplitN(payload, ":", 2)
				if len(parts) == 2 {
					s.WebResponseValidationError(w, []WebErrorDetail{{
						Field:   strings.TrimSpace(parts[0]),
						Message: strings.TrimSpace(parts[1]),
					}})
					return
				}
			}
			s.WebResponseServerError(w, "Failed to update vendor model record")
			return
		}
	}

	// Build response
	response := VendorModelResponse{
		ID:                   updatedVendorModel.ID,
		VendorID:             updatedVendorModel.VendorID,
		VendorName:           updatedVendorModel.VendorName,
		Name:                 updatedVendorModel.Name,
		ModelName:            updatedVendorModel.ModelName,
		ServiceType:          string(updatedVendorModel.ServiceType),
		Gender:               updatedVendorModel.Gender,
		Description:          updatedVendorModel.Description,
		Active:               updatedVendorModel.Active,
		VendorSpecificConfig: updatedVendorModel.VendorSpecificConfig,
		SupportedDialects:    updatedVendorModel.SupportedDialects,
		UpdatedBy:            updatedVendorModel.UpdatedBy,
		CreatedAt:            updatedVendorModel.CreatedAt,
		UpdatedAt:            updatedVendorModel.UpdatedAt,
	}

	s.WebResponseOK(w, response)
}

// Rest_VendorModel_List handles the GET /api/v1/vendor-models endpoint for listing and searching vendor models
// with comprehensive filtering, sorting, and pagination capabilities.

// Response format follows WebListResponse with data array, total count, limit, and page.
// Each vendor model in data array includes vendor relationship information.
// All timestamps are in RFC3339 format.
//
// Parameters:
//   - w: The http.ResponseWriter to write the response to
//   - r: The incoming http.Request
//   - params: Parameters returned by the router
func (s *TranslationServer) Rest_VendorModel_List(w http.ResponseWriter, r *http.Request, params router.Params) {

	// Define search configuration with allowed search and order columns
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{
			"id",
			"vendor_id",
			"service_type",
			"gender",
			"active",
			"name",
			"model_name",
			"description",
			"updated_by",
			"created_at",
			"updated_at",
		},
		AllowedOrderCols: []string{
			"name",
			"created_at",
			"updated_at",
		},
		OrderByDefault: "updated_at DESC",
		MaxLimit:       100,
		DefaultLimit:   10,
		SearchColumnValidators: map[string]string{
			"id":           "uuid",
			"vendor_id":    "uuid",
			"service_type": fmt.Sprintf("oneof=%s %s %s", CONFIG.ServiceTypeASR, CONFIG.ServiceTypeTTS, CONFIG.ServiceTypeTranslation),
			"gender":       "oneof=male female MALE FEMALE neutral NEUTRAL",
			"active":       "oneof=true false 1 0 t f yes no TRUE FALSE",
			"name":         "entity_valid_name",
			"model_name":   "entity_valid_name",
		},
		Validate: s.Validate,
	})

	// Parse search parameters
	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Malformed search parameters for vendor model list")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	// Process where clauses to handle boolean active field conversion
	modifiedClauses := make([]map[string]interface{}, 0)
	for _, clause := range parser.WhereClause {
		for k, v := range clause {
			if strings.Contains(k, "active") {
				// Convert string boolean to integer for database compatibility
				boolVal := false
				switch strings.ToLower(v.(string)) {
				case "true", "1", "t", "yes":
					boolVal = true
				}
				modifiedClauses = append(modifiedClauses, map[string]interface{}{
					"vendor_model.active = ?": map[bool]int{true: 1, false: 0}[boolVal],
				})
			} else {
				// Keep original clause as-is for other fields
				modifiedClauses = append(modifiedClauses, clause)
			}
		}
	}
	parser.WhereClause = modifiedClauses

	// Execute search query for vendor models with vendor name joins
	vmExt := &CONFIGQUERY.VendorModelQuery{}

	vendorModels, total, err := DB.GetCustomRecords[*CONFIGQUERY.VendorModelQuery](
		r.Context(),
		s.db,
		parser.WhereClause,
		parser.OrderByClause,
		parser.Limit,
		parser.Offset,
		vmExt.GetJoins(),
		vmExt.GetSelectColumns(),
	)

	if err != nil {
		log.Err(err).Msg("Failed to list vendor model records")
		s.WebResponseServerError(w, "Failed to list vendor model records")
		return
	}

	// Build response with proper structure
	response := WebListResponse{
		Data: func() []VendorModelResponse {
			responses := make([]VendorModelResponse, len(vendorModels))
			for i, vendorModel := range vendorModels {
				responses[i] = VendorModelResponse{
					ID:                   vendorModel.ID,
					VendorID:             vendorModel.VendorID,
					VendorName:           vendorModel.VendorName,
					Name:                 vendorModel.Name,
					ModelName:            vendorModel.ModelName,
					ServiceType:          string(vendorModel.ServiceType),
					Gender:               vendorModel.Gender,
					Description:          vendorModel.Description,
					Active:               vendorModel.Active,
					VendorSpecificConfig: vendorModel.VendorSpecificConfig,
					SupportedDialects:    vendorModel.SupportedDialects,
					CreatedAt:            vendorModel.CreatedAt,
					UpdatedAt:            vendorModel.UpdatedAt,
				}
			}
			return responses
		}(),
		Total: total,
		Limit: parser.Limit,
		Page:  parser.Page,
	}

	s.WebResponseOK(w, response)
}

// Rest_VendorModel_Create creates a new Rest_VendorModel in the system.
// It performs:
// - Request validation
// - Duplicate name checking
// - Database record creation
//
// Parameters:
// - w: The http.ResponseWriter to write the response to.
// - r: The  incoming http.Request
// - params: params returned by the router
func (s *TranslationServer) Rest_VendorModel_Create(w http.ResponseWriter, r *http.Request, params router.Params) {
	var req VendorModelCreateRequest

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

	vendorModel := &CONFIG.VendorModel{
		VendorID:             strings.TrimSpace(req.VendorID),
		Name:                 strings.TrimSpace(req.Name),
		ModelName:            strings.TrimSpace(req.ModelName),
		ServiceType:          CONFIG.ServiceType(strings.TrimSpace(req.ServiceType)),
		Gender:               req.Gender,
		Description:          strings.TrimSpace(req.Description),
		Active:               *req.Active,
		VendorSpecificConfig: req.VendorSpecificConfig,
		SupportedDialects:    req.SupportedDialects,
	}

	if err := DB.CreateRecord(r.Context(), s.db, vendorModel); err != nil {
		log.Err(err).Msg("Failed to create VendorModel record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Vendor model with same vendor_id %s, model name %s, and service type %s already exists", req.VendorID, req.ModelName, req.ServiceType))
			return
		default:
			if strings.HasPrefix(err.Error(), shared.HookErrorPrefix) {
				parts := strings.Split(strings.TrimPrefix(err.Error(), shared.HookErrorPrefix), ":")
				if len(parts) == 2 {
					s.WebResponseValidationError(w, []WebErrorDetail{{
						Field:   parts[0],
						Message: parts[1],
					}})
					return
				}
			}
			s.WebResponseServerError(w, "Failed to create VendorModel record")
			return
		}
	}

	response := VendorModelResponse{
		ID:                   vendorModel.ID,
		VendorID:             vendorModel.VendorID,
		VendorName:           vendorModel.VendorName,
		Name:                 vendorModel.Name,
		ModelName:            vendorModel.ModelName,
		ServiceType:          string(vendorModel.ServiceType),
		Gender:               vendorModel.Gender,
		Description:          vendorModel.Description,
		Active:               vendorModel.Active,
		VendorSpecificConfig: vendorModel.VendorSpecificConfig,
		SupportedDialects:    vendorModel.SupportedDialects,
		CreatedAt:            vendorModel.CreatedAt,
		UpdatedAt:            vendorModel.UpdatedAt,
	}

	s.WebResponseCreated(w, response)
}

// Rest_VendorModel_Delete performs a soft delete of a vendor model record
// by its ID. It validates the ID format, checks for foreign key violations,
// and logs the operation result (success/failure) into the admin log table.
// It returns appropriate HTTP responses based on the outcome of the operation.
// Parameters:
// - w: The http.ResponseWriter to write the response to.
// - r: The incoming http.Request
// - params: params returned by the router
func (s *TranslationServer) Rest_VendorModel_Delete(w http.ResponseWriter, r *http.Request, params router.Params) {

	id := params.ByName("Id")

	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Error().Err(err).Str("id", id).Msg("Invalid UUID format for Vendor Model ID")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	if err := DB.DeleteRecord[*CONFIG.VendorModel](r.Context(), s.db, id); err != nil {

		log.Err(err).Msg("Failed to delete Vendor Model record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Vendor Model record not found for deletion")
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrForeignKeyViolation:
			log.Err(err).Str("id", id).Msg("Vendor Model record cannot be deleted due to foreign key constraints")
			s.WebResponseConflictError(w, dbErr.Err.Error())
			return
		default:
			s.WebResponseServerError(w, "Failed to delete Vendor Model record")
			return
		}
	}

	log.Info().Str("id", id).Msg("Vendor Model record soft-deleted successfully")
	s.WebResponseNoContent(w)
}
