package RBAC

import (
	"Translator/XSERVICE"
	"Translator/XSERVICE/DB"
	shared "Translator/XSERVICE/SHARED"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

// LoginStatusType defines the type of login status
type LoginStatusType int

const (
	LoginStatusSuccess LoginStatusType = iota
	LoginStatusFailed
	LoginStatusBlocked
)

func (t LoginStatusType) String() string {
	switch t {
	case LoginStatusSuccess:
		return "SUCCESS"
	case LoginStatusFailed:
		return "FAILED"
	case LoginStatusBlocked:
		return "BLOCKED"
	}
	return "INVALID"
}

// RBAC_USER_LOGIN_LOGS represents a user login activity log in the RBAC system.
// It stores detailed information about user login attempts including successful logins,
// failed attempts, and security-related metadata for monitoring and compliance purposes.
type RBAC_USER_LOGIN_LOGS struct {
	XSERVICE.Model `json:"-" gorm:"-"`
	ID             string    `json:"id"              gorm:"column:id;type:char(36);primaryKey;not null"`
	UserID         string    `json:"user_id"         gorm:"column:user_id;type:char(36);not null;index:idx_user_logintime"`
	Username       string    `json:"username"        gorm:"column:username;type:varchar(255);not null"`
	LoginTimestamp time.Time `json:"login_timestamp" gorm:"column:login_timestamp;type:datetime(3);not null;index;index:idx_user_logintime;index:idx_ip_logintime"`
	IPAddress      string    `json:"ip_address"      gorm:"column:ip_address;type:varchar(45);not null;index:idx_ip_logintime"`
	UserAgent      string    `json:"user_agent"      gorm:"column:user_agent;type:text;not null"`
	SourceHost     string    `json:"source_host"     gorm:"column:source_host;type:varchar(255)"`
	Realm          string    `json:"realm"           gorm:"column:realm;type:varchar(100)"`
	LoginStatus    string    `json:"login_status"    gorm:"column:login_status;type:varchar(20);not null;index"`
	FailureReason  string    `json:"failure_reason"  gorm:"column:failure_reason;type:text"`
	SessionToken   string    `json:"session_token"   gorm:"column:session_token;type:varchar(500)"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index"`
}

// TableName returns the table name for RBAC_USER_LOGIN_LOGS
func (l *RBAC_USER_LOGIN_LOGS) TableName() string {
	return "rbac_user_login_logs"
}

// GetID retrieves the UUID of the login log record
func (l *RBAC_USER_LOGIN_LOGS) GetID() string {
	return l.ID
}

// SetID sets the UUID for the login log record
func (l *RBAC_USER_LOGIN_LOGS) SetID(id string) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		log.Err(err).Msg("Failed to parse UUID")
		return
	}
	l.ID = parsed.String()
}

// BeforeCreate is a GORM hook triggered before inserting a new login log record
// It generates a unique ID, validates inputs, and ensures timestamps are in UTC
func (l *RBAC_USER_LOGIN_LOGS) BeforeCreate(tx *gorm.DB) error {
	// Generate UUID if not provided
	if l.ID == "" {
		l.ID = uuid.New().String()
	}

	// Ensure login timestamp is in UTC
	if !l.LoginTimestamp.IsZero() {
		l.LoginTimestamp = l.LoginTimestamp.UTC()
	} else {
		l.LoginTimestamp = time.Now().UTC()
	}

	// Hash the session token only if not empty
	if l.SessionToken != "" {
		l.SessionToken = fmt.Sprintf("%x", sha256.Sum256([]byte(l.SessionToken)))
	}

	// Sanitize user agent (length limit)
	if len(l.UserAgent) > 1000 {
		l.UserAgent = l.UserAgent[:1000]
	}

	// Validate IP address format
	if err := l.validateIPAddress(); err != nil {
		return err
	}

	// Validate login status
	if err := l.validateLoginStatus(); err != nil {
		return err
	}

	// Validate username matches user ID - Following the CONFIG pattern
	if err := l.validateUsernameMatch(tx); err != nil {
		return err
	}

	return nil
}

