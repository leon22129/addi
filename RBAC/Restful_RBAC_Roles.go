package RBAC

import (
	db "Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

type RoleCreateRequest struct {
	RoleName string `json:"role_name" validate:"required,min_trimmed=1,max_trimmed=255"`
}

type RoleUpdateRequest struct {
	RoleName *string `json:"role_name" validate:"omitempty,min_trimmed=1,max_trimmed=255"`
}

type RoleResponse struct {
	ID        string    `json:"id"`
	RoleName  string    `json:"role_name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Rest_RBAC_Role_Get retrieves a single role by ID
func (s *RBACController) Rest_RBAC_Role_Get(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	// Validate UUID
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for Role retrieval")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Get role from database
	role, err := db.GetRecordById[*RBAC_ROLES](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve role record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Role not found")
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve role record")
			return
		}
	}

	// Build response
	response := RoleResponse{
		ID:        role.ID,
		RoleName:  role.RoleName,
		CreatedAt: role.CreatedAt,
		UpdatedAt: role.UpdatedAt,
	}

	s.WebResponseOK(w, response)
}

// Rest_RBAC_Role_List retrieves a list of roles with filtering and pagination
func (s *RBACController) Rest_RBAC_Role_List(w http.ResponseWriter, r *http.Request, _ router.Params) {
	shared.SetCommonHeaders(w)

	// Define search configuration
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{
			"role_name",
			"created_at",
			"updated_at",
		},
		AllowedOrderCols: []string{
			"role_name",
			"created_at",
			"updated_at",
		},
		OrderByDefault: "updated_at DESC",
		MaxLimit:       100,
		DefaultLimit:   10,
	})

	// Parse search parameters
	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Malformed search parameters for role list")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	// Execute search query with proper filtering
	roles, total, err := db.GetRecords[*RBAC_ROLES](
		r.Context(),
		s.db,
		parser.WhereClause,
		parser.OrderByClause,
		parser.Limit,
		parser.Offset,
	)
	if err != nil {
		log.Err(err).Msg("Failed to list role records")
		s.WebResponseServerError(w, "Failed to list role records")
		return
	}

	// Build response with proper pagination
	response := WebListResponse{
		Data: func() []RoleResponse {
			responses := make([]RoleResponse, len(roles))
			for i, role := range roles {
				responses[i] = RoleResponse{
					ID:        role.ID,
					RoleName:  role.RoleName,
					CreatedAt: role.CreatedAt,
					UpdatedAt: role.UpdatedAt,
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

// Rest_RBAC_Role_Create creates a new role
func (s *RBACController) Rest_RBAC_Role_Create(w http.ResponseWriter, r *http.Request, _ router.Params) {
	shared.SetCommonHeaders(w)

	// Request struct
	var req RoleCreateRequest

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

	// Normalize role name
	req.RoleName = strings.Join(strings.Fields(req.RoleName), " ")

	// Build role model
	role := &RBAC_ROLES{
		RoleName: strings.TrimSpace(req.RoleName),
	}

	// Validate role
	if err := role.Validate(s.Validate); err != nil {
		var validationErrors []WebErrorDetail
		for _, ve := range err.(validator.ValidationErrors) {
			validationErrors = append(validationErrors, WebErrorDetail{
				Field:   ve.Field(),
				Message: role.GetValidationErrorMessage(ve),
			})
		}

		s.WebResponseValidationError(w, validationErrors)
		return
	}

	// Create role in database
	if err := db.CreateRecord(r.Context(), s.db, role); err != nil {
		log.Err(err).Msg("Failed to create role record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Role with name '%s' already exists", role.RoleName))
			return
		default:
			s.WebResponseServerError(w, "Failed to create role record")
			return
		}
	}

	// Build response
	response := RoleResponse{
		ID:        role.ID,
		RoleName:  role.RoleName,
		CreatedAt: role.CreatedAt,
		UpdatedAt: role.UpdatedAt,
	}

	s.WebResponseCreated(w, response)
}

// Rest_RBAC_Role_Update updates an existing role
func (s *RBACController) Rest_RBAC_Role_Update(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	// Validate UUID
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for Role update")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Request struct
	var req RoleUpdateRequest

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

	// Get existing role
	existingRole, err := db.GetRecordById[*RBAC_ROLES](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve role record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Role not found for update")
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve role record")
			return
		}
	}

	updated := false

	// Update fields if provided
	if req.RoleName != nil {
		existingRole.RoleName = strings.TrimSpace(*req.RoleName)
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

	// Validate updated role
	if err := existingRole.Validate(s.Validate); err != nil {
		var validationErrors []WebErrorDetail
		for _, ve := range err.(validator.ValidationErrors) {
			validationErrors = append(validationErrors, WebErrorDetail{
				Field:   ve.Field(),
				Message: existingRole.GetValidationErrorMessage(ve),
			})
		}

		s.WebResponseValidationError(w, validationErrors)
		return
	}

	// Update role in database
	updatedRole, err := db.UpdateRecord(r.Context(), s.db, existingRole)
	if err != nil {
		log.Err(err).Msg("Failed to update role record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("Role with name '%s' already exists", existingRole.RoleName))
			return
		default:
			s.WebResponseServerError(w, "Failed to update role record")
			return
		}
	}

	// Build response
	response := RoleResponse{
		ID:        updatedRole.ID,
		RoleName:  updatedRole.RoleName,
		CreatedAt: updatedRole.CreatedAt,
		UpdatedAt: updatedRole.UpdatedAt,
	}

	s.WebResponseOK(w, response)
}

// Rest_RBAC_Role_Delete deletes a role
func (s *RBACController) Rest_RBAC_Role_Delete(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	// Validate UUID
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for Role delete")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Delete role from database
	if err := db.DeleteRecord[*RBAC_ROLES](r.Context(), s.db, id); err != nil {
		log.Err(err).Msg("Failed to delete role record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("Role record not found for deletion")
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrForeignKeyViolation:
			log.Err(err).Str("id", id).Msg("Role record cannot be deleted due to foreign key constraints")
			s.WebResponseConflictError(w, dbErr.Err.Error())
			return
		default:
			s.WebResponseServerError(w, "Failed to delete role record")
			return
		}
	}

	log.Info().Str("id", id).Msg("Role record deleted successfully")
	s.WebResponseNoContent(w)
}
