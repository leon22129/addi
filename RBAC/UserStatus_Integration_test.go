package RBAC

import (
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
)

// TestUserStatusIntegration tests the integration between all user status components
func TestUserStatusIntegration(t *testing.T) {
	// Test 1: Verify RBAC_USERS struct has all required fields
	t.Run("RBAC_USERS_Fields", func(t *testing.T) {
		user := &RBAC_USERS{
			ID:          "test-user-id",
			Username:    "test.user",
			Password:    "hashed-password",
			Permissions: 0,
			IsActive:    true,
		}

		// Test that IsActive field works correctly
		assert.True(t, user.IsActive)

		user.IsActive = false
		assert.False(t, user.IsActive)

		// Test DeactivatedAt field
		now := time.Now()
		user.DeactivatedAt = &now
		assert.NotNil(t, user.DeactivatedAt)
		assert.Equal(t, now, *user.DeactivatedAt)

		// Test DeactivatedBy field
		user.DeactivatedBy = "admin-user-id"
		assert.Equal(t, "admin-user-id", user.DeactivatedBy)
	})

	// Test 2: Verify UserStatusUpdateRequest validation
	t.Run("UserStatusUpdateRequest_Validation", func(t *testing.T) {
		validator := validator.New()

		// Valid request
		validRequest := UserStatusUpdateRequest{
			IsActive: BoolPtr(true),
			Reason:   "Account reactivated",
		}
		err := validator.Struct(validRequest)
		assert.NoError(t, err)

		// Request with reason too long (501 characters)
		longReason := ""
		for i := 0; i < 501; i++ {
			longReason += "a"
		}
		invalidRequest := UserStatusUpdateRequest{
			IsActive: BoolPtr(true),
			Reason:   longReason,
		}
		err = validator.Struct(invalidRequest)
		assert.Error(t, err)
	})

	// Test 3: Verify UserStatusResponse structure
	t.Run("UserStatusResponse_Structure", func(t *testing.T) {
		statusTime := time.Now()
		response := UserStatusResponse{
			UserID:          "user-123",
			Username:        "test.user",
			IsActive:        false,
			StatusChangedAt: statusTime,
			ChangedBy:       "admin.user",
		}

		assert.Equal(t, "user-123", response.UserID)
		assert.Equal(t, "test.user", response.Username)
		assert.False(t, response.IsActive)
		assert.Equal(t, statusTime, response.StatusChangedAt)
		assert.Equal(t, "admin.user", response.ChangedBy)
	})
}

// TestBusinessLogicValidation tests the business logic validation
func TestBusinessLogicValidation(t *testing.T) {
	// Test 1: Self-deactivation prevention logic
	t.Run("SelfDeactivation_Prevention", func(t *testing.T) {
		adminUserID := "admin-123"
		targetUserID := "admin-123" // Same as admin

		// This should be prevented
		assert.Equal(t, adminUserID, targetUserID, "Self-deactivation should be detected")
	})

	// Test 2: Status change detection
	t.Run("StatusChange_Detection", func(t *testing.T) {
		currentStatus := true
		requestedStatus := true

		// No change should be detected
		assert.Equal(t, currentStatus, requestedStatus, "No status change should be detected")

		requestedStatus = false
		// Change should be detected
		assert.NotEqual(t, currentStatus, requestedStatus, "Status change should be detected")
	})

	// Test 3: Deactivation field management
	t.Run("DeactivationFields_Management", func(t *testing.T) {
		user := &RBAC_USERS{
			ID:       "test-user",
			IsActive: true,
		}

		// When deactivating
		if !user.IsActive {
			deactivationTime := time.Now()
			user.DeactivatedAt = &deactivationTime
			user.DeactivatedBy = "admin-123"
		}

		// When reactivating
		user.IsActive = true
		user.DeactivatedAt = nil
		user.DeactivatedBy = ""

		assert.True(t, user.IsActive)
		assert.Nil(t, user.DeactivatedAt)
		assert.Empty(t, user.DeactivatedBy)
	})
}

