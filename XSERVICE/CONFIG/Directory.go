package CONFIG

import (
	"Translator/XSERVICE"
	shared "Translator/XSERVICE/SHARED"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

type DirectoryMap struct {
	TelNumbers map[string]*Directory
}

type Directory struct {
	XSERVICE.Model `json:"-" gorm:"-"`

	Scripts []string `json:"scripts,omitempty" gorm:"-"`

	ID                  string  `json:"id"                              gorm:"column:id;type:char(36);not null;primaryKey"`
	DirectoryID         string  `json:"directory_id,omitempty"          gorm:"column:directory_id;type:varchar(255);not null;uniqueIndex:udx_dir_dirid_siptrunkid"`
	PhoneNumber         string  `json:"e164,omitempty"                  gorm:"column:phone_number;type:varchar(20);not null;uniqueIndex:udx_dir_phonenumber"`
	SubClientId         string  `json:"subclient_id,omitempty"          gorm:"column:subclient_id;type:char(36);not null"`
	SipTrunkId          string  `json:"siptrunk_id,omitempty"           gorm:"column:siptrunk_id;type:char(36);not null;uniqueIndex:udx_dir_dirid_siptrunkid"`
	LanguageId          string  `json:"source_dialect,omitempty"        gorm:"column:language_id;type:char(36);not null"`
	TargetId            string  `json:"target_dialect,omitempty"        gorm:"column:target_id;type:char(36);not null"`
	Greeting            string  `json:"greeting,omitempty"              gorm:"column:greeting;type:text;not null"`
	GreetingCode        string  `json:"greeting_code,omitempty"         gorm:"column:greeting_code;type:varchar(64);not null"`
	GreetingModel       string  `json:"greeting_model,omitempty"        gorm:"column:greeting_model;type:varchar(255);not null"`
	Transcription       string  `json:"transcription_id,omitempty"      gorm:"column:transcription_id;type:varchar(255)"`
	SingleChannelBridge bool    `json:"single_channel_bridge,omitempty" gorm:"column:single_channel_bridge;type:bool"`
	Outbound            string  `json:"outbound,omitempty"              gorm:"column:outbound;type:varchar(255)"`
	OutboundTrunk       string  `json:"outbound_trunk,omitempty"        gorm:"column:outbound_trunk;type:varchar(255)"`
	OutboundClose       bool    `json:"outbound_close,omitempty"        gorm:"column:outbound_close;type:bool"`
	InboundAgent        bool    `json:"inbound_agent,omitempty"         gorm:"column:inbound_agent;type:bool"`
	OutboundAgent       bool    `json:"outbound_agent,omitempty"        gorm:"column:outbound_agent;type:bool"`
	TransactionKey      string  `json:"transaction_key,omitempty"       gorm:"column:transaction_key;type:varchar(255)"`
	ComfortTone         bool    `json:"comfort_tone,omitempty"          gorm:"column:comfort_tone;type:bool"`
	Moderation          float64 `json:"moderation,omitempty"            gorm:"column:moderation;type:double"`
	DLP                 string  `json:"dlp,omitempty"                   gorm:"column:dlp;type:varchar(255)"`
	DLPRealtime         bool    `json:"dlp_realtime,omitempty"          gorm:"column:dlp_realtime;type:bool"`
	Wrapup              string  `json:"wrapup,omitempty"                gorm:"column:wrapup;type:text"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_dir_phonenumber;uniqueIndex:udx_dir_dirid_siptrunkid"`
}

func (u *Directory) BeforeCreate(tx *gorm.DB) (err error) {

	if u.ID == "" {
		u.ID = uuid.New().String()
	}

	// Validate all relations
	if err := u.validateSubClient(tx); err != nil {
		return err
	}
	if err := u.validateSIPTrunk(tx); err != nil {
		return err
	}
	if err := u.validateSourceLanguageMap(tx); err != nil {
		return err
	}
	if err := u.validateTargetLanguageMap(tx); err != nil {
		return err
	}

	if err := u.validateSourceTarget(); err != nil {
		return err
	}

	return nil
}

func (u *Directory) BeforeUpdate(tx *gorm.DB) (err error) {
	if err := u.validateSubClient(tx); err != nil {
		return err
	}
	if err := u.validateSIPTrunk(tx); err != nil {
		return err
	}
	if err := u.validateSourceLanguageMap(tx); err != nil {
		return err
	}
	if err := u.validateTargetLanguageMap(tx); err != nil {
		return err
	}

	if err := u.validateSourceTarget(); err != nil {
		return err
	}

	return nil
}

func (u *Directory) TableName() string {
	return "directory" // Customize if needed
}

func (u *Directory) GetID() string {
	return u.ID
}

func (u *Directory) SetID(id string) {
	u.ID = id
}

func (u *Directory) validateSubClient(tx *gorm.DB) (err error) {
	var exists SubClient
	result := tx.Model(SubClient{}).
		Where(SubClient{ID: u.SubClientId}).
		Take(&exists)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%ssub_client_id: SubClient with ID '%s' does not exist", shared.HookErrorPrefix, u.SubClientId)
		}
		return fmt.Errorf(shared.HookErrorPrefix + "db error validating subclient record")
	}
	return nil
}

func (u *Directory) validateSIPTrunk(tx *gorm.DB) (err error) {
	var exists SIPTrunk
	result := tx.Model(SIPTrunk{}).
		Where(SIPTrunk{ID: u.SipTrunkId}).
		Take(&exists)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%ssip_trunk_id: SIPTrunk with ID '%s' does not exist", shared.HookErrorPrefix, u.SipTrunkId)
		}
		return fmt.Errorf(shared.HookErrorPrefix + "db error validating siptrunk record")
	}
	return nil
}

func (u *Directory) validateSourceLanguageMap(tx *gorm.DB) (err error) {
	var exists LanguageMap
	result := tx.Model(LanguageMap{}).
		Where("id = ? AND subclient_id = ?", u.LanguageId, u.SubClientId).
		Take(&exists)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%slanguage_id: LanguageMap with ID '%s' does not exist or does not belong to subclient '%s'",
				shared.HookErrorPrefix, u.LanguageId, u.SubClientId)
		}
		return fmt.Errorf(shared.HookErrorPrefix + "db error validating languagemap record")
	}
	return nil
}

func (u *Directory) validateTargetLanguageMap(tx *gorm.DB) (err error) {
	var exists LanguageMap
	result := tx.Model(LanguageMap{}).
		Where("id = ? AND subclient_id = ?", u.TargetId, u.SubClientId).
		Take(&exists)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%starget_id: LanguageMap with ID '%s' does not exist or does not belong to subclient '%s'",
				shared.HookErrorPrefix, u.TargetId, u.SubClientId)
		}
		return fmt.Errorf(shared.HookErrorPrefix + "db error validating languagemap record")
	}
	return nil
}

// validateSourceTargetDifferent ensures that source and target languages are not the same
// It prevents creation of meaningless translation pairs where source equals target
func (u *Directory) validateSourceTarget() error {
	if u.LanguageId == u.TargetId {
		return fmt.Errorf("%sinvalid_language_pair: Source language and target language cannot be the same",
			shared.HookErrorPrefix)
	}
	return nil
}
