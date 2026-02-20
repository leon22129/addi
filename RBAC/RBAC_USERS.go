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

// RBAC_USERS represents a user in the RBAC system
type RBAC_USERS struct {
	XSERVICE.Model `json:"-" gorm:"-"`
	ID             string     `json:"id"             gorm:"column:id;type:char(36);primaryKey;not null"`
	Username       string     `json:"username"       gorm:"column:username;type:varchar(255);not null;uniqueIndex:udx_rbac_users_username"`
	EmailAddress   string     `json:"email_address"  gorm:"column:email_address;type:varchar(255)"`
	Password       string     `json:"password"       gorm:"column:password;type:varchar(255);not null"`
	Permissions    int64      `json:"permissions"    gorm:"column:permissions;type:bigint;not null;default:0"`
	IsActive       bool       `json:"is_active"      gorm:"column:is_active;type:boolean;not null;default:true"`
	DeactivatedAt  *time.Time `json:"deactivated_at" gorm:"column:deactivated_at;type:datetime(3);default:null"`
	DeactivatedBy  string     `json:"deactivated_by" gorm:"column:deactivated_by;type:char(36);default:null"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_rbac_users_username"`
}

// BeforeCreate is a GORM hook that gets triggered before creating a new user
// It generates a unique ID for the model using UUID version 4
func (u *RBAC_USERS) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
}

// TableName returns the name of the table associated with the model
func (u *RBAC_USERS) TableName() string {
	return "rbac_users"
}

// GetID returns the unique identifier of the user
func (u *RBAC_USERS) GetID() string {
	return u.ID
}

// SetID sets the unique identifier for the user
func (u *RBAC_USERS) SetID(id string) {
	u.ID = id
}

// Validate validates the RBAC_USERS struct
func (u *RBAC_USERS) Validate(validate *validator.Validate) error {
	return validate.Struct(u)
}

// GetValidationErrorMessage returns a user-friendly error message for validation errors
func (u *RBAC_USERS) GetValidationErrorMessage(err validator.FieldError) string {
	switch err.Field() {
	case "Username":
		return "Username is required and must be unique"
	case "EmailAddress":
		return "Email address format is invalid"
	case "Password":
		return "Password is required"
	case "Permissions":
		return "Permissions value is required"
	default:
		return fmt.Sprintf("Validation failed on field '%s'", err.Field())
	}
}
