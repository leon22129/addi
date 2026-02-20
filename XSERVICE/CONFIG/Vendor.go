package CONFIG

import (
	"Translator/XSERVICE"
	shared "Translator/XSERVICE/SHARED"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

// Vendor represents a vendor entity in the system. It includes details such as the vendor's unique id, name,
// and other relevant attributes.
type Vendor struct {
	XSERVICE.Model `json:"-" gorm:"-"`
	ID             string `json:"id"            gorm:"column:id;type:char(36);primaryKey"`
	VendorName     string `json:"name"          gorm:"column:vendor_name;type:varchar(255);not null;uniqueIndex:udx_vendor_name"`
	Description    string `json:"description"   gorm:"column:description;type:varchar(255)"`
	ContactEmail   string `json:"contact_email" gorm:"column:contact_email;type:varchar(255)"`
	ContactPhone   string `json:"contact_phone" gorm:"column:contact_phone;type:varchar(255)"`
	Active         bool   `json:"active"        gorm:"column:active;type:tinyint(1);default:1"`
	VendorCode     string `json:"vendor_code"   gorm:"column:vendor_code;type:varchar(255)"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_vendor_name"`
}

// BeforeCreate is a GORM hook that gets triggered before creating a new vendor.
// It generates a unique ID for the model using  UUID version 4
//
// Returns:
// - err: An error if something goes wrong during ID generation.
func (v *Vendor) BeforeCreate(tx *gorm.DB) (err error) {
	v.ID = shared.GetUUID()
	return
}

// TableName returns the name of the table associated with the  model.
//
// Returns:
// - string: The name of the table
func (v *Vendor) TableName() string {
	return "vendor" // Customize if needed
}

// GetID returns the unique identifier of the vendor.
//
// Returns:
// - string: The vendor's ID.
func (v *Vendor) GetID() string {
	return v.ID
}

// SetID sets the unique identifier for the vendor.
//
// Parameters:
// - id: The unique ID to assign to the vendor.
func (v *Vendor) SetID(id string) {
	v.ID = id
}

// Validate validates the Vendor struct using custom and built-in validations.
//
// Parameters:
// - validate: The validator instance to use for validating the struct.
//
// Returns:
// - error: An error if validation fails, or nil if validation succeeds.
func (v Vendor) Validate(validate *validator.Validate) error {
	registerCustomValidations(validate)
	err := validate.Struct(v)
	return err
}

// registerCustomValidations registers custom validation rules for the Vendor struct.
//
// Parameters:
// - validate: The validator instance where custom validations are registered.
func registerCustomValidations(validate *validator.Validate) {
	validate.RegisterValidation("customName", shared.ValidateCustomName)
}

// GetValidationErrorMessage returns the error message for failed validation on a field.
//
// Parameters:
// - fieldError: The field error that contains details about the failed validation.
//
// Returns:
// - string: The validation error message.
func (v *Vendor) GetValidationErrorMessage(fieldError validator.FieldError) string {
	switch fieldError.Tag() {
	case "customName":
		return fmt.Sprintf(
			"Validation failed on field '%s'. Allowed characters are: A-z, a-z, 0-9, spaces, apostrophes (') and hyphens (-). Name must begin and end with an alphanumeric character and have atleast one alphabetic character.",
			fieldError.Field())
	default:
		return fmt.Sprintf("Validation failed on field '%s", fieldError.Field())
	}
}

// BeforeDelete is a GORM hook that gets triggered before deleting any Vendor configuration.
// It checks if the vendor is referenced by any ASR profiles/TTS profiles/XEngines
// This ensures that the vendor cannot be deleted if it is still in use by other entities.
// If the vendor is not referenced, it allows the deletion to proceed.
// Parameters:- tx: The GORM database transaction instance.
// Returns: - err: An error if the vendor is referenced by any ASR profiles, TTS profiles, or translation engines,
//or nil if the vendor can be safely deleted..

func (v *Vendor) BeforeDelete(tx *gorm.DB) (err error) {
	var asrCount, ttsCount, xengineCount int64

	if err := tx.Model(&ASRProfile{}).Where("vendor_id = ?", v.ID).Count(&asrCount).Error; err != nil {
		return err
	}
	if err := tx.Model(&TTSProfile{}).Where("vendor_id = ?", v.ID).Count(&ttsCount).Error; err != nil {
		return err
	}
	if err := tx.Model(&XEngine{}).Where("vendor_id = ?", v.ID).Count(&xengineCount).Error; err != nil {
		return err
	}

	if asrCount > 0 || ttsCount > 0 || xengineCount > 0 {
		return fmt.Errorf(
			"%w: vendor '%s' is referenced by %d ASR profile(s), %d TTS profile(s) and %d Translation Engine(s)",
			shared.ErrCustomForeignKeyViolation,
			v.VendorName,
			asrCount,
			ttsCount,
			xengineCount,
		)
	}
	return nil
}
