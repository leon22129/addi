package RBAC

import (
	db "Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

type UserDetailCreateRequest struct {
	UserID     string `json:"user_id" validate:"required,uuid"`
	DetailType string `json:"detail_type" validate:"required,oneof=role page"`
	DetailID   string `json:"detail_id" validate:"required,uuid"`
	Action     string `json:"action" validate:"required,oneof=add remove"`
	Permission int64  `json:"permission" validate:"required"`
}

type UserDetailUpdateRequest struct {
	UserID     *string `json:"user_id" validate:"omitempty,uuid"`
	DetailType *string `json:"detail_type" validate:"omitempty,oneof=role page"`
	DetailID   *string `json:"detail_id" validate:"omitempty,uuid"`
	Action     *string `json:"action" validate:"omitempty,oneof=add remove"`
	Permission *int64  `json:"permission" validate:"omitempty"`
}

type UserDetailResponse struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	DetailType string    `json:"detail_type"`
	DetailID   string    `json:"detail_id"`
	Action     string    `json:"action"`
	Permission int64     `json:"permission"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Rest_RBAC_UserDetail_Get retrieves a single user detail by ID
func (s *RBACController) Rest_RBAC_UserDetail_Get(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	// Validate UUID
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for UserDetail retrieval")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Get user detail from database
	userDetail, err := db.GetRecordById[*RBAC_USERS_DETAIL](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve user detail record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("User detail not found")
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve user detail record")
			return
		}
	}

	// Build response
	response := UserDetailResponse{
		ID:         userDetail.ID,
		UserID:     userDetail.UserID,
		DetailType: userDetail.DetailType,
		DetailID:   userDetail.DetailID,
		Action:     userDetail.Action,
		Permission: userDetail.Permission,
		CreatedAt:  userDetail.CreatedAt,
		UpdatedAt:  userDetail.UpdatedAt,
	}

	s.WebResponseOK(w, response)
}

// Rest_RBAC_UserDetail_List retrieves a list of user details with filtering and pagination
func (s *RBACController) Rest_RBAC_UserDetail_List(w http.ResponseWriter, r *http.Request, _ router.Params) {
	shared.SetCommonHeaders(w)

	// Define search configuration
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{
			"user_id",
			"detail_type",
			"detail_id",
			"action",
			"permission",
			"created_at",
			"updated_at",
		},
		AllowedOrderCols: []string{
			"user_id",
			"detail_type",
			"detail_id",
			"action",
			"created_at",
			"updated_at",
		},
		OrderByDefault: "updated_at DESC",
		MaxLimit:       100,
		DefaultLimit:   10,
	})

	// Parse search parameters
	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Malformed search parameters for user detail list")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	// Execute search query with proper filtering
	userDetails, total, err := db.GetRecords[*RBAC_USERS_DETAIL](
		r.Context(),
		s.db,
		parser.WhereClause,
		parser.OrderByClause,
		parser.Limit,
		parser.Offset,
	)
	if err != nil {
		log.Err(err).Msg("Failed to list user detail records")
		s.WebResponseServerError(w, "Failed to list user detail records")
		return
	}

	// Build response with proper pagination
	response := WebListResponse{
		Data: func() []UserDetailResponse {
			responses := make([]UserDetailResponse, len(userDetails))
			for i, userDetail := range userDetails {
				responses[i] = UserDetailResponse{
					ID:         userDetail.ID,
					UserID:     userDetail.UserID,
					DetailType: userDetail.DetailType,
					DetailID:   userDetail.DetailID,
					Action:     userDetail.Action,
					Permission: userDetail.Permission,
					CreatedAt:  userDetail.CreatedAt,
					UpdatedAt:  userDetail.UpdatedAt,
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

// Rest_RBAC_UserDetail_Create creates a new user detail
func (s *RBACController) Rest_RBAC_UserDetail_Create(w http.ResponseWriter, r *http.Request, _ router.Params) {
	shared.SetCommonHeaders(w)

	// Request struct
	var req UserDetailCreateRequest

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

	// Build user detail model
	userDetail := &RBAC_USERS_DETAIL{
		UserID:     req.UserID,
		DetailType: req.DetailType,
		DetailID:   req.DetailID,
		Action:     req.Action,
		Permission: req.Permission,
	}

	// Validate user detail
	if err := userDetail.Validate(s.Validate); err != nil {
		var validationErrors []WebErrorDetail
		for _, ve := range err.(validator.ValidationErrors) {
			validationErrors = append(validationErrors, WebErrorDetail{
				Field:   ve.Field(),
				Message: userDetail.GetValidationErrorMessage(ve),
			})
		}

		s.WebResponseValidationError(w, validationErrors)
		return
	}

	// Create user detail in database
	if err := db.CreateRecord(r.Context(), s.db, userDetail); err != nil {
		log.Err(err).Msg("Failed to create user detail record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, "User detail with the same combination of user_id, detail_type, detail_id, and action already exists")
			return
		default:
			s.WebResponseServerError(w, "Failed to create user detail record")
			return
		}
	}

	// Build response
	response := UserDetailResponse{
		ID:         userDetail.ID,
		UserID:     userDetail.UserID,
		DetailType: userDetail.DetailType,
		DetailID:   userDetail.DetailID,
		Action:     userDetail.Action,
		Permission: userDetail.Permission,
		CreatedAt:  userDetail.CreatedAt,
		UpdatedAt:  userDetail.UpdatedAt,
	}

	s.WebResponseCreated(w, response)
}

// Rest_RBAC_UserDetail_Update updates an existing user detail
func (s *RBACController) Rest_RBAC_UserDetail_Update(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	// Validate UUID
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for UserDetail update")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Request struct
	var req UserDetailUpdateRequest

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

	// Get existing user detail
	existingUserDetail, err := db.GetRecordById[*RBAC_USERS_DETAIL](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve user detail record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("User detail not found for update")
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve user detail record")
			return
		}
	}

	updated := false

	// Update fields if provided
	if req.UserID != nil {
		existingUserDetail.UserID = *req.UserID
		updated = true
	}
	if req.DetailType != nil {
		existingUserDetail.DetailType = *req.DetailType
		updated = true
	}
	if req.DetailID != nil {
		existingUserDetail.DetailID = *req.DetailID
		updated = true
	}
	if req.Action != nil {
		existingUserDetail.Action = *req.Action
		updated = true
	}
	if req.Permission != nil {
		existingUserDetail.Permission = *req.Permission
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

	// Validate updated user detail
	if err := existingUserDetail.Validate(s.Validate); err != nil {
		var validationErrors []WebErrorDetail
		for _, ve := range err.(validator.ValidationErrors) {
			validationErrors = append(validationErrors, WebErrorDetail{
				Field:   ve.Field(),
				Message: existingUserDetail.GetValidationErrorMessage(ve),
			})
		}

		s.WebResponseValidationError(w, validationErrors)
		return
	}

	// Update user detail in database
	updatedUserDetail, err := db.UpdateRecord(r.Context(), s.db, existingUserDetail)
	if err != nil {
		log.Err(err).Msg("Failed to update user detail record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, "User detail with the same combination of user_id, detail_type, detail_id, and action already exists")
			return
		default:
			s.WebResponseServerError(w, "Failed to update user detail record")
			return
		}
	}

	// Build response
	response := UserDetailResponse{
		ID:         updatedUserDetail.ID,
		UserID:     updatedUserDetail.UserID,
		DetailType: updatedUserDetail.DetailType,
		DetailID:   updatedUserDetail.DetailID,
		Action:     updatedUserDetail.Action,
		Permission: updatedUserDetail.Permission,
		CreatedAt:  updatedUserDetail.CreatedAt,
		UpdatedAt:  updatedUserDetail.UpdatedAt,
	}

	s.WebResponseOK(w, response)
}

// Rest_RBAC_UserDetail_Delete deletes a user detail
func (s *RBACController) Rest_RBAC_UserDetail_Delete(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	// Validate UUID
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for UserDetail delete")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Delete user detail from database
	if err := db.DeleteRecord[*RBAC_USERS_DETAIL](r.Context(), s.db, id); err != nil {
		log.Err(err).Msg("Failed to delete user detail record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("User detail record not found for deletion")
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrForeignKeyViolation:
			log.Err(err).Str("id", id).Msg("User detail record cannot be deleted due to foreign key constraints")
			s.WebResponseConflictError(w, dbErr.Err.Error())
			return
		default:
			s.WebResponseServerError(w, "Failed to delete user detail record")
			return
		}
	}

	log.Info().Str("id", id).Msg("User detail record deleted successfully")
	s.WebResponseNoContent(w)
}
