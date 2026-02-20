package CONFIG

import (
	"Translator/XSERVICE"
	shared "Translator/XSERVICE/SHARED"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

type LanguageMap struct {
	XSERVICE.Model `json:"-" gorm:"-"`
	ID             string `json:"id"           gorm:"column:id;type:char(36);primaryKey"`
	MapName        string `json:"map_name"     gorm:"column:map_name;type:varchar(255);not null;uniqueIndex:udx_map_name"`
	SubClientId    string `json:"subclient_id" gorm:"column:subclient_id;type:char(36);not null"`
	Dialect_Id     string `json:"dialect_id"   gorm:"column:dialect_id;type:char(36);not null"`
	ASR_Id         string `json:"asr_id"       gorm:"column:asr_id;type:char(36);not null"`
	TTS_Id         string `json:"tts_id"       gorm:"column:tts_id;type:char(36);not null"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_map_name"`
}

func (lm *LanguageMap) TableName() string {
	return "language_map" // Customize if needed
}

func (lm *LanguageMap) GetID() string {
	return lm.ID
}

func (lm *LanguageMap) SetID(id string) {
	lm.ID = id
}

func (lm *LanguageMap) BeforeCreate(tx *gorm.DB) error {
	if lm.ID == "" {
		lm.ID = uuid.New().String()
	}
	lm.Dialect_Id = strings.ToUpper(lm.Dialect_Id)
	if err := lm.validateDialect(tx); err != nil {
		return err
	}
	if err := lm.validateASR(tx); err != nil {
		return err
	}
	if err := lm.validateTTS(tx); err != nil {
		return err
	}
	if err := lm.validateSubClient(tx); err != nil {
		return err
	}
	return nil
}

func (lm *LanguageMap) BeforeUpdate(tx *gorm.DB) error {
	lm.Dialect_Id = strings.ToUpper(lm.Dialect_Id)
	if err := lm.validateDialect(tx); err != nil {
		return err
	}
	if err := lm.validateASR(tx); err != nil {
		return err
	}
	if err := lm.validateTTS(tx); err != nil {
		return err
	}
	if err := lm.validateSubClient(tx); err != nil {
		return err
	}
	return nil
}

// BeforeDelete() - adding this function to handle the deletion of a LanguageMap record
// !I have added checks for the columns - LanguageId & TargetId as well, because.. Directory model uses both as foreign key..
// It prevents deletion if any Directory references this LanguageMap via LanguageId or TargetId.
// Parameters: tx (gorm.DB) - The database transaction
// Returns: error - An error if the LanguageMap is referenced by any Directory
func (lm *LanguageMap) BeforeDelete(tx *gorm.DB) error {
	var dirCount int64
	if err := tx.Model(&Directory{}).Where("language_id = ? OR target_id = ?", lm.ID, lm.ID).Count(&dirCount).Error; err != nil {
		return err
	}
	if dirCount > 0 {
		return fmt.Errorf(
			"%w: LanguageMap '%s' is referenced by %d Directory record(s)",
			shared.ErrCustomForeignKeyViolation,
			lm.MapName,
			dirCount,
		)
	}
	return nil
}

func (lm *LanguageMap) validateDialect(tx *gorm.DB) error {
	if err := tx.Model(Dialect{}).Take(&Dialect{}, "id = ?", lm.Dialect_Id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%sdialect_id:dialect with id '%s' does not exist", shared.HookErrorPrefix, lm.Dialect_Id)
		}

		return fmt.Errorf("%sdb error validating vendor record", shared.HookErrorPrefix)
	}
	return nil
}

func (lm *LanguageMap) validateASR(tx *gorm.DB) error {
	if err := tx.Model(ASRProfile{}).Take(&ASRProfile{}, "id = ?", lm.ASR_Id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%sasr_id:asr with id '%s' does not exist", shared.HookErrorPrefix, lm.ASR_Id)
		}
		return fmt.Errorf("%sdb error validating asr record", shared.HookErrorPrefix)
	}
	return nil
}

func (lm *LanguageMap) validateTTS(tx *gorm.DB) error {
	if err := tx.Model(TTSProfile{}).Take(&TTSProfile{}, "id = ?", lm.TTS_Id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%stts_id:tts with id '%s' does not exist", shared.HookErrorPrefix, lm.TTS_Id)
		}
		return fmt.Errorf("%sdb error validating tts record", shared.HookErrorPrefix)
	}
	return nil
}

func (lm *LanguageMap) validateSubClient(tx *gorm.DB) error {
	if err := tx.Model(SubClient{}).Take(&SubClient{}, "id = ?", lm.SubClientId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%ssubclient_id:sub client with id '%s' does not exist", shared.HookErrorPrefix, lm.SubClientId)
		}
		return fmt.Errorf("%sdb error validating sub client record", shared.HookErrorPrefix)
	}
	return nil
}
