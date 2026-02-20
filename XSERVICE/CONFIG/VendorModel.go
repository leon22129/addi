package CONFIG

import (
	"Translator/XSERVICE"
	shared "Translator/XSERVICE/SHARED"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

type ServiceType string

const (
	ServiceTypeASR         ServiceType = "ASR"
	ServiceTypeTTS         ServiceType = "TTS"
	ServiceTypeTranslation ServiceType = "Translation"
)

type VendorModel struct {
	XSERVICE.Model `json:"-" gorm:"-"`
	ID             string      `json:"id"               gorm:"column:id;type:char(36);primaryKey"`
	VendorID       string      `json:"vendor_id"        gorm:"column:vendor_id;type:char(36);not null;uniqueIndex:udx_vendor_model_service"`
	Name           string      `json:"name"             gorm:"column:name;type:varchar(255);not null"`
	ModelName      string      `json:"model_name"       gorm:"column:model_name;type:varchar(255);not null;uniqueIndex:udx_vendor_model_service"`
	ServiceType    ServiceType `json:"service_type"     gorm:"column:service_type;index;type:varchar(100);not null;uniqueIndex:udx_vendor_model_service"`
	Gender         *string     `json:"gender,omitempty" gorm:"column:gender;type:varchar(10)"`
	Description    string      `json:"description"      gorm:"column:description;type:varchar(500)"`
	Active         bool        `json:"active"           gorm:"column:active;index;type:tinyint(1)"`

	VendorSpecificConfig datatypes.JSON `json:"vendor_specific_config,omitempty" gorm:"column:vendor_specific_config;type:json"`
	SupportedDialects    datatypes.JSON `json:"supported_dialects,omitempty"     gorm:"column:supported_dialects;type:json"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;index;uniqueIndex:udx_vendor_model_service"`

	// Custom fields not stored in the database
	VendorName string `json:"vendor_name" gorm:"-"`
}

// TableName returns the name of the entity
func (vm *VendorModel) TableName() string {
	return "vendor_model"
}

// GetID retrieves the UUID of the VendorModel record.
// Returns:string: UUID of the VendorModel record
func (vm *VendorModel) GetID() string {
	return vm.ID
}

// SetID sets the UUID for the VendorModel record
// - Validates that the provided string is a valid UUID
// Parameters:- id (string): The UUID to set for the VendorModel record
func (vm *VendorModel) SetID(id string) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		log.Error().Err(err).Msg("failed to parse UUID")
		return
	}
	vm.ID = parsed.String()
}

// IsValidServiceType validates if the provided value matches any of the defined ServiceType constants
// It performs the following actions:
//  1. Compares the input value against ServiceTypeASR constant
//  2. Compares the input value against ServiceTypeTTS constant
//  3. Compares the input value against ServiceTypeTranslation constant
//
// Returns:
//
//	bool: true if the value matches any valid ServiceType constant; false otherwise
func IsValidServiceType(value string) bool {
	return value == string(ServiceTypeASR) || value == string(ServiceTypeTTS) || value == string(ServiceTypeTranslation)
}

// BeforeCreate is a GORM hook triggered before inserting a new VendorModel record
// It performs the following actions:
//    1. Automatically generates a new UUID for ID column
//    2. Validates that VendorID exists using the validateVendor method.
//
// Parameters:
//     tx (*gorm.DB): The database transaction
//
// Returns:
//    An error if the validation fails; otherwise, returns nil
func (vm *VendorModel) BeforeCreate(tx *gorm.DB) error {
	if vm.ID == "" {
		vm.ID = uuid.New().String()
	}

	if err := vm.validateVendor(tx); err != nil {
		return err
	}
	if err := vm.validateServiceTypeEnum(); err != nil {
		return err
	}
	if err := vm.validateGenderForServiceType(); err != nil {
		return err
	}

	return nil
}

// BeforeUpdate is a GORM hook that is triggered before an existing VendorModel record is updated.
// It performs following validation:
//   - If the VendorID field is not empty, it Validates that VendorID exists using the validateVendor method.
//
// Parameters:
//    tx (*gorm.DB): The database transaction
//
// Returns:
//   An error if the validation fails; otherwise, returns nil

func (vm *VendorModel) BeforeUpdate(tx *gorm.DB) (err error) {
	if err := vm.validateVendor(tx); err != nil {
		return err
	}
	if err := vm.validateServiceTypeEnum(); err != nil {
		return err
	}
	if err := vm.validateGenderForServiceType(); err != nil {
		return err
	}

	return nil
}

