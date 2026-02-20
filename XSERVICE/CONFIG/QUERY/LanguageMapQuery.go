package CONFIGQUERY

import (
	"gorm.io/plugin/soft_delete"
)

type LanguageMapQuery struct {
	ID          string `gorm:"column:id"`
	MapName     string `gorm:"column:map_name"`
	SubClientId string `gorm:"column:subclient_id"`
	Dialect_Id  string `gorm:"column:dialect_id"`
	ASR_Id      string `gorm:"column:asr_id"`
	TTS_Id      string `gorm:"column:tts_id"`

	DeletedAt soft_delete.DeletedAt `gorm:"column:deleted_at"`

	SubClientName string `gorm:"column:subclient_name"`
	ClientID      string `gorm:"column:client_id"`
	ClientName    string `gorm:"column:client_name"`
	ASRName       string `gorm:"column:asr_name"`
	TTSName       string `gorm:"column:tts_profile_name"`
}

// satisfy XSERVICE.Model
func (lmq *LanguageMapQuery) TableName() string { return "language_map" }
func (lmq *LanguageMapQuery) GetID() string     { return lmq.ID }
func (lmq *LanguageMapQuery) SetID(id string)   {}

func (lm *LanguageMapQuery) GetJoins() []string {
	return []string{
		// "lanaguage_map",
		// INNER JOINs for required relationships
		"INNER JOIN subclient ON language_map.subclient_id = subclient.id AND subclient.deleted_at = 0",
		"INNER JOIN client ON subclient.master_key = client.id AND client.deleted_at = 0",
		// LEFT JOINs for optional relationships with COALESCE for null safety
		"LEFT JOIN asr_engine ON language_map.asr_id = asr_engine.id AND asr_engine.deleted_at = 0",
		"LEFT JOIN tts_engine ON language_map.tts_id = tts_engine.id AND tts_engine.deleted_at = 0",
	}
}

func (lm *LanguageMapQuery) GetSelectColumns() []string {
	return []string{
		"language_map.id",
		"language_map.map_name",
		"language_map.subclient_id",
		"language_map.dialect_id",
		"language_map.asr_id",
		"language_map.tts_id",
		"language_map.updated_at",
		"COALESCE(subclient.subclient_name, '') as subclient_name",
		"client.id as client_id",
		"COALESCE(client.client_name, '') as client_name",
		"COALESCE(asr_engine.asr_name, '') as asr_name",
		"COALESCE(tts_engine.tts_profile_name, '') as tts_profile_name",
	}
}
