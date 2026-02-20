package CONFIGQUERY

import (
	"time"

	"gorm.io/plugin/soft_delete"
)

type DirectoryQuery struct {
	ID                  string  `gorm:"column:id"`
	DirectoryID         string  `gorm:"column:directory_id"`
	PhoneNumber         string  `gorm:"column:phone_number"`
	SubClientId         string  `gorm:"column:subclient_id"`
	SipTrunkId          string  `gorm:"column:siptrunk_id"`
	LanguageId          string  `gorm:"column:language_id"`
	TargetId            string  `gorm:"column:target_id"`
	Greeting            string  `gorm:"column:greeting"`
	GreetingCode        string  `gorm:"column:greeting_code"`
	GreetingModel       string  `gorm:"column:greeting_model"`
	Transcription       string  `gorm:"column:transcription_id"`
	SingleChannelBridge bool    `gorm:"column:single_channel_bridge"`
	Outbound            string  `gorm:"column:outbound"`
	OutboundTrunk       string  `gorm:"column:outbound_trunk"`
	OutboundClose       bool    `gorm:"column:outbound_close"`
	InboundAgent        bool    `gorm:"column:inbound_agent"`
	OutboundAgent       bool    `gorm:"column:outbound_agent"`
	TransactionKey      string  `gorm:"column:transaction_key"`
	ComfortTone         bool    `gorm:"column:comfort_tone"`
	Moderation          float64 `gorm:"column:moderation"`
	DLP                 string  `gorm:"column:dlp"`
	DLPRealtime         bool    `gorm:"column:dlp_realtime"`
	Wrapup              string  `gorm:"column:wrapup"`

	CreatedAt time.Time             `gorm:"column:created_at"`
	UpdatedAt time.Time             `gorm:"column:updated_at"`
	DeletedAt soft_delete.DeletedAt `gorm:"column:deleted_at"`

	SubClientName string `gorm:"column:subclient_name"`
	ClientID      string `gorm:"column:client_id"`
	ClientName    string `gorm:"column:client_name"`
	LanguageName  string `gorm:"column:language_name"`
	TargetName    string `gorm:"column:target_name"`
}

// satisfy XSERVICE.Model
func (dq *DirectoryQuery) TableName() string { return "directory" }
func (dq *DirectoryQuery) GetID() string     { return dq.ID }
func (dq *DirectoryQuery) SetID(id string)   {}

func (dq *DirectoryQuery) GetJoins() []string {
	return []string{
		// "lanaguage_map",
		"join subclient on directory.subclient_id = subclient.id",
		"join client on subclient.master_key = client.id",
		"join language_map as sourceL on directory.language_id = sourceL.id",
		"join language_map as targetL on directory.target_id = targetL.id"}
}

func (dq *DirectoryQuery) GetSelectColumns() []string {
	return []string{
		"directory.id",
		"directory.directory_id",
		"directory.phone_number",
		"directory.subclient_id as subclient_id",
		"directory.siptrunk_id",
		"directory.language_id",
		"directory.target_id",
		"directory.greeting",
		"directory.greeting_code",
		"directory.greeting_model",
		"directory.transcription_id",
		"directory.single_channel_bridge",
		"directory.outbound",
		"directory.outbound_trunk",
		"directory.outbound_close",
		"directory.inbound_agent",
		"directory.outbound_agent",
		"directory.transaction_key",
		"directory.comfort_tone",
		"directory.moderation",
		"directory.dlp",
		"directory.dlp_realtime",
		"directory.wrapup",
		"directory.created_at as created_at",
		"directory.updated_at as updated_at",
		"subclient.subclient_name",
		"client.id as client_id",
		"client.client_name",
		"sourceL.map_name as language_name",
		"targetL.map_name as target_name"}
}
