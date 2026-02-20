package CONFIGQUERY

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/plugin/soft_delete"
)

type VendorModelQuery struct {
	ID          string    `gorm:"column:id"`
	VendorID    string    `gorm:"column:vendor_id"`
	Name        string    `gorm:"column:name"`
	ModelName   string    `gorm:"column:model_name"`
	ServiceType string    `gorm:"column:service_type"`
	Gender      *string   `gorm:"column:gender"`
	Description string    `gorm:"column:description"`
	Active      bool      `gorm:"column:active"`
	UpdatedBy   string    `gorm:"column:updated_by"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`

	// JSON fields
	VendorSpecificConfig datatypes.JSON `gorm:"column:vendor_specific_config"`
	SupportedDialects    datatypes.JSON `gorm:"column:supported_dialects"`

	DeletedAt soft_delete.DeletedAt `gorm:"column:deleted_at"`

	// Joined fields from vendor table
	VendorName string `gorm:"column:vendor_name"`
}

// satisfy XSERVICE.Model
func (vmq *VendorModelQuery) TableName() string { return "vendor_model" }
func (vmq *VendorModelQuery) GetID() string     { return vmq.ID }
func (vmq *VendorModelQuery) SetID(id string)   {}

func (vm *VendorModelQuery) GetJoins() []string {
	return []string{
		"join vendor on vendor_model.vendor_id = vendor.id",
	}
}

func (vm *VendorModelQuery) GetSelectColumns() []string {
	return []string{
		"vendor_model.id",
		"vendor_model.vendor_id",
		"vendor_model.name",
		"vendor_model.model_name",
		"vendor_model.service_type",
		"vendor_model.gender",
		"vendor_model.description",
		"vendor_model.active",
		"vendor_model.vendor_specific_config",
		"vendor_model.supported_dialects",
		"vendor_model.updated_by",
		"vendor_model.created_at",
		"vendor_model.updated_at",
		"vendor.vendor_name",
	}
}
