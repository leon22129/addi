package CONFIG

import (
	"Translator/XSERVICE"
	shared "Translator/XSERVICE/SHARED"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

type Dialect struct {
	XSERVICE.Model `json:"-" gorm:"-"`
	PK             uint   `json:"pk"           gorm:"column:pk;primaryKey;autoIncrement"`
	ID             string `json:"id"           gorm:"column:id;type:char(36);uniqueIndex:udx_dialect_id"`
	CountryCode    string `json:"country_code" gorm:"country_code;type:varchar(2);not null"`
	DialectCode    string `json:"dialect_code" gorm:"dialect_code;type:varchar(255);not null"` // BCP47 Language Code e.g en-US, es-ES etc
	DialectName    string `json:"dialect_name" gorm:"dialect_name;type:varchar(255);not null"`
	DisplayCode    string `json:"display_code" gorm:"display_code;type:varchar(255);not null"` // Same as DialectCode e.g en-US, es-ES etc

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_dialect_id"`

	oldID string `gorm:"-"`
}

func (d *Dialect) TableName() string {
	return "dialect" // Customize if needed
}

func (d *Dialect) GetID() string {
	return d.ID
}

func (d *Dialect) SetID(id string) {
	d.ID = id
}

func (d *Dialect) BeforeCreate(tx *gorm.DB) error {
	d.ID = strings.ToUpper(d.DialectCode)
	if err := d.validateCountry(tx); err != nil {
		return err
	}
	return nil
}

func (d *Dialect) BeforeUpdate(tx *gorm.DB) error {
	var oldDialect Dialect
	if err := tx.First(&oldDialect, d.PK).Error; err != nil {
		return err
	}
	d.oldID = oldDialect.ID

	log.Info().Str("func", "BeforreUpdate").Msgf("oldId: %s", d.oldID)

	d.ID = strings.ToUpper(d.DialectCode)
	if err := d.validateCountry(tx); err != nil {
		return err
	}

	return nil
}

func (d *Dialect) AfterUpdate(tx *gorm.DB) error {
	oldID := d.oldID
	newID := d.ID

	log.Info().Str("func", "AfterUpdate").Msgf("oldId: %s, newId: %s", oldID, newID)
	if oldID != newID {
		// Update ASRProfile
		var asrProfiles []ASRProfile
		if err := tx.Where("dialect_code = ?", oldID).Find(&asrProfiles).Error; err != nil {
			log.Error().Str("func", "AfterUpdate").Msgf("ASR - oldId: %s, query error: %s", oldID, err.Error())
			return err
		}
		for _, profile := range asrProfiles {
			profile.DialectCode = newID
			if err := tx.Save(&profile).Error; err != nil {
				log.Error().Str("func", "AfterUpdate").Msgf("ASR- oldId: %s, newId: %s, error:%s", oldID, newID, err.Error())
				return err
			}
		}
		// Update TTSProfile
		var profiles []TTSProfile
		if err := tx.Where("dialect_code = ?", oldID).Find(&profiles).Error; err != nil {
			log.Error().Str("func", "AfterUpdate").Msgf("TTS - oldId: %s, query error: %s", oldID, err.Error())
			return err
		}
		for _, profile := range profiles {
			profile.DialectCode = newID
			if err := tx.Save(&profile).Error; err != nil {
				log.Error().Str("func", "AfterUpdate").Msgf("TTS- oldId: %s, newId: %s, error:%s", oldID, newID, err.Error())
				return err
			}
		}
		// Update LanguageMap
		var langMaps []LanguageMap
		if err := tx.Where("dialect_id = ?", oldID).Find(&langMaps).Error; err != nil {
			log.Error().Str("func", "AfterUpdate").Msgf("LanguageMap - oldId: %s, query error: %s", oldID, err.Error())
			return err
		}
		for _, lm := range langMaps {
			lm.Dialect_Id = newID
			if err := tx.Save(&lm).Error; err != nil {
				log.Error().Msgf("LanguageMap- oldId: %s, newId: %s, error:%s", oldID, newID, err.Error())
				return err
			}
		}
		// Update TranslationMap (source_language and target_language)
		var transMaps []TranslationMap
		if err := tx.Where("source_language = ? OR target_language = ?", oldID, oldID).Find(&transMaps).Error; err != nil {
			log.Error().Str("func", "AfterUpdate").Msgf("TranslationMap - oldId: %s, query error: %s", oldID, err.Error())
			return err
		}
		for _, tm := range transMaps {
			changed := false
			if tm.SourceLanguage == oldID {
				tm.SourceLanguage = newID
				changed = true
			}
			if tm.TargetLanguage == oldID {
				tm.TargetLanguage = newID
				changed = true
			}
			if changed {
				if err := tx.Save(&tm).Error; err != nil {
					log.Error().Str("func", "AfterUpdate").Msgf("TranslationMap- oldId: %s, newId: %s, error:%s", oldID, newID, err.Error())
					return err
				}
			}
		}
		// Update XEngine (source_dialect and target_dialect)
		var xengines []XEngine
		if err := tx.Where("source_dialect = ? OR target_dialect = ?", oldID, oldID).Find(&xengines).Error; err != nil {
			log.Error().Str("func", "AfterUpdate").Msgf("XEngine - oldId: %s, query error: %s", oldID, err.Error())
			return err
		}
		for _, xe := range xengines {
			changed := false
			if xe.SourceDialect == oldID {
				xe.SourceDialect = newID
				changed = true
			}
			if xe.TargetDialect == oldID {
				xe.TargetDialect = newID
				changed = true
			}
			if changed {
				if err := tx.Save(&xe).Error; err != nil {
					log.Error().Str("func", "AfterUpdate").Msgf("XEngine- oldId: %s, newId: %s, error:%s", oldID, newID, err.Error())
					return err
				}
			}
		}
	}
	return nil
}

// BeforeDelete checks if the dialect is referenced by:
// ASR, TTS, LanguageMap, TranslationMap, or XEngine records.
// If it is, it returns an error indicating the foreign key violation. If not, it allows the deletion to proceed.
// This is a custom hook to prevent deletion of dialects that are still in use.
// It counts the references in the respective tables and returns an error if any references are found.
// parameters:
// - tx: *gorm.DB: The GORM database transaction object
// returns: error: An error if the dialect is referenced by any of the specified records, otherwise nil.
func (d *Dialect) BeforeDelete(tx *gorm.DB) error {
	var asrCount, ttsCount, langMapCount, transMapCount, xengineCount int64
	if err := tx.Model(&ASRProfile{}).Where("dialect_code = ?", d.ID).Count(&asrCount).Error; err != nil {
		return err
	}
	if err := tx.Model(&TTSProfile{}).Where("dialect_code = ?", d.ID).Count(&ttsCount).Error; err != nil {
		return err
	}
	if err := tx.Model(&LanguageMap{}).Where("dialect_id = ?", d.ID).Count(&langMapCount).Error; err != nil {
		return err
	}
	if err := tx.Model(&TranslationMap{}).Where("source_language = ?", d.ID).Or("target_language = ?", d.ID).Count(&transMapCount).Error; err != nil {
		return err
	}
	if err := tx.Model(&XEngine{}).Where("source_dialect = ?", d.ID).Or("target_dialect = ?", d.ID).Count(&xengineCount).Error; err != nil {
		return err
	}
	if asrCount > 0 || ttsCount > 0 || langMapCount > 0 || transMapCount > 0 || xengineCount > 0 {
		return fmt.Errorf(
			"%w: dialect '%s' is referenced by %d ASR profile(s), %d TTS profile(s), %d LanguageMap(s), %d TranslationMap(s), %d TranslationEngine(s)",
			shared.ErrCustomForeignKeyViolation,
			d.DialectName,
			asrCount,
			ttsCount,
			langMapCount,
			transMapCount,
			xengineCount,
		)
	}
	return nil
}

func (d *Dialect) validateCountry(tx *gorm.DB) error {
	var exists Country

	if err := tx.First(&exists, Country{ID: d.CountryCode}).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf(shared.HookErrorPrefix+" '%s' country code does not exist", d.CountryCode)
		}
		return fmt.Errorf("db error validating country record")
	}
	return nil
}