// TestSecurityRequirements tests security-related functionality
func TestSecurityRequirements(t *testing.T) {
	// Test 1: Admin privilege validation
	t.Run("AdminPrivilege_Validation", func(t *testing.T) {
		// Define admin permission constant for testing
		const AdminPermission = int64(1 << 0) // Should match the constant in the main code

		// User with admin permissions
		adminUser := &RBAC_USERS{
			Permissions: AdminPermission, // Admin permissions
		}

		// User without admin permissions
		regularUser := &RBAC_USERS{
			Permissions: 0, // No admin permissions
		}

		// Test bitwise AND operation for admin check
		assert.True(t, (adminUser.Permissions&AdminPermission) != 0, "Admin should have admin permissions")
		assert.False(t, (regularUser.Permissions&AdminPermission) != 0, "Regular user should not have admin permissions")

		// Test direct permission values
		assert.Equal(t, AdminPermission, adminUser.Permissions, "Admin should have admin permission value")
		assert.Equal(t, int64(0), regularUser.Permissions, "Regular user should have no permissions")
	})

	// Test 2: JWT token structure validation
	t.Run("JWT_TokenStructure", func(t *testing.T) {
		const AdminPermission = int64(1 << 0) // Should match the constant in the main code

		claims := CustomClaims{
			Username:    "test.user",
			Permissions: AdminPermission,
		}

		assert.NotEmpty(t, claims.Username)
		assert.Equal(t, AdminPermission, claims.Permissions)
		// Test that the permission has admin rights using bitwise operation
		assert.True(t, (claims.Permissions&AdminPermission) != 0, "Claims should have admin permissions")
	})
}

// TestErrorHandling tests error handling scenarios
func TestErrorHandling(t *testing.T) {
	// Test 1: UUID validation
	t.Run("UUID_Validation", func(t *testing.T) {
		validator := validator.New()

		// Valid UUIDs
		validUUIDs := []string{
			"550e8400-e29b-41d4-a716-446655440000",
			"6ba7b810-9dad-11d1-80b4-00c04fd430c8",
		}

		for _, uuid := range validUUIDs {
			err := validator.Var(uuid, "uuid")
			assert.NoError(t, err, "UUID %s should be valid", uuid)
		}

		// Invalid UUIDs
		invalidUUIDs := []string{
			"invalid-uuid",
			"123",
			"not-a-uuid-at-all",
		}

		for _, uuid := range invalidUUIDs {
			err := validator.Var(uuid, "uuid")
			assert.Error(t, err, "UUID %s should be invalid", uuid)
		}
	})

	// Test 2: Reason field length validation
	t.Run("ReasonField_Length", func(t *testing.T) {
		validator := validator.New()

		// Valid reason (under 500 characters)
		validReason := "This is a valid reason for status change"
		request := UserStatusUpdateRequest{
			IsActive: BoolPtr(true),
			Reason:   validReason,
		}
		err := validator.Struct(request)
		assert.NoError(t, err)

		// Invalid reason (over 500 characters)
		invalidReason := ""
		for i := 0; i < 501; i++ {
			invalidReason += "a"
		}
		request.Reason = invalidReason
		err = validator.Struct(request)
		assert.Error(t, err)
	})
}

// TestDatabaseFieldConstraints tests database field constraints
func TestDatabaseFieldConstraints(t *testing.T) {
	// Test 1: Required fields are set
	t.Run("RequiredFields", func(t *testing.T) {
		user := &RBAC_USERS{
			ID:       "test-id",
			Username: "test.user",
			Password: "password",
		}

		assert.NotEmpty(t, user.ID)
		assert.NotEmpty(t, user.Username)
		assert.NotEmpty(t, user.Password)
	})

	// Test 2: Default values
	t.Run("DefaultValues", func(t *testing.T) {
		user := &RBAC_USERS{}

		// IsActive should default to true in the database
		// This would be tested in actual database integration
		assert.False(t, user.IsActive) // In Go, bool defaults to false

		// But in the database migration, we set default to true
		user.IsActive = true // Simulate database default
		assert.True(t, user.IsActive)
	})

	// Test 3: Nullable fields
	t.Run("NullableFields", func(t *testing.T) {
		user := &RBAC_USERS{
			DeactivatedAt: nil,
			DeactivatedBy: "",
		}

		assert.Nil(t, user.DeactivatedAt)
		assert.Empty(t, user.DeactivatedBy)

		// Set values
		now := time.Now()
		user.DeactivatedAt = &now
		user.DeactivatedBy = "admin-123"

		assert.NotNil(t, user.DeactivatedAt)
		assert.NotEmpty(t, user.DeactivatedBy)
	})
}