// ! Database specific validations and actions
// No business logic goes here, only code that operates on the database and database tables directly

// validateIPAddress validates that the IP address is a valid IPv4 or IPv6 address
func (l *RBAC_USER_LOGIN_LOGS) validateIPAddress() error {
	parsedIP := net.ParseIP(l.IPAddress)
	if parsedIP == nil {
		return fmt.Errorf("%sip_address: invalid IP address format '%s'", shared.HookErrorPrefix, l.IPAddress)
	}

	return nil
}

// validateLoginStatus checks if the provided status is valid using the enum
func (l *RBAC_USER_LOGIN_LOGS) validateLoginStatus() error {
	// Simply check if the string matches any valid enum value
	switch l.LoginStatus {
	case LoginStatusSuccess.String(), LoginStatusFailed.String(), LoginStatusBlocked.String():
		return nil
	default:
		return fmt.Errorf("%slogin_status: invalid login status '%s'. Must be one of: SUCCESS, FAILED, BLOCKED",
			shared.HookErrorPrefix, l.LoginStatus)
	}
}

// validateUsernameMatch validates that the username matches the user record for the given UserID
func (l *RBAC_USER_LOGIN_LOGS) validateUsernameMatch(tx *gorm.DB) error {
	var exists RBAC_USERS

	result := tx.Model(RBAC_USERS{}).Take(&exists, "id = ? AND username = ?", l.UserID, l.Username)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%suser_id/username: user with ID '%s' and username '%s' does not exist", shared.HookErrorPrefix, l.UserID, l.Username)
		}
		return fmt.Errorf("%sdb error validating user record", shared.HookErrorPrefix)
	}

	return nil
}

// CreateLoginLog creates a log entry for user login attempts in the database.
// It records detailed information about the login attempt including user identity,
// IP address, login status, and security-related metadata.
//
// Parameters:
//   - ctx: Context for the database operation
//   - db: Database interface for the operation
//   - userID: ID of the user attempting to login
//   - username: Username of the user attempting to login
//   - ipAddress: IP address from which the login attempt originated
//   - userAgent: Browser/client information
//   - sourceHost: Host from which the login was attempted
//   - realm: Authentication realm
//   - status: Result of the login attempt (SUCCESS, FAILED, BLOCKED)
//   - failureReason: Reason for failure (if status is failed)
//   - sessionToken: JWT token reference (for successful logins)
//
// Returns:
//   - error: Any error encountered during the process
func CreateLoginLog(ctx context.Context, db DB.DBInterface, userID, username, ipAddress, userAgent, sourceHost, realm string,
	status LoginStatusType, failureReason, sessionToken string) error {

	loginLog := &RBAC_USER_LOGIN_LOGS{
		UserID:         userID,
		Username:       username,
		LoginTimestamp: time.Now().UTC(),
		IPAddress:      ipAddress,
		UserAgent:      userAgent,
		SourceHost:     sourceHost,
		Realm:          realm,
		LoginStatus:    status.String(),
		FailureReason:  failureReason,
		SessionToken:   sessionToken,
	}

	// Create the record - all validation happens in BeforeCreate hook
	if err := DB.CreateRecord(ctx, db, loginLog); err != nil {
		log.Err(err).Msg("Failed to create login log")
		return fmt.Errorf("failed to create login log: %w", err)
	}

	log.Info().
		Str("user_id", userID).
		Str("username", username).
		Str("ip_address", ipAddress).
		Str("status", status.String()).
		Msg("Login log created successfully")

	return nil
}

