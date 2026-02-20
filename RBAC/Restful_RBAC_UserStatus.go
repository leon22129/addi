package RBAC

import (
	"Translator/XSERVICE/CONFIG"
	db "Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
	"gorm.io/datatypes"
)

// Permission constants
const (
	AdminPermission = int64(1 << 0) // Admin permission bit (value: 1)
)

// Rest_RBAC_User_Status_Update handles PUT /api/auth/users/{id}/status
func (s *RBACController) Rest_RBAC_User_Status_Update(w http.ResponseWriter, r *http.Request, params router.Params) {
	shared.SetCommonHeaders(w)

	userID := params.ByName("Id")

	// Validate UUID format
	if err := s.Validate.Var(userID, "uuid"); err != nil {
		log.Err(err).Str("id", userID).Msg("Invalid UUID for user status update")
		s.WebResponseValidationError(w, []WebErrorDetail{
			{
				Field:   "id",
				Message: "id must be a valid UUID",
			},
		})
		return
	}

	// Extract and validate JWT token for admin privileges
	adminUserID, err := s.extractAdminUserFromJWT(r)
	if err != nil {
		log.Err(err).Msg("Failed to extract admin user from JWT")
		s.WebResponseForbidden(w, "Admin privileges required")
		return
	}

	// Check for self-deactivation attempt
	if adminUserID == userID {
		log.Warn().Str("admin_id", adminUserID).Str("target_id", userID).Msg("Admin attempted self-deactivation")
		s.WebResponseForbidden(w, "Administrators cannot deactivate their own accounts")
		return
	}

	// Parse request body
	var request UserStatusUpdateRequest
	if err := s.WebBindJSONRequest(r, &request); err != nil {
		// Handle validation errors
		var validationErrors *WebFieldValidationErrors
		var malformedRequest *WebMalformedRequestError

		if errors.As(err, &validationErrors) {
			s.WebResponseValidationError(w, validationErrors.Details)
			return
		}

		if errors.As(err, &malformedRequest) {
			s.WebResponseMalformedRequest(w, malformedRequest.Message)
			return
		}

		log.Err(err).Msg("Error parsing user status update request")
		s.WebResponseServerError(w, "Failed to parse JSON request")
		return
	}

	// Validate request using struct validation
	if err := s.Validate.Struct(request); err != nil {
		var validationErrors []WebErrorDetail
		for _, ve := range err.(validator.ValidationErrors) {
			validationErrors = append(validationErrors, WebErrorDetail{
				Field:   ve.Field(),
				Message: ve.Tag() + " validation failed",
			})
		}
		s.WebResponseValidationError(w, validationErrors)
		return
	}

	// Get target user from database
	targetUser, err := db.GetRecordById[*RBAC_USERS](r.Context(), s.db, userID)
	if err != nil {
		dbErr := shared.ParseDBError(err)
		log.Err(err).Str("id", userID).Msg("Failed to retrieve user record")
		switch dbErr.Type {
		case shared.ErrRecordNotFound:
			s.WebResponseResourceNotFound(w)
			return
		default:
			s.WebResponseServerError(w, "Failed to retrieve user record")
			return
		}
	}

	// Check if status is already set to requested value
	if targetUser.IsActive == BoolVal(request.IsActive) {
		s.WebResponseConflictError(w, "User status is already set to the requested value")
		return
	}

	// Get admin user information for logging
	adminUser, err := db.GetRecordById[*RBAC_USERS](r.Context(), s.db, adminUserID)
	if err != nil {
		log.Err(err).Str("admin_id", adminUserID).Msg("Failed to retrieve admin user record")
		s.WebResponseServerError(w, "Failed to retrieve admin user record")
		return
	}

	// Store previous status for logging
	previousStatus := targetUser.IsActive
	statusChangedAt := time.Now()

	// Update user status
	targetUser.IsActive = BoolVal(request.IsActive)
	if BoolVal(request.IsActive) {
		// Reactivating user - clear deactivation fields
		targetUser.DeactivatedAt = nil
		targetUser.DeactivatedBy = ""
	} else {
		// Deactivating user - set deactivation fields
		targetUser.DeactivatedAt = &statusChangedAt
		targetUser.DeactivatedBy = adminUserID
	}

	// Update user in database
	_, err = db.UpdateRecord(r.Context(), s.db, targetUser)
	if err != nil {
		log.Err(err).Str("user_id", userID).Msg("Failed to update user status")
		s.WebResponseServerError(w, "Failed to update user status")
		return
	}

	// Create admin log entry
	s.logUserStatusChange(r.Context(), targetUser.ID, previousStatus, BoolVal(request.IsActive), request.Reason, adminUserID)

	// Build response
	response := UserStatusResponse{
		UserID:          targetUser.ID,
		Username:        targetUser.Username,
		IsActive:        targetUser.IsActive,
		StatusChangedAt: statusChangedAt,
		ChangedBy:       adminUser.Username,
	}

	s.WebResponseOK(w, response)
}

// extractAdminUserFromJWT extracts the admin user ID from JWT token and validates admin privileges
func (s *RBACController) extractAdminUserFromJWT(r *http.Request) (string, error) {
	// Extract JWT token from Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", fmt.Errorf("missing Authorization header")
	}

	// Remove "Bearer " prefix
	tokenString := ""
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		tokenString = authHeader[7:]
	} else {
		return "", fmt.Errorf("invalid Authorization header format")
	}

	// Parse and validate JWT token
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})

	if err != nil {
		return "", fmt.Errorf("invalid JWT token: %v", err)
	}

	claims, ok := token.Claims.(*CustomClaims)
	if !ok || !token.Valid {
		return "", fmt.Errorf("invalid JWT claims")
	}

	// Find user by username to get user ID and validate admin privileges
	whereClause := []map[string]interface{}{
		{"username = ?": claims.Username},
		{"is_active = ?": true}, // Only allow active admins
	}

	foundUsers, _, err := db.GetRecords[*RBAC_USERS](
		r.Context(),
		s.db,
		whereClause,
		"",
		1,
		0,
	)

	if err != nil || len(foundUsers) == 0 {
		return "", fmt.Errorf("admin user not found or inactive")
	}

	adminUser := foundUsers[0]

	// Check if user has admin privileges using bitwise AND operation
	if adminUser.Permissions&AdminPermission == 0 {
		return "", fmt.Errorf("insufficient admin privileges")
	}

	return adminUser.ID, nil
}

// logUserStatusChange creates an admin log entry for user status changes
func (s *RBACController) logUserStatusChange(ctx context.Context, targetUserID string, previousStatus, newStatus bool, reason, adminUserID string) {
	// Create action data JSON
	actionData := map[string]interface{}{
		"target_user_id":  targetUserID,
		"previous_status": previousStatus,
		"new_status":      newStatus,
		"reason":          reason,
		"admin_user_id":   adminUserID,
	}

	jsonData, err := json.Marshal(actionData)
	if err != nil {
		log.Err(err).Msg("Failed to marshal action data for admin log")
		return
	}

	// Create admin log entry
	adminLog := &CONFIG.AdminLogs{
		ActionType:   "UPDATE",
		ActionSource: "USER_STATUS_API",
		ActionData:   datatypes.JSON(jsonData),
		ActionResult: "SUCCESS",
		UpdatedBy:    adminUserID,
	}

	// Save admin log
	if err := s.db.Create(adminLog).Error; err != nil {
		log.Err(err).Msg("Failed to create admin log entry")
	}
}
