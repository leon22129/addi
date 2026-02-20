package RBAC

import "time"

// UserStatusUpdateRequest represents the request structure for updating user status
type UserStatusUpdateRequest struct {
	IsActive *bool  `json:"is_active" validate:"required"`
	Reason   string `json:"reason" validate:"omitempty,max=500"`
}

// UserStatusResponse represents the response structure for user status operations
type UserStatusResponse struct {
	UserID          string    `json:"user_id"`
	Username        string    `json:"username"`
	IsActive        bool      `json:"is_active"`
	StatusChangedAt time.Time `json:"status_changed_at"`
	ChangedBy       string    `json:"changed_by"`
}

// Helper functions for bool pointer operations
// BoolPtr returns a pointer to the given bool value
func BoolPtr(b bool) *bool {
	return &b
}

// BoolVal returns the value of the bool pointer, or false if nil
func BoolVal(b *bool) bool {
	if b == nil {
		return false
	}
	return *b
}
