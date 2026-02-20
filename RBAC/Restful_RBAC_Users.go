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

type UserCreateRequest struct {
	Username     string `json:"username" validate:"required,min_trimmed=1,max_trimmed=255"`
	EmailAddress string `json:"email_address" validate:"omitempty,email"`
	Password     string `json:"password" validate:"required,min_trimmed=1,password_strength"`
	Permissions  int64  `json:"permissions" validate:"required"`
}

type UserUpdateRequest struct {
	Username     *string `json:"username" validate:"omitempty,min_trimmed=1,max_trimmed=255"`
	EmailAddress *string `json:"email_address" validate:"omitempty,email"`
	Password     *string `json:"password" validate:"omitempty,min_trimmed=1,password_strength"`
	Permissions  *int64  `json:"permissions" validate:"omitempty"`
}

type UserResponse struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	EmailAddress string    `json:"email_address"`
	Permissions  int64     `json:"permissions"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Rest_RBAC_User_Get retrieves a single user by ID
func (s *RBACController) Rest_RBAC_User_Get(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	// Validate UUID
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for User retrieval")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Get user from database
	user, err := db.GetRecordById[*RBAC_USERS](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve user record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("User not found")
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve user record")
			return
		}
	}

	// Build response
	response := UserResponse{
		ID:           user.ID,
		Username:     user.Username,
		EmailAddress: user.EmailAddress,
		Permissions:  user.Permissions,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
	}

	s.WebResponseOK(w, response)
}

// Rest_RBAC_User_List retrieves a list of users with filtering and pagination
func (s *RBACController) Rest_RBAC_User_List(w http.ResponseWriter, r *http.Request, _ router.Params) {
	shared.SetCommonHeaders(w)

	// Define search configuration
	parser := NewSearchParser(SearchParserConfig{
		AllowedSearchCols: []string{
			"username",
			"email_address",
			"permissions",
			"created_at",
			"updated_at",
		},
		AllowedOrderCols: []string{
			"username",
			"created_at",
			"updated_at",
		},
		OrderByDefault: "updated_at DESC",
		MaxLimit:       100,
		DefaultLimit:   10,
	})

	// Parse search parameters
	if err := parser.Parse(r.URL.Query()); err != nil {
		log.Err(err).Msg("Malformed search parameters for user list")
		s.WebResponseMalformedRequest(w, err.Error())
		return
	}

	// Execute search query with proper filtering
	users, total, err := db.GetRecords[*RBAC_USERS](
		r.Context(),
		s.db,
		parser.WhereClause,
		parser.OrderByClause,
		parser.Limit,
		parser.Offset,
	)
	if err != nil {
		log.Err(err).Msg("Failed to list user records")
		s.WebResponseServerError(w, "Failed to list user records")
		return
	}

	// Build response with proper pagination
	response := WebListResponse{
		Data: func() []UserResponse {
			responses := make([]UserResponse, len(users))
			for i, user := range users {
				responses[i] = UserResponse{
					ID:           user.ID,
					Username:     user.Username,
					EmailAddress: user.EmailAddress,
					Permissions:  user.Permissions,
					CreatedAt:    user.CreatedAt,
					UpdatedAt:    user.UpdatedAt,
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

// Rest_RBAC_User_Create creates a new user
func (s *RBACController) Rest_RBAC_User_Create(w http.ResponseWriter, r *http.Request, _ router.Params) {
	shared.SetCommonHeaders(w)

	// Request struct
	var req UserCreateRequest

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

	// Normalize username
	req.Username = strings.Join(strings.Fields(req.Username), " ")

	encryptedPassword, err := s.EncryptPassword(strings.TrimSpace(req.Password))
	if err != nil {
		log.Err(err).Msg("Failed to encrypt password during user creation")
		s.WebResponseServerError(w, "Failed to process user creation request")
		return
	}
	// Build user model
	user := &RBAC_USERS{
		Username:     strings.TrimSpace(req.Username),
		EmailAddress: strings.TrimSpace(req.EmailAddress),
		Password:     encryptedPassword,
		Permissions:  req.Permissions,
	}

	// Validate user
	if err := user.Validate(s.Validate); err != nil {
		var validationErrors []WebErrorDetail
		for _, ve := range err.(validator.ValidationErrors) {
			validationErrors = append(validationErrors, WebErrorDetail{
				Field:   ve.Field(),
				Message: user.GetValidationErrorMessage(ve),
			})
		}

		s.WebResponseValidationError(w, validationErrors)
		return
	}

	// Create user in database
	if err := db.CreateRecord(r.Context(), s.db, user); err != nil {
		log.Err(err).Msg("Failed to create user record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("User with username '%s' already exists", user.Username))
			return
		default:
			s.WebResponseServerError(w, "Failed to create user record")
			return
		}
	}

	// Build response
	response := UserResponse{
		ID:           user.ID,
		Username:     user.Username,
		EmailAddress: user.EmailAddress,
		Permissions:  user.Permissions,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
	}

	s.WebResponseCreated(w, response)
}

// Rest_RBAC_User_Update updates an existing user
func (s *RBACController) Rest_RBAC_User_Update(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	// Validate UUID
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for User update")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Request struct
	var req UserUpdateRequest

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

	// Get existing user
	existingUser, err := db.GetRecordById[*RBAC_USERS](r.Context(), s.db, id)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to retrieve user record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("User not found for update")
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve user record")
			return
		}
	}

	updated := false

	// Update fields if provided
	if req.Username != nil {
		existingUser.Username = strings.TrimSpace(*req.Username)
		updated = true
	}
	if req.EmailAddress != nil {
		existingUser.EmailAddress = strings.TrimSpace(*req.EmailAddress)
		updated = true
	}
	if req.Password != nil {
		existingUser.Password = strings.TrimSpace(*req.Password)
		updated = true
	}
	if req.Permissions != nil {
		existingUser.Permissions = *req.Permissions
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

	// Validate updated user
	if err := existingUser.Validate(s.Validate); err != nil {
		var validationErrors []WebErrorDetail
		for _, ve := range err.(validator.ValidationErrors) {
			validationErrors = append(validationErrors, WebErrorDetail{
				Field:   ve.Field(),
				Message: existingUser.GetValidationErrorMessage(ve),
			})
		}

		s.WebResponseValidationError(w, validationErrors)
		return
	}

	// Update user in database
	updatedUser, err := db.UpdateRecord(r.Context(), s.db, existingUser)
	if err != nil {
		log.Err(err).Msg("Failed to update user record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrDuplicateEntry:
			s.WebResponseConflictError(w, fmt.Sprintf("User with username '%s' already exists", existingUser.Username))
			return
		default:
			s.WebResponseServerError(w, "Failed to update user record")
			return
		}
	}

	// Build response
	response := UserResponse{
		ID:           updatedUser.ID,
		Username:     updatedUser.Username,
		EmailAddress: updatedUser.EmailAddress,
		Permissions:  updatedUser.Permissions,
		CreatedAt:    updatedUser.CreatedAt,
		UpdatedAt:    updatedUser.UpdatedAt,
	}

	s.WebResponseOK(w, response)
}

// Rest_RBAC_User_Delete deletes a user
func (s *RBACController) Rest_RBAC_User_Delete(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	id := params.ByName("Id")

	// Validate UUID
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for User delete")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Delete user from database
	if err := db.DeleteRecord[*RBAC_USERS](r.Context(), s.db, id); err != nil {
		log.Err(err).Msg("Failed to delete user record")
		dbErr := shared.ParseDBError(err)
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			log.Err(err).Str("id", id).Msg("User record not found for deletion")
			s.WebResponseResourceNotFound(w)
			return
		case shared.ErrForeignKeyViolation:
			log.Err(err).Str("id", id).Msg("User record cannot be deleted due to foreign key constraints")
			s.WebResponseConflictError(w, dbErr.Err.Error())
			return
		default:
			s.WebResponseServerError(w, "Failed to delete user record")
			return
		}
	}

	log.Info().Str("id", id).Msg("User record deleted successfully")
	s.WebResponseNoContent(w)
}
