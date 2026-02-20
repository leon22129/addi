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
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

type ASRProfile struct {
	XSERVICE.Model  `json:"-" gorm:"-"`
	ID              string `json:"id"               gorm:"column:id;type:char(36);primaryKey"`
	ASRName         string `json:"asr_name"         gorm:"column:asr_name;type:varchar(64);not null;uniqueIndex:udx_asr_name"`
	VendorID        string `json:"vendor_id"        gorm:"column:vendor_id;type:char(36);not null"`
	DialectCode     string `json:"dialect_code"     gorm:"column:dialect_code;type:char(36);not null"`
	DialectOverride string `json:"dialect_override" gorm:"column:dialect_override;type:varchar(255)"`
	MLModel         string `json:"ml_model"         gorm:"column:ml_model;type:varchar(255);not null"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_asr_name"`
}

// TableName specifies the database table name for the ASRProfile model
// It returns the string "asr_engine" as the table name
func (asr *ASRProfile) TableName() string {
	return "asr_engine" // Customize if needed
}

// GetID retrieves the UUID of the ASR record.
// Returns:string: UUID of the ASR record
func (asr *ASRProfile) GetID() string {
	return asr.ID
}

// SetID sets the UUID for the ASR record
// - Validates that the provided string is a valid UUID
// Parameters:- id (string): The UUID to set for the ASR record
func (asr *ASRProfile) SetID(id string) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		log.Err(err).Msg("Failed to parse UUID")
		return
	}

	asr.ID = parsed.String()
}

// BeforeCreate is a GORM hook triggered before inserting a new ASR record
// Automatically generates a new UUID for ID column
// Parameters:- tx (*gorm.DB): The database transaction
// Returns an error if UUID generation or assignment fails; otherwise, nil
func (asr *ASRProfile) BeforeCreate(tx *gorm.DB) (err error) {
	if asr.ID == "" {
		asr.ID = uuid.New().String()
	}

	if asr.VendorID != "" {
		if err = asr.validateVendor(tx); err != nil {
			return err
		}
	}
	asr.DialectCode = strings.ToUpper(asr.DialectCode)
	if asr.DialectCode != "" {
		if err = asr.validateDialect(tx); err != nil {
			return err
		}
	}

	return nil
}

func (asr *ASRProfile) BeforeUpdate(tx *gorm.DB) (err error) {
	if asr.VendorID != "" {
		if err = asr.validateVendor(tx); err != nil {
			return err
		}
	}
	asr.DialectCode = strings.ToUpper(asr.DialectCode)
	if asr.DialectCode != "" {
		if err = asr.validateDialect(tx); err != nil {
			return err
		}
	}

	return nil
}

// BeforeDelete is a GORM hook that is called before deleting any ASR record
// It checks if the ASRProfile is referenced by any LanguageMap records. If it is, it returns an error to prevent deletion.
// Parameters: tx (gorm.DB) - The database transaction
// Returns: error - An error if the deletion is not allowed
func (asr *ASRProfile) BeforeDelete(tx *gorm.DB) error {
	var langMapCount int64
	if err := tx.Model(&LanguageMap{}).Where("asr_id = ?", asr.ID).Count(&langMapCount).Error; err != nil {
		return err
	}
	if langMapCount > 0 {
		return fmt.Errorf(
			"%w: ASRProfile '%s' is referenced by %d LanguageMap(s)",
			shared.ErrCustomForeignKeyViolation,
			asr.ASRName,
			langMapCount,
		)
	}
	return nil
}

// ! Database specific validations and actions
// No business logic goes here, only code that operates on the database and database tables directly

func (asr *ASRProfile) validateVendor(tx *gorm.DB) (err error) {
	var exists Vendor

	result := tx.
		Model(Vendor{}).
		Take(&exists, "id = ?", asr.VendorID)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%svendor_id: vendor with Id '%s' does not exist", shared.HookErrorPrefix, asr.VendorID)
		}

		return fmt.Errorf(shared.HookErrorPrefix + "db error validating vendor record")
	}

	return nil
}

func (asr *ASRProfile) validateDialect(tx *gorm.DB) (err error) {
	var exists Dialect

	result := tx.
		Model(Dialect{}).
		Where("id = ?", asr.DialectCode).
		Take(&exists)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%sdialect_code: dialect with code '%s' does not exist", shared.HookErrorPrefix, asr.DialectCode)
		}

		return fmt.Errorf(shared.HookErrorPrefix + "db error validating dialect record")
	}

	return nil
}
