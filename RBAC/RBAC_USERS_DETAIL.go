package RBAC

import (
	"Translator/XSERVICE"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

// RBAC_USERS_DETAIL represents the details of a user's permissions in the RBAC system
type RBAC_USERS_DETAIL struct {
	XSERVICE.Model `json:"-" gorm:"-"`
	ID             string `json:"id"          gorm:"column:id;type:char(36);primaryKey;not null"`
	UserID         string `json:"user_id"     gorm:"column:user_id;type:char(36);not null;index;uniqueIndex:udx_rbac_users_detail_user_type_detail"`
	DetailType     string `json:"detail_type" gorm:"column:detail_type;type:varchar(10);not null"`
	DetailID       string `json:"detail_id"   gorm:"column:detail_id;type:char(36);not null;index;uniqueIndex:udx_rbac_users_detail_user_type_detail"`
	Action         string `json:"action"      gorm:"column:action;type:varchar(10);not null"`
	Permission     int64  `json:"permission"  gorm:"column:permission;type:bigint;not null;default:0"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_rbac_users_detail_user_type_detail"`
}

// BeforeCreate is a GORM hook that gets triggered before creating a new user detail
// It generates a unique ID for the model using UUID version 4
func (ud *RBAC_USERS_DETAIL) BeforeCreate(tx *gorm.DB) (err error) {
	if ud.ID == "" {
		ud.ID = uuid.New().String()
	}
	return nil
}

// TableName returns the name of the table associated with the model
func (ud *RBAC_USERS_DETAIL) TableName() string {
	return "rbac_users_detail"
}

// GetID returns the unique identifier of the user detail
func (ud *RBAC_USERS_DETAIL) GetID() string {
	return ud.ID
}

// SetID sets the unique identifier for the user detail
func (ud *RBAC_USERS_DETAIL) SetID(id string) {
	ud.ID = id
}

// Validate validates the RBAC_USERS_DETAIL struct
func (ud *RBAC_USERS_DETAIL) Validate(validate *validator.Validate) error {
	return validate.Struct(ud)
}

// GetValidationErrorMessage returns a user-friendly error message for validation errors
func (ud *RBAC_USERS_DETAIL) GetValidationErrorMessage(err validator.FieldError) string {
	switch err.Field() {
	case "UserID":
		return "User ID is required"
	case "DetailType":
		return "Detail type is required and must be either 'role' or 'page'"
	case "DetailID":
		return "Detail ID is required"
	case "Action":
		return "Action is required and must be either 'add' or 'remove'"
	case "Permission":
		return "Permission value is required"
	default:
		return fmt.Sprintf("Validation failed on field '%s'", err.Field())
	}
}
