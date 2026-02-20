package CONFIGQUERY

import (
	"time"

	"gorm.io/plugin/soft_delete"
)

type TranslationMapQuery struct {
	ID              string `gorm:"column:id"`
	MapName         string `gorm:"column:map_name"`
	MapIndex        string `gorm:"column:map_index"`
	SubClientId     string `gorm:"column:subclient_id"`
	SourceLanguage  string `gorm:"column:source_language"`
	TargetLanguage  string `gorm:"column:target_language"`
	Profile         string `gorm:"column:profile"`
	SkipTranslation bool   `gorm:"column:skip_translation"`

	CreatedAt time.Time             `gorm:"column:created_at"`
	UpdatedAt time.Time             `gorm:"column:updated_at"`
	DeletedAt soft_delete.DeletedAt `gorm:"column:deleted_at"`

	SubClientName string `gorm:"column:subclient_name"`
	ClientID      string `gorm:"column:client_id"`
	ClientName    string `gorm:"column:client_name"`
	ProfileName   string `gorm:"column:profile_name"`
}

// satisfy XSERVICE.Model
func (tmq *TranslationMapQuery) TableName() string { return "translation_map" }
func (tmq *TranslationMapQuery) GetID() string     { return tmq.ID }
func (tmq *TranslationMapQuery) SetID(id string)   {}

func (tmq *TranslationMapQuery) GetJoins() []string {
	return []string{
		"join subclient on translation_map.subclient_id = subclient.id",
		"join client on subclient.master_key = client.id",
		"join translation_engine on translation_map.profile = translation_engine.id"}
}

func (stq *TranslationMapQuery) GetSelectColumns() []string {
	return []string{
		"translation_map.id",
		"map_name",
		"map_index",
		"subclient_id",
		"source_language",
		"target_language",
		"profile",
		"skip_translation",
		"translation_map.created_at as created_at",
		"translation_map.updated_at as updated_at",
		"subclient.subclient_name",
		"client.id as client_id",
		"client.client_name",
		"translation_engine.engine_name as profile_name"}
}