// validateVendor checks if a vendor with the given VendorID exists in the database.
// It returns an error if the vendor does not exist or if there is a database error.
//
// Parameters:
//    tx *gorm.DB - The database transaction object.
//
// Returns:
//    err error - An error object if the vendor does not exist or if there is a database error, otherwise nil.
func (vm *VendorModel) validateVendor(tx *gorm.DB) (err error) {
	var exists Vendor

	result := tx.
		Model(Vendor{}).
		Where("id = ?", vm.VendorID).
		Take(&exists)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%svendor_id: vendor with ID '%s' does not exist", shared.HookErrorPrefix, vm.VendorID)
		}
		return fmt.Errorf("db error validating vendor record")
	}
	vm.VendorName = exists.VendorName

	// Populate the vendor name for use in responses
	vm.VendorName = exists.VendorName

	return nil
}

// validateGenderForServiceType validates the gender field based on the service type.
// For TTS service type, gender is required and must not be empty.
// For non-TTS service types, gender must be null or empty.
//
// Returns:
//
//	error - Returns an error if gender validation fails, nil otherwise.
//	        For TTS: error if gender is nil or empty
//	        For non-TTS: error if gender is not nil and not empty
func (vm *VendorModel) validateGenderForServiceType() error {
	const (
		errMsgTTSGenderRequired = "gender is required for TTS service type"
		errMsgNonTTSGenderNull  = "gender should be null for non-TTS service types"
	)

	switch vm.ServiceType {
	case ServiceTypeTTS:
		if vm.Gender == nil || *vm.Gender == "" {
			return fmt.Errorf("%sgender: %s", shared.HookErrorPrefix, errMsgTTSGenderRequired)
		}
		return nil

	case ServiceTypeASR, ServiceTypeTranslation:
		if vm.Gender != nil && *vm.Gender != "" {
			return fmt.Errorf("%sgender: %s", shared.HookErrorPrefix, errMsgNonTTSGenderNull)
		}
		return nil

	default:
		return fmt.Errorf("%sservice_type: invalid ServiceType value '%s': must be one of ASR, TTS, Translation", shared.HookErrorPrefix, vm.ServiceType)
	}
}

// validateServiceTypeEnum validates the ServiceType field against allowed enum values
// It performs the following actions:
//  1. Checks if the ServiceType field is empty and returns error if so
//  2. Normalizes the ServiceType value by trimming whitespace
//  3. Validates the normalized value against defined ServiceType constants
//
// Returns:
//
//	error: Returns an error if ServiceType is empty or invalid; otherwise, returns nil
func (vm *VendorModel) validateServiceTypeEnum() error {
	if vm.ServiceType == "" {
		return fmt.Errorf("%sservice_type: ServiceType field cannot be empty", shared.HookErrorPrefix)
	}

	vm.ServiceType = ServiceType(strings.TrimSpace(string(vm.ServiceType)))

	if !IsValidServiceType(string(vm.ServiceType)) {
		return fmt.Errorf("%sservice_type: invalid ServiceType value '%s': must be one of ASR, TTS, Translation", shared.HookErrorPrefix, vm.ServiceType)
	}

	return nil
}

// BeforeDelete is a GORM hook that is called before deleting any VendorModel record
// It checks if the VendorModel is referenced by other entities. If it is, it returns an error to prevent deletion.
// Parameters: tx (gorm.DB) - The database transaction
// Returns: error - An error if the deletion is not allowed
func (vm *VendorModel) BeforeDelete(tx *gorm.DB) error {
	// Check for references only for the specific service type of the model being deleted.
	switch vm.ServiceType {
	case ServiceTypeASR:
		var count int64
		if err := tx.Model(&ASRProfile{}).Where("ml_model = ?", vm.ModelName).Count(&count).Error; err != nil {
			log.Error().Err(err).Msg("Failed to count ASR Profiles referencing VendorModel")
			return err
		}
		if count > 0 {
			return fmt.Errorf(
				"%w: VendorModel '%s' is referenced by %d ASR Profile(s)",
				shared.ErrCustomForeignKeyViolation,
				vm.ModelName,
				count,
			)
		}
	case ServiceTypeTTS:
		var count int64
		if err := tx.Model(&TTSProfile{}).Where("vendor_model = ?", vm.ModelName).Count(&count).Error; err != nil {
			log.Error().Err(err).Msg("Failed to count TTS Profiles referencing VendorModel")
			return err
		}
		if count > 0 {
			return fmt.Errorf(
				"%w: VendorModel '%s' is referenced by %d TTS Profile(s)",
				shared.ErrCustomForeignKeyViolation,
				vm.ModelName,
				count,
			)
		}
	case ServiceTypeTranslation:
		var count int64
		if err := tx.Model(&XEngine{}).Where("ml_model = ?", vm.ModelName).Count(&count).Error; err != nil {
			log.Error().Err(err).Msg("Failed to count Translation Engines referencing VendorModel")
			return err
		}
		if count > 0 {
			return fmt.Errorf(
				"%w: VendorModel '%s' is referenced by %d Translation Engine(s)",
				shared.ErrCustomForeignKeyViolation,
				vm.ModelName,
				count,
			)
		}
	}

	return nil
}
