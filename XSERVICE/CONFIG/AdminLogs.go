package CONFIG

import (
	XServerContext "Translator/XServer/Context"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

// AdminLogs - this is for tracking administrative actions.
type AdminLogs struct {
	ID           string                `gorm:"column:id;type:char(36);not null;primaryKey"`
	ActionType   string                `gorm:"column:action_type;type:varchar(10);not null"`
	ActionSource string                `gorm:"column:action_source;type:text;not null"`
	ActionData   datatypes.JSON        `gorm:"column:action_data;check:LENGTH(action_data) > 0;not null"`
	ActionResult string                `gorm:"column:action_result;type:varchar(10);not null"`
	ActionError  string                `gorm:"column:action_error;type:text;default:null"`
	UpdatedBy    string                `gorm:"column:updated_by;type:varchar(255);default:'system';index"`
	CreatedAt    time.Time             `gorm:"column:created_at"`
	UpdatedAt    time.Time             `gorm:"column:updated_at"`
	DeletedAt    soft_delete.DeletedAt `gorm:"column:deleted_at;softDelete:milli;index"`
}

type AdminActionType int

const (
	AdminActionTypeCreate AdminActionType = iota
	AdminActionTypeUpdate
	AdminActionTypeDelete
)

// String returns the string representation of AdminActionType
func (t AdminActionType) String() string {
	switch t {
	case AdminActionTypeCreate:
		return "CREATE"
	case AdminActionTypeUpdate:
		return "UPDATE"
	case AdminActionTypeDelete:
		return "DELETE"
	default:
		return "UNKNOWN"
	}
}

// TableName returns the table name for AdminLogs
func (a *AdminLogs) TableName() string {
	return "admin_logs"
}

// BeforeCreate is a GORM hook triggered before inserting a new AdminLogs record
// Automatically generates a new UUID for ID column
// Parameters:- tx (*gorm.DB): The database transaction
// Returns an error if UUID generation or assignment fails; otherwise, nil
func (a *AdminLogs) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}
	return nil
}

// GetID retrieves the UUID of the AdminLogs record
// Returns: string: UUID of the AdminLogs record
func (a *AdminLogs) GetID() string {
	return a.ID
}

// SetID sets the UUID for the AdminLogs record
// - Validates that the provided string is a valid UUID
// Parameters:- id (string): The UUID to set for the AdminLogs record
func (a *AdminLogs) SetID(id string) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		log.Err(err).Msg("Failed to parse UUID")
		return
	}
	a.ID = parsed.String()
}

// createAdminLog creates an audit log entry for administrative actions in the database.
//
// It extracts request context data (user, path) from the provided context, serializes
// the model data to JSON, and records details about the action including:
// - Type of action (create, update, delete)
// - Source/path of the request
// - Serialized data of the affected model
// - Result of the operation (success/failure)
// - User who performed the action
// - Error message (if any)
//
// Parameters:
//   - ctx: context.Context - The request context containing user information
//   - db: DBInterface - Database interface for storing the log entry
//   - model: interface{} - The data model being modified
//   - action: CONFIG.AdminActionType - The type of action being performed
//   - err: error - Any error that occurred during the operation (nil if successful)
//
// The function logs errors to the application logger if it encounters issues with
// context retrieval, JSON marshaling, or database operations.
func CreateAdminLog(ctx context.Context, db *gorm.DB, model interface{}, action AdminActionType, err error) {
	var status string = "SUCCESS"
	var errMsg string
	if err != nil {
		status = "FAILED"
		errMsg = err.Error()
	}

	val := ctx.Value(XServerContext.RequestContextKey)
	if val == nil {
		log.Err(fmt.Errorf("RequestContextKey value is nil")).Msg("createAdminLog failed to get context value")
		return
	}

	ctxData, ok := val.(*XServerContext.RequestContextData)
	if !ok {
		log.Err(fmt.Errorf("RequestContextData value is nil")).Msg("createAdminLog Failed to cast context value")
		return
	}

	data, err := json.Marshal(model)
	if err != nil {
		log.Err(err).Msg("createAdminLog Failed to marshal model")
		return
	}

	adminLog := &AdminLogs{
		ActionType:   action.String(),
		ActionSource: ctxData.RequestPath,
		ActionData:   data,
		ActionResult: status,
		UpdatedBy:    ctxData.UserEmailAddress,
		ActionError:  errMsg,
	}

	if err := db.Create(adminLog).Error; err != nil {
		log.Err(err).Msg("createAdminLog Failed to log")
		return
	}
}
