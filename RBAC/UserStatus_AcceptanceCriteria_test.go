package RBAC

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// TestAcceptanceCriteria_RequestResponseFormats verifies that our structures match the acceptance criteria exactly
func TestAcceptanceCriteria_RequestResponseFormats(t *testing.T) {
	// Test Request Format from acceptance criteria:
	// {
	//  "is_active": true,
	//  "reason": "Account reactivated after security review"
	// }

	expectedRequestJSON := `{"is_active":true,"reason":"Account reactivated after security review"}`
	request := UserStatusUpdateRequest{
		IsActive: BoolPtr(true),
		Reason:   "Account reactivated after security review",
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	if string(jsonData) != expectedRequestJSON {
		t.Errorf("Request JSON doesn't match expected format.\nExpected: %s\nGot: %s", expectedRequestJSON, string(jsonData))
	}

	// Test Response Format from acceptance criteria:
	// {
	//  "user_id": "uuid-string",
	//  "username": "user.name",
	//  "is_active": true,
	//  "status_changed_at": "2024-01-15T10:30:00Z",
	//  "changed_by": "admin.username"
	// }

	statusTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	response := UserStatusResponse{
		UserID:          "550e8400-e29b-41d4-a716-446655440000",
		Username:        "user.name",
		IsActive:        true,
		StatusChangedAt: statusTime,
		ChangedBy:       "admin.username",
	}

	jsonData, err = json.Marshal(response)
	if err != nil {
		t.Fatalf("Failed to marshal response: %v", err)
	}

	// Parse JSON to verify structure
	var parsed map[string]interface{}
	err = json.Unmarshal(jsonData, &parsed)
	if err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	// Verify all required fields are present with correct types
	if userID, ok := parsed["user_id"].(string); !ok || userID != "550e8400-e29b-41d4-a716-446655440000" {
		t.Errorf("user_id field incorrect. Expected string '550e8400-e29b-41d4-a716-446655440000', got %v", parsed["user_id"])
	}

	if username, ok := parsed["username"].(string); !ok || username != "user.name" {
		t.Errorf("username field incorrect. Expected string 'user.name', got %v", parsed["username"])
	}

	if isActive, ok := parsed["is_active"].(bool); !ok || isActive != true {
		t.Errorf("is_active field incorrect. Expected bool true, got %v", parsed["is_active"])
	}

	if statusChangedAt, ok := parsed["status_changed_at"].(string); !ok || !strings.Contains(statusChangedAt, "2024-01-15T10:30:00") {
		t.Errorf("status_changed_at field incorrect. Expected timestamp string containing '2024-01-15T10:30:00', got %v", parsed["status_changed_at"])
	}

	if changedBy, ok := parsed["changed_by"].(string); !ok || changedBy != "admin.username" {
		t.Errorf("changed_by field incorrect. Expected string 'admin.username', got %v", parsed["changed_by"])
	}
}

// TestAcceptanceCriteria_ValidationRules verifies the validation rules match the acceptance criteria
func TestAcceptanceCriteria_ValidationRules(t *testing.T) {
	// Test UserStatusUpdateRequest validation rules:
	// - is_active field is required boolean
	// - reason field is optional, max 500 characters

	// Test with empty request (should work since validation is handled at handler level)
	emptyRequest := UserStatusUpdateRequest{}
	jsonData, err := json.Marshal(emptyRequest)
	if err != nil {
		t.Fatalf("Failed to marshal empty request: %v", err)
	}

	// Should produce valid JSON
	expectedEmpty := `{"is_active":null,"reason":""}`
	if string(jsonData) != expectedEmpty {
		t.Errorf("Empty request JSON doesn't match expected format.\nExpected: %s\nGot: %s", expectedEmpty, string(jsonData))
	}

	// Test with maximum reason length (500 characters)
	longReason := strings.Repeat("a", 500)
	maxRequest := UserStatusUpdateRequest{
		IsActive: BoolPtr(true),
		Reason:   longReason,
	}

	jsonData, err = json.Marshal(maxRequest)
	if err != nil {
		t.Fatalf("Failed to marshal max length request: %v", err)
	}

	var parsed UserStatusUpdateRequest
	err = json.Unmarshal(jsonData, &parsed)
	if err != nil {
		t.Fatalf("Failed to parse max length request: %v", err)
	}

	if len(parsed.Reason) != 500 {
		t.Errorf("Max length reason field incorrect. Expected 500 characters, got %d", len(parsed.Reason))
	}
}

// TestStructureCompleteness verifies all required structures are implemented
func TestStructureCompleteness(t *testing.T) {
	// Test that UserStatusUpdateRequest has all required fields
	request := UserStatusUpdateRequest{
		IsActive: BoolPtr(true),
		Reason:   "test",
	}

	if BoolVal(request.IsActive) != true {
		t.Error("UserStatusUpdateRequest.IsActive field not working correctly")
	}

	if request.Reason != "test" {
		t.Error("UserStatusUpdateRequest.Reason field not working correctly")
	}

	// Test that UserStatusResponse has all required fields
	testTime := time.Now()
	response := UserStatusResponse{
		UserID:          "test-id",
		Username:        "test-user",
		IsActive:        false,
		StatusChangedAt: testTime,
		ChangedBy:       "test-admin",
	}

	if response.UserID != "test-id" {
		t.Error("UserStatusResponse.UserID field not working correctly")
	}

	if response.Username != "test-user" {
		t.Error("UserStatusResponse.Username field not working correctly")
	}

	if response.IsActive != false {
		t.Error("UserStatusResponse.IsActive field not working correctly")
	}

	if !response.StatusChangedAt.Equal(testTime) {
		t.Error("UserStatusResponse.StatusChangedAt field not working correctly")
	}

	if response.ChangedBy != "test-admin" {
		t.Error("UserStatusResponse.ChangedBy field not working correctly")
	}
}
