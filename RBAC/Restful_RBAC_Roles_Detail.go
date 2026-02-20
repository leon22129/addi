package RBAC

import (
	db "Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"fmt"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

type RoleDetailCreateRequest struct {
	RoleID    string `json:"role_id" validate:"required,uuid"`
	PageID    string `json:"page_id" validate:"required,uuid"`
	CRUDValue int    `json:"crud_value" validate:"required"`
	PageValue int    `json:"page_value" validate:"required"`
}

type RoleDetailUpdateRequest struct {
	RoleID    *string `json:"role_id" validate:"omitempty,uuid"`
	PageID    *string `json:"page_id" validate:"omitempty,uuid"`
	CRUDValue *int    `json:"crud_value" validate:"omitempty"`
	PageValue *int    `json:"page_value" validate:"omitempty"`
}

type RoleDetailResponse struct {
	ID        string    `json:"id"`
	RoleID    string    `json:"role_id"`
	PageID    string    `json:"page_id"`
	CRUDValue int       `json:"crud_value"`
	PageValue int       `json:"page_value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Rest_RBAC_RoleDetail_Get retrieves a single role detail by ID
func (s *RBACController) Rest_RBAC_RoleDetail_Get(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	// Validate UUID
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for RoleDetail retrieval")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Get role detail from database
	roleDetail, err := db.GetRecordById[*RBAC_ROLES_DETAIL](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve role detail record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Role detail not found")
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve role detail record")
			return
		}
	}

	// Build response
	response := RoleDetailResponse{
		ID:        roleDetail.ID,
		RoleID:    roleDetail.RoleID,
		PageID:    roleDetail.PageID,
		CRUDValue: roleDetail.CRUDValue,
		PageValue: roleDetail.PageValue,
		CreatedAt: roleDetail.CreatedAt,
		UpdatedAt: roleDetail.UpdatedAt,
	}

	s.WebResponseOK(w, response)
}

// Rest_RBAC_RoleDetail_List retrieves a list of role details with filtering and pagination
func (s *RBACController) Rest_RBAC_RoleDetail_List(w http.ResponseWriter, r *http.Request, _ router.Params) {
	shared.SetCommonHeaders(w)

	// Define search configuration
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{
			"role_id",
			"page_id",
			"crud_value",
			"page_value",
			"created_at",
			"updated_at",
		},
		AllowedOrderCols: []string{
			"role_id",
			"page_id",
			"created_at",
			"updated_at",
		},
		OrderByDefault: "updated_at DESC",
		MaxLimit:       100,
		DefaultLimit:   10,
	})

	// Parse search parameters
	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Malformed search parameters for role detail list")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	// Execute search query with proper filtering
	roleDetails, total, err := db.GetRecords[*RBAC_ROLES_DETAIL](
		r.Context(),
		s.db,
		parser.WhereClause,
		parser.OrderByClause,
		parser.Limit,
		parser.Offset,
	)
	if err != nil {
		log.Err(err).Msg("Failed to list role detail records")
		s.WebResponseServerError(w, "Failed to list role detail records")
		return
	}

	// Build response with proper pagination
	response := WebListResponse{
		Data: func() []RoleDetailResponse {
			responses := make([]RoleDetailResponse, len(roleDetails))
			for i, roleDetail := range roleDetails {
				responses[i] = RoleDetailResponse{
					ID:        roleDetail.ID,
					RoleID:    roleDetail.RoleID,
					PageID:    roleDetail.PageID,
					CRUDValue: roleDetail.CRUDValue,
					PageValue: roleDetail.PageValue,
					CreatedAt: roleDetail.CreatedAt,
					UpdatedAt: roleDetail.UpdatedAt,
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

// Rest_RBAC_RoleDetail_Create creates a new role detail
func (s *RBACController) Rest_RBAC_RoleDetail_Create(w http.ResponseWriter, r *http.Request, _ router.Params) {
	shared.SetCommonHeaders(w)

	// Request struct
	var req RoleDetailCreateRequest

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

	// Build role detail model
	roleDetail := &RBAC_ROLES_DETAIL{
		RoleID:    req.RoleID,
		PageID:    req.PageID,
		CRUDValue: req.CRUDValue,
		PageValue: req.PageValue,
	}

	// Validate role detail
	if err := roleDetail.Validate(s.Validate); err != nil {
		var validationErrors []WebErrorDetail
		for _, ve := range err.(validator.ValidationErrors) {
			validationErrors = append(validationErrors, WebErrorDetail{
				Field:   ve.Field(),
				Message: roleDetail.GetValidationErrorMessage(ve),
			})
		}

		s.WebResponseValidationError(w, validationErrors)
		return
	}

	// Create role detail in database
	if err := db.CreateRecord(r.Context(), s.db, roleDetail); err != nil {
		log.Err(err).Msg("Failed to create role detail record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Role detail with the same combination of role_id '%s' and page_id '%s' already exists", roleDetail.RoleID, roleDetail.PageID))
			return
		default:
			s.WebResponseServerError(w, "Failed to create role detail record")
			return
		}
	}

	// Build response
	response := RoleDetailResponse{
		ID:        roleDetail.ID,
		RoleID:    roleDetail.RoleID,
		PageID:    roleDetail.PageID,
		CRUDValue: roleDetail.CRUDValue,
		PageValue: roleDetail.PageValue,
		CreatedAt: roleDetail.CreatedAt,
		UpdatedAt: roleDetail.UpdatedAt,
	}

	s.WebResponseCreated(w, response)
}

// Rest_RBAC_RoleDetail_Update updates an existing role detail
func (s *RBACController) Rest_RBAC_RoleDetail_Update(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	// Validate UUID
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for RoleDetail update")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Request struct
	var req RoleDetailUpdateRequest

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

	// Get existing role detail
	existingRoleDetail, err := db.GetRecordById[*RBAC_ROLES_DETAIL](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve role detail record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Role detail not found for update")
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve role detail record")
			return
		}
	}

	updated := false

	// Update fields if provided
	if req.RoleID != nil {
		existingRoleDetail.RoleID = *req.RoleID
		updated = true
	}
	if req.PageID != nil {
		existingRoleDetail.PageID = *req.PageID
		updated = true
	}
	if req.CRUDValue != nil {
		existingRoleDetail.CRUDValue = *req.CRUDValue
		updated = true
	}
	if req.PageValue != nil {
		existingRoleDetail.PageValue = *req.PageValue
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

	// Validate updated role detail
	if err := existingRoleDetail.Validate(s.Validate); err != nil {
		var validationErrors []WebErrorDetail
		for _, ve := range err.(validator.ValidationErrors) {
			validationErrors = append(validationErrors, WebErrorDetail{
				Field:   ve.Field(),
				Message: existingRoleDetail.GetValidationErrorMessage(ve),
			})
		}

		s.WebResponseValidationError(w, validationErrors)
		return
	}

	// Update role detail in database
	updatedRoleDetail, err := db.UpdateRecord(r.Context(), s.db, existingRoleDetail)
	if err != nil {
		log.Err(err).Msg("Failed to update role detail record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Role detail with the same combination of role_id '%s' and page_id '%s' already exists", existingRoleDetail.RoleID, existingRoleDetail.PageID))
			return
		default:
			s.WebResponseServerError(w, "Failed to update role detail record")
			return
		}
	}

	// Build response
	response := RoleDetailResponse{
		ID:        updatedRoleDetail.ID,
		RoleID:    updatedRoleDetail.RoleID,
		PageID:    updatedRoleDetail.PageID,
		CRUDValue: updatedRoleDetail.CRUDValue,
		PageValue: updatedRoleDetail.PageValue,
		CreatedAt: updatedRoleDetail.CreatedAt,
		UpdatedAt: updatedRoleDetail.UpdatedAt,
	}

	s.WebResponseOK(w, response)
}

// Rest_RBAC_RoleDetail_Delete deletes a role detail
func (s *RBACController) Rest_RBAC_RoleDetail_Delete(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	// Validate UUID
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for RoleDetail delete")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Delete role detail from database
	if err := db.DeleteRecord[*RBAC_ROLES_DETAIL](r.Context(), s.db, id); err != nil {
		log.Err(err).Msg("Failed to delete role detail record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Role detail record not found for deletion")
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrForeignKeyViolation:
			log.Err(err).Str("id", id).Msg("Role detail record cannot be deleted due to foreign key constraints")
			s.WebResponseConflictError(w, dbErr.Err.Error())
			return
		default:
			s.WebResponseServerError(w, "Failed to delete role detail record")
			return
		}
	}

	log.Info().Str("id", id).Msg("Role detail record deleted successfully")
	s.WebResponseNoContent(w)
}
