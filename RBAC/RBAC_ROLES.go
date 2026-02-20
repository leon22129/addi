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

// RBAC_ROLES represents a role in the RBAC system
type RBAC_ROLES struct {
	XSERVICE.Model `json:"-" gorm:"-"`
	ID             string `json:"id"        gorm:"column:id;type:char(36);primaryKey;not null"`
	RoleName       string `json:"role_name" gorm:"column:role_name;type:varchar(255);not null;uniqueIndex:udx_rbac_roles_name"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_rbac_roles_name"`
}

// BeforeCreate is a GORM hook that gets triggered before creating a new role
// It generates a unique ID for the model using UUID version 4
func (r *RBAC_ROLES) BeforeCreate(tx *gorm.DB) (err error) {
	if r.ID == "" {
		r.ID = uuid.New().String()
	}
	return nil
}

// TableName returns the name of the table associated with the model
func (r *RBAC_ROLES) TableName() string {
	return "rbac_roles"
}

// GetID returns the unique identifier of the role
func (r *RBAC_ROLES) GetID() string {
	return r.ID
}

// SetID sets the unique identifier for the role
func (r *RBAC_ROLES) SetID(id string) {
	r.ID = id
}

// Validate validates the RBAC_ROLES struct
func (r *RBAC_ROLES) Validate(validate *validator.Validate) error {
	return validate.Struct(r)
}

// GetValidationErrorMessage returns a user-friendly error message for validation errors
func (r *RBAC_ROLES) GetValidationErrorMessage(err validator.FieldError) string {
	switch err.Field() {
	case "RoleName":
		return "Role name is required and must be unique"
	default:
		return fmt.Sprintf("Validation failed on field '%s'", err.Field())
	}
}
