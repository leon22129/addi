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

type TTSProfile struct {
	XSERVICE.Model      `json:"-" gorm:"-"`
	Id                  string `json:"id"                   gorm:"column:id;type:char(36);primaryKey"`
	TTSProfileName      string `json:"tts_profile_name"     gorm:"column:tts_profile_name;type:varchar(64);not null;uniqueIndex:udx_tts_profile_name"`
	Description         string `json:"description"          gorm:"column:description;type:varchar(255);not null"`
	VendorId            string `json:"vendor_id"            gorm:"column:vendor_id;type:char(36);not null;uniqueIndex:udx_vendor_model_dialect"`
	DialectCode         string `json:"dialect_code"         gorm:"column:dialect_code;type:char(36);not null;uniqueIndex:udx_vendor_model_dialect"`
	AlternateIdentifier string `json:"alternate_identifier" gorm:"column:alternate_identifier;type:varchar(255)"`
	VendorModel         string `json:"vendor_model"         gorm:"column:vendor_model;type:varchar(255);not null;uniqueIndex:udx_vendor_model_dialect"`
	Gender              string `json:"gender"               gorm:"column:gender;type:varchar(10);not null"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_tts_profile_name;uniqueIndex:udx_vendor_model_dialect"`
}

func (t *TTSProfile) TableName() string {
	return "tts_engine" // Customize if needed
}

func (t *TTSProfile) GetID() string {
	return t.Id
}

func (t *TTSProfile) SetID(id string) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		log.Err(err).Msg("Failed to parse UUID")
		return
	}

	t.Id = parsed.String()
}

func (t *TTSProfile) BeforeCreate(tx *gorm.DB) error {
	if t.Id == "" {
		t.Id = uuid.New().String()
	}
	t.DialectCode = strings.ToUpper(t.DialectCode)
	if err := t.validateVendor(tx); err != nil {
		return err
	}

	if err := t.validateDialect(tx); err != nil {
		return err
	}
	return nil
}

func (t *TTSProfile) BeforeUpdate(tx *gorm.DB) error {
	if err := t.validateVendor(tx); err != nil {
		return err
	}
	t.DialectCode = strings.ToUpper(t.DialectCode)
	if err := t.validateDialect(tx); err != nil {
		return err
	}
	return nil
}

// BeforeDelete is a GORM hook triggered before deleting a TTSProfile record
// It checks if the TTSProfile is referenced by any LanguageMap records.. If it is, it returns an error to prevent deletion
// Parameters: tx (*gorm.DB) - The database transaction
// Returns: error - An error if the TTSProfile is referenced by LanguageMap records
func (t *TTSProfile) BeforeDelete(tx *gorm.DB) error {
	var langMapCount int64
	if err := tx.Model(&LanguageMap{}).Where("tts_id = ?", t.Id).Count(&langMapCount).Error; err != nil {
		return err
	}
	if langMapCount > 0 {
		return fmt.Errorf(
			"%w: TTSProfile '%s' is referenced by %d LanguageMap(s)",
			shared.ErrCustomForeignKeyViolation,
			t.TTSProfileName,
			langMapCount,
		)
	}
	return nil
}

func (t *TTSProfile) validateVendor(tx *gorm.DB) error {
	if err := tx.Model(Vendor{}).Take(&Vendor{}, "id = ?", t.VendorId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%svendor_id:vendor with id '%s' does not exist", shared.HookErrorPrefix, t.VendorId)
		}

		return fmt.Errorf("%sdb error validating vendor record", shared.HookErrorPrefix)
	}

	return nil
}

func (t *TTSProfile) validateDialect(tx *gorm.DB) error {
	if err := tx.Model(Dialect{}).Take(&Dialect{}, "id = ?", t.DialectCode).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%sdialect_code:dialect with id '%s' does not exist", shared.HookErrorPrefix, t.DialectCode)
		}

		return fmt.Errorf("%sdb error validating vendor record", shared.HookErrorPrefix)
	}

	return nil
}