// GetLoginLogsByUser retrieves login logs for a specific user with pagination and date filtering.
// This supports user activity monitoring and audit requirements.
//
// Parameters:
//   - ctx: Context for the database operation
//   - db: Database interface for the operation
//   - userID: ID of the user to retrieve logs for
//   - page: Page number for pagination (1-based)
//   - pageSize: Number of records per page
//   - startDate: Optional start date for filtering (nil for no lower bound)
//   - endDate: Optional end date for filtering (nil for no upper bound)
//
// Returns:
//   - []*RBAC_USER_LOGIN_LOGS: Array of matching login log records
//   - int64: Total count of matching records
//   - error: Any error encountered during the process
func GetLoginLogsByUser(ctx context.Context, db DB.DBInterface, userID string, page, pageSize int, startDate, endDate *time.Time) ([]*RBAC_USER_LOGIN_LOGS, int64, error) {
	// Build filter conditions
	filters := []map[string]interface{}{
		{"user_id = ?": userID},
	}

	// Apply date range filters if provided
	if startDate != nil {
		filters = append(filters, map[string]interface{}{
			"login_timestamp >= ?": startDate.UTC(),
		})
	}
	if endDate != nil {
		filters = append(filters, map[string]interface{}{
			"login_timestamp <= ?": endDate.UTC(),
		})
	}

	// Calculate pagination parameters
	var offset int64 = 0
	if page > 1 {
		offset = int64((page - 1) * pageSize)
	}

	// Use generic GetRecords function
	records, count, err := DB.GetRecords[*RBAC_USER_LOGIN_LOGS](
		ctx,
		db,
		filters,
		"login_timestamp DESC",
		int64(pageSize),
		offset,
	)

	if err != nil {
		log.Err(err).
			Str("user_id", userID).
			Int("page", page).
			Int("page_size", pageSize).
			Msg("Failed to retrieve login logs by user")
		return nil, 0, fmt.Errorf("failed to retrieve login logs: %w", err)
	}

	return records, count, nil
}

// GetLoginLogsByTimeRange retrieves login logs within a specific time range for security monitoring.
// This can optionally filter by login status.
//
// Parameters:
//   - ctx: Context for the database operation
//   - db: Database interface for the operation
//   - startDate: Start date for the time range
//   - endDate: End date for the time range
//   - page: Page number for pagination (1-based)
//   - pageSize: Number of records per page
//   - status: Optional login status filter (empty string for all statuses)
//
// Returns:
//   - []*RBAC_USER_LOGIN_LOGS: Array of matching login log records
//   - int64: Total count of matching records
//   - error: Any error encountered during the process
func GetLoginLogsByTimeRange(ctx context.Context, db DB.DBInterface, startDate, endDate time.Time, page, pageSize int, status string) ([]*RBAC_USER_LOGIN_LOGS, int64, error) {
	// Build filter conditions
	filters := []map[string]interface{}{
		{"login_timestamp BETWEEN ? AND ?": []interface{}{startDate.UTC(), endDate.UTC()}},
	}

	// Add status filter if provided - simplified validation
	if status != "" {
		switch status {
		case LoginStatusSuccess.String(), LoginStatusFailed.String(), LoginStatusBlocked.String():
			filters = append(filters, map[string]interface{}{
				"login_status = ?": status,
			})
		default:
			return nil, 0, fmt.Errorf("invalid login status: %s. Must be one of: SUCCESS, FAILED, BLOCKED", status)
		}
	}

	// Calculate pagination parameters
	var offset int64 = 0
	if page > 1 {
		offset = int64((page - 1) * pageSize)
	}

	// Use generic GetRecords function
	records, count, err := DB.GetRecords[*RBAC_USER_LOGIN_LOGS](
		ctx,
		db,
		filters,
		"login_timestamp DESC",
		int64(pageSize),
		offset,
	)

	if err != nil {
		log.Err(err).
			Time("start_date", startDate).
			Time("end_date", endDate).
			Str("status", status).
			Int("page", page).
			Int("page_size", pageSize).
			Msg("Failed to retrieve login logs by time range")
		return nil, 0, fmt.Errorf("failed to retrieve login logs by time range: %w", err)
	}

	return records, count, nil
}
