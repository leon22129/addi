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

// RBAC_PAGES represents a page in the RBAC system
type RBAC_PAGES struct {
	XSERVICE.Model `json:"-" gorm:"-"`
	ID             string `json:"id"          gorm:"column:id;type:char(36);primaryKey;not null"`
	PageName       string `json:"page_name"   gorm:"column:page_name;type:varchar(255);not null;uniqueIndex:udx_rbac_pages_name"`
	IndexId        int    `json:"index_id"    gorm:"column:index_id;type:int;not null"`
	Description    string `json:"description" gorm:"column:description;type:text"`
	BitIndex       int64  `json:"bit_index"   gorm:"column:bit_index;type:bigint;not null"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_rbac_pages_name"`
}

// BeforeCreate is a GORM hook that gets triggered before creating a new page
// It generates a unique ID for the model using UUID version 4
func (p *RBAC_PAGES) BeforeCreate(tx *gorm.DB) (err error) {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	return nil
}

// TableName returns the name of the table associated with the model
func (p *RBAC_PAGES) TableName() string {
	return "rbac_pages"
}

// GetID returns the unique identifier of the page
func (p *RBAC_PAGES) GetID() string {
	return p.ID
}

// SetID sets the unique identifier for the page
func (p *RBAC_PAGES) SetID(id string) {
	p.ID = id
}

// Validate validates the RBAC_PAGES struct
func (p *RBAC_PAGES) Validate(validate *validator.Validate) error {
	return validate.Struct(p)
}

// GetValidationErrorMessage returns a user-friendly error message for validation errors
func (p *RBAC_PAGES) GetValidationErrorMessage(err validator.FieldError) string {
	switch err.Field() {
	case "PageName":
		return "Page name is required and must be unique"
	case "IndexId":
		return "Index ID is required"
	case "BitIndex":
		return "Bit index is required"
	default:
		return fmt.Sprintf("Validation failed on field '%s'", err.Field())
	}
}
