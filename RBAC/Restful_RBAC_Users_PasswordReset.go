package RBAC

import (
	db "Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"math"
	"net/http"
	"time"

	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
)

// UserPasswordResetRequest represents the request body for user password reset
type UserPasswordResetRequest struct {
	NewPassword     string `json:"new_password" validate:"required,min=8,max=128,password_strength"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=NewPassword"`
	ResetByAdmin    bool   `json:"reset_by_admin,omitempty"`
}

// UserPasswordResetResponse represents the response body for successful password reset
type UserPasswordResetResponse struct {
	UserID         string    `json:"user_id"`
	ResetTimestamp time.Time `json:"reset_timestamp"`
	Message        string    `json:"message"`
}

// Rest_RBAC_User_ResetPassword handles password reset for users,
// this endpoint allows an admin to reset a user's password.
// It validates the user ID, checks if the user exists, validates the new password,
// encrypts the new password, updates the user record, and logs the action.
// parameters :  w http.ResponseWriter - the HTTP response writer,
// r *http.Request - the HTTP request containing the user ID and new password
// params router.Params - the URL parameters containing the user ID
// returns : response with appropriate status codes and messages
func (s *RBACController) Rest_RBAC_User_ResetPassword(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	// --- Authorization ---
	// Extract claims from the JWT token to identify the authenticated user.
	claims, err := s.GetClaimsFromRequest(r)
	if err != nil {
		s.WebResponseForbidden(w, "Invalid or missing authentication token.")
		return
	}
	id := params.ByName("Id")

	// Validate UUID format
	if err := s.Validate.Var(id, "uuid"); err != nil {
		log.Err(err).Str("id", id).Msg("Invalid UUID for user password reset")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Request struct
	var req UserPasswordResetRequest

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

	// --- Authorization Check ---
	isActingAdmin := claims.Permissions == math.MaxInt64

	if req.ResetByAdmin {
		// If the "reset_by_admin" flag is true, only an admin can proceed.
		if !isActingAdmin {
			log.Warn().Str("user_id", claims.UserID).Msg("Non-admin user attempted an admin password reset.")
			s.WebResponseForbidden(w, "You do not have permission to perform this action.")
			return
		}
	} else {
		// If it's a user-initiated reset, the authenticated user's ID must match the target ID.
		if claims.UserID != id {
			log.Warn().Str("user_id", claims.UserID).Str("target_id", id).Msg("User attempted to reset another user's password.")
			s.WebResponseForbidden(w, "You can only reset your own password.")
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
			log.Err(err).Str("id", id).Msg("User not found for password reset")
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve user record")
			return
		}
		return
	}

	// Encrypt new password
	encryptedPassword, err := s.EncryptPassword(req.NewPassword)
	if err != nil {
		log.Err(err).Str("id", id).Msg("Failed to encrypt new password")
		s.WebResponseServerError(w, "An unexpected error occurred while processing your request: Failed to encrypt password")
		return
	}

	// Update user password
	existingUser.Password = encryptedPassword
	updatedUser, err := db.UpdateRecord(r.Context(), s.db, existingUser)

	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", id).Msg("Failed to update user password")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
		default:
			s.WebResponseServerError(w, "Failed to update user password")
		}
		return
	}

	// Build response
	response := UserPasswordResetResponse{
		UserID:         updatedUser.ID,
		ResetTimestamp: updatedUser.UpdatedAt,
		Message:        "Password has been reset successfully.",
	}

	log.Info().Str("user_id", updatedUser.ID).Bool("by_admin", req.ResetByAdmin).Msg("User password was reset successfully")
	s.WebResponseOK(w, response)
}
