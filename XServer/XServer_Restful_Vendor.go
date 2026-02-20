package XServer

import (
	"Translator/XSERVICE/CONFIG"
	db "Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"

	// "io"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"

	// "Translator/XServer"

	"fmt"
	"net/http"

	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

type VendorCreateRequest struct {
	Name         string `json:"name"          validate:"required,min_trimmed=1,max_trimmed=64,entity_valid_name"`
	Description  string `json:"description"   validate:"required,min_trimmed=1,max_trimmed=255"`
	ContactEmail string `json:"contact_email" validate:"omitempty,email"`
	ContactPhone string `json:"contact_phone" validate:"omitempty,e164"`
	Active       *bool  `json:"active"        validate:"required"`
}

type VendorUpdateRequest struct {
	Name         *string `json:"name"          validate:"omitempty,min_trimmed=1,max_trimmed=64,entity_valid_name"`
	Description  *string `json:"description"   validate:"omitempty,min_trimmed=1,max_trimmed=255"`
	ContactEmail *string `json:"contact_email" validate:"omitempty,eq=|email"`
	ContactPhone *string `json:"contact_phone" validate:"omitempty,eq=|e164"`
	Active       *bool   `json:"active"        validate:"omitempty"`
}

type VendorResponse struct {
	ID           string    `json:"id"`
	VendorName   string    `json:"name"`
	Description  string    `json:"description"`
	ContactEmail string    `json:"contact_email"`
	ContactPhone string    `json:"contact_phone"`
	Active       bool      `json:"active"`
	UpdatedBy    string    `json:"updated_by"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (s *TranslationServer) Rest_Vendor_Get(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for Vendor update")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	vendor, err := db.GetRecordById[*CONFIG.Vendor](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve vendor record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Vendor not found for update")
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve vendor record")
			return
		}
	}
	response := VendorResponse{
		ID:           vendor.ID,
		VendorName:   vendor.VendorName,
		Description:  vendor.Description,
		ContactEmail: vendor.ContactEmail,
		ContactPhone: vendor.ContactPhone,
		Active:       vendor.Active,
		UpdatedBy:    vendor.UpdatedBy,
		CreatedAt:    vendor.CreatedAt,
		UpdatedAt:    vendor.UpdatedAt,
	}

	s.WebResponseCreated(w, response)
}

func (s *TranslationServer) Rest_Vendor_List(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	// Define search configuration
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{
			"vendor_name",
			"description",
			"contact_email",
			"contact_phone",
			"active",
			"updated_by",
			"created_at",
			"updated_at",
		},
		AllowedOrderCols: []string{
			"vendor_name",
			"created_at",
			"updated_at",
		},
		OrderByDefault: "updated_at DESC",
		MaxLimit:       100,
		DefaultLimit:   10,
	})

	// Parse search parameters
	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Malformed search parameters for vendor list")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	modifiedClauses := make([]map[string]interface{}, 0)
	for _, clause := range parser.WhereClause {
		for k, v := range clause {
			if strings.Contains(k, "active") {
				// Convert string boolean to integer
				boolVal := false
				switch strings.ToLower(v.(string)) {
				case "true", "1", "t", "yes":
					boolVal = true
				}
				modifiedClauses = append(modifiedClauses, map[string]interface{}{
					"active = ?": map[bool]int{true: 1, false: 0}[boolVal],
				})
			} else {
				modifiedClauses = append(modifiedClauses, clause)
			}
		}
	}
	parser.WhereClause = modifiedClauses

	// Execute search query with proper filtering
	vendors, total, err := db.GetRecords[*CONFIG.Vendor](
		r.Context(),
		s.db,
		parser.WhereClause,
		parser.OrderByClause,
		parser.Limit,
		parser.Offset,
	)
	if err != nil {
		log.Err(err).Msg("Failed to list vendor records")
		s.WebResponseServerError(w, "Failed to list vendor records")
		return
	}

	// Build response with proper pagination
	response := WebListResponse{
		Data: func() []VendorResponse {
			responses := make([]VendorResponse, len(vendors))
			for i, vendor := range vendors {
				responses[i] = VendorResponse{
					ID:           vendor.ID,
					VendorName:   vendor.VendorName,
					Description:  vendor.Description,
					ContactEmail: vendor.ContactEmail,
					ContactPhone: vendor.ContactPhone,
					Active:       vendor.Active,
					UpdatedBy:    vendor.UpdatedBy,
					CreatedAt:    vendor.CreatedAt,
					UpdatedAt:    vendor.UpdatedAt,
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

// Rest_Vendor_Create validates the API request, check and  creates a unique Vendor.
// It validates the request payload, checks for duplicate names, and inserts the record into the database.
// If any validation or database operation fails, it returns an appropriate error response.
// Also logs the operation result (success/failure) into the admin log table.
// Parameters:
// - w: The http.ResponseWriter to write the response to.
// - r: The  incoming http.Request
// - params: params returned by the router
func (s *TranslationServer) Rest_Vendor_Create(w http.ResponseWriter, r *http.Request, _ router.Params) {
	// Request struct
	var req VendorCreateRequest

	// Bind request body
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

	// Normalize name
	req.Name = strings.Join(strings.Fields(req.Name), " ")
	userID := "system"

	// Build vendor model
	vendor := &CONFIG.Vendor{
		VendorName:   strings.TrimSpace(req.Name),
		Description:  strings.TrimSpace(req.Description),
		ContactEmail: strings.TrimSpace(req.ContactEmail),
		ContactPhone: strings.TrimSpace(req.ContactPhone),
		Active:       *req.Active,
		UpdatedBy:    userID,
	}

	validate := validator.New()
	if err := vendor.Validate(validate); err != nil {
		var validationErrors []WebErrorDetail
		for _, ve := range err.(validator.ValidationErrors) {
			validationErrors = append(validationErrors, WebErrorDetail{
				Field:   ve.Field(),
				Message: vendor.GetValidationErrorMessage(ve),
			})
		}

		s.WebResponseValidationError(w, validationErrors)
		return
	}

	if err := db.CreateRecord(r.Context(), s.db, vendor); err != nil {
		log.Err(err).Msg("Failed to create vendor record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Vendor with name '%s' already exists", vendor.VendorName))
			return
		default:
			s.WebResponseServerError(w, "Failed to create vendor record")
			return
		}
	}

	// Build response
	response := VendorResponse{
		ID:           vendor.ID,
		VendorName:   vendor.VendorName,
		Description:  vendor.Description,
		ContactEmail: vendor.ContactEmail,
		ContactPhone: vendor.ContactPhone,
		Active:       vendor.Active,
		UpdatedBy:    vendor.UpdatedBy,
		CreatedAt:    vendor.CreatedAt,
		UpdatedAt:    vendor.UpdatedAt,
	}

	s.WebResponseCreated(w, response)
}

func (s *TranslationServer) Rest_Vendor_Update(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for Vendor update")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	var req VendorUpdateRequest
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

	existingVendor, err := db.GetRecordById[*CONFIG.Vendor](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve vendor record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Vendor not found for update")
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Vendor with name '%s' already exists", existingVendor.VendorName))
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve vendor record")
			return
		}
	}

	updated := false

	updateIfPresent := func(field *string, target *string) {
		if field != nil && *field != "" {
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

	updateIfPresent(req.Name, &existingVendor.VendorName)
	updateIfPresent(req.Description, &existingVendor.Description)
	updateIfPresent(req.ContactEmail, &existingVendor.ContactEmail)
	updateIfPresent(req.ContactPhone, &existingVendor.ContactPhone)
	updateIfPresentBool(req.Active, &existingVendor.Active)

	// Check if any fields were updated
	if !updated {
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Message: "No fields provided to update.",
			},
		})
		return
	}

	// Validate updated vendor
	validate := validator.New()
	if err := existingVendor.Validate(validate); err != nil {
		var validationErrors []WebErrorDetail
		for _, ve := range err.(validator.ValidationErrors) {
			validationErrors = append(validationErrors, WebErrorDetail{
				Field:   ve.Field(),
				Message: existingVendor.GetValidationErrorMessage(ve),
			})
		}

		s.WebResponseValidationError(w, validationErrors)
		return
	}

	// Update vendor in the database
	updatedVendor, err := db.UpdateRecord(r.Context(), s.db, existingVendor)
	if err != nil {
		log.Err(err).Msg("Failed to update vendor record")

		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Vendor with name '%s' already exists", existingVendor.VendorName))
			return
		default:
			s.WebResponseServerError(w, "Failed to update vendor record")
			return
		}
	}

	// Build response
	response := VendorResponse{
		ID:           updatedVendor.ID,
		VendorName:   updatedVendor.VendorName,
		Description:  updatedVendor.Description,
		ContactEmail: updatedVendor.ContactEmail,
		ContactPhone: updatedVendor.ContactPhone,
		Active:       updatedVendor.Active,
		UpdatedBy:    updatedVendor.UpdatedBy,
		CreatedAt:    updatedVendor.CreatedAt,
		UpdatedAt:    updatedVendor.UpdatedAt,
	}

	s.WebResponseOK(w, response)
}

func (s *TranslationServer) Rest_Vendor_Delete(w http.ResponseWriter, r *http.Request, params router.Params) {

	id := params.ByName("Id")

	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for Vendor delete")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	if err := db.DeleteRecord[*CONFIG.Vendor](r.Context(), s.db, id); err != nil {

		log.Err(err).Msg("Failed to delete vendor record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Vendor record not found for deletion")
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrForeignKeyViolation:
			log.Err(err).Str("id", id).Msg("Vendor record cannot be deleted due to foreign key constraints")
			s.WebResponseConflictError(w, dbErr.Err.Error())
			return
		default:
			s.WebResponseServerError(w, "Failed to delete vendor record")
			return
		}
	}
	log.Info().Str("id", id).Msg("Vendor record soft-deleted successfully")
	s.WebResponseNoContent(w)
}
