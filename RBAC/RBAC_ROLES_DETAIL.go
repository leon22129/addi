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

// RBAC_ROLES_DETAIL represents the details of a role in the RBAC system
type RBAC_ROLES_DETAIL struct {
	XSERVICE.Model `json:"-" gorm:"-"`
	ID             string `json:"id"         gorm:"column:id;type:char(36);primaryKey;not null"`
	RoleID         string `json:"role_id"    gorm:"column:role_id;type:char(36);not null;index;uniqueIndex:udx_rbac_roles_detail_role_page"`
	PageID         string `json:"page_id"    gorm:"column:page_id;type:char(36);not null;index;uniqueIndex:udx_rbac_roles_detail_role_page"`
	CRUDValue      int    `json:"crud_value" gorm:"column:crud_value;type:int;not null;default:0"`
	PageValue      int    `json:"page_value" gorm:"column:page_value;type:int;not null;default:0"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_rbac_roles_detail_role_page"`
}

// BeforeCreate is a GORM hook that gets triggered before creating a new role detail
// It generates a unique ID for the model using UUID version 4
func (rd *RBAC_ROLES_DETAIL) BeforeCreate(tx *gorm.DB) (err error) {
	if rd.ID == "" {
		rd.ID = uuid.New().String()
	}
	return nil
}

// TableName returns the name of the table associated with the model
func (rd *RBAC_ROLES_DETAIL) TableName() string {
	return "rbac_roles_detail"
}

// GetID returns the unique identifier of the role detail
func (rd *RBAC_ROLES_DETAIL) GetID() string {
	return rd.ID
}

// SetID sets the unique identifier for the role detail
func (rd *RBAC_ROLES_DETAIL) SetID(id string) {
	rd.ID = id
}

// Validate validates the RBAC_ROLES_DETAIL struct
func (rd *RBAC_ROLES_DETAIL) Validate(validate *validator.Validate) error {
	return validate.Struct(rd)
}

// GetValidationErrorMessage returns a user-friendly error message for validation errors
func (rd *RBAC_ROLES_DETAIL) GetValidationErrorMessage(err validator.FieldError) string {
	switch err.Field() {
	case "RoleID":
		return "Role ID is required"
	case "PageID":
		return "Page ID is required"
	case "CRUDValue":
		return "CRUD value is required"
	case "PageValue":
		return "Page value is required"
	default:
		return fmt.Sprintf("Validation failed on field '%s'", err.Field())
	}
}
