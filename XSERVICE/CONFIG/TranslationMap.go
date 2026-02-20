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

type TranslationMap struct {
	XSERVICE.Model  `json:"-" gorm:"-"`
	ID              string `json:"id"               gorm:"column:id;type:char(36);primaryKey"`
	MapName         string `json:"map_name"         gorm:"column:map_name;type:varchar(100);not null;uniqueIndex:udx_translation_map_name_subclient"`
	MapIndex        string `json:"map_index"        gorm:"column:map_index;type:varchar(255);not null;uniqueIndex:udx_translation_map_index_subclient"`
	SubClientId     string `json:"subclient_id"     gorm:"column:subclient_id;type:char(36);not null;uniqueIndex:udx_translation_map_name_subclient;uniqueIndex:udx_translation_map_index_subclient"`
	SourceLanguage  string `json:"source_language"  gorm:"column:source_language;type:varchar(36);not null"`
	TargetLanguage  string `json:"target_language"  gorm:"column:target_language;type:varchar(36);not null"`
	Profile         string `json:"profile"          gorm:"column:profile;type:varchar(36);not null"`
	SkipTranslation bool   `json:"skip_translation" gorm:"column:skip_translation;type:tinyint(1);default:0;not null"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_translation_map_name_subclient;uniqueIndex:udx_translation_map_index_subclient"`
}

func (t *TranslationMap) Swap() *TranslationMap {
	n := &TranslationMap{}
	n.ID = uuid.New().String()
	n.SourceLanguage = t.TargetLanguage
	n.TargetLanguage = t.SourceLanguage
	n.SkipTranslation = t.SkipTranslation
	n.Profile = t.Profile
	n.MapIndex = "[" + t.SubClientId + "]-[" + n.SourceLanguage + "]-[" + n.TargetLanguage + "]"
	return n
}

func (tm *TranslationMap) TableName() string {
	return "translation_map" // Customize if needed
}

func (tm *TranslationMap) GetID() string {
	return tm.ID
}

func (tm *TranslationMap) SetID(id string) {
	tm.ID = id
}

func (tm *TranslationMap) BeforeCreate(tx *gorm.DB) error {
	// Create MapIndex based on source/target languages
	// This is going to be the map key on the DBLoad_TranslationMaps
	tm.SourceLanguage = strings.ToUpper(tm.SourceLanguage)
	tm.TargetLanguage = strings.ToUpper(tm.TargetLanguage)
	tm.MapIndex = "[" + tm.SubClientId + "]-[" + tm.SourceLanguage + "]-[" + tm.TargetLanguage + "]"
	if tm.ID == "" {
		tm.ID = uuid.New().String()
	}
	if err := tm.validateDialects(tx); err != nil {
		return err
	}
	if err := tm.validateTranslationEngine(tx); err != nil {
		return err
	}
	if err := tm.validateSubClient(tx); err != nil {
		return err
	}
	return nil
}

func (tm *TranslationMap) BeforeUpdate(tx *gorm.DB) error {
	// Create MapIndex based on source/target languages
	// This is going to be the map key on the DBLoad_TranslationMaps
	tm.MapIndex = "[" + tm.SubClientId + "]-[" + tm.SourceLanguage + "]-[" + tm.TargetLanguage + "]"
	if err := tm.validateDialects(tx); err != nil {
		return err
	}
	if err := tm.validateTranslationEngine(tx); err != nil {
		return err
	}
	if err := tm.validateSubClient(tx); err != nil {
		return err
	}
	return nil
}

func (tm *TranslationMap) validateDialects(tx *gorm.DB) error {
	// Checking if the source and target dialects are the same here..
	if tm.SourceLanguage == tm.TargetLanguage {
		return fmt.Errorf("%ssource_language/target_language:source_language and target_language cannot be the same", shared.HookErrorPrefix)
	}
	if err := tx.Model(Dialect{}).Take(&Dialect{}, "id = ?", tm.SourceLanguage).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%ssource_language:dialect with id '%s' does not exist", shared.HookErrorPrefix, tm.SourceLanguage)
		}
		return fmt.Errorf("%sdb error validating vendor record", shared.HookErrorPrefix)
	}
	if err := tx.Model(Dialect{}).Take(&Dialect{}, "id = ?", tm.TargetLanguage).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%starget_language:dialect with id '%s' does not exist", shared.HookErrorPrefix, tm.TargetLanguage)
		}
		return fmt.Errorf("%sdb error validating vendor record", shared.HookErrorPrefix)
	}
	return nil
}

func (tm *TranslationMap) validateTranslationEngine(tx *gorm.DB) error {
	if err := tx.Model(XEngine{}).Take(&XEngine{}, "id = ?", tm.Profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%sprofile:translation engine with id '%s' does not exist", shared.HookErrorPrefix, tm.Profile)
		}
		return fmt.Errorf("%sdb error validating vendor record", shared.HookErrorPrefix)
	}
	return nil
}

func (tm *TranslationMap) validateSubClient(tx *gorm.DB) error {
	if err := tx.Model(SubClient{}).Take(&SubClient{}, "id = ?", tm.SubClientId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%ssubclient_id:sub client with id '%s' does not exist", shared.HookErrorPrefix, tm.SubClientId)
		}
		return fmt.Errorf("%sdb error validating sub client record", shared.HookErrorPrefix)
	}
	return nil
}
