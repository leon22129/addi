package CONFIGQUERY

import (
	"time"

	"gorm.io/plugin/soft_delete"
)

type SIPTrunkQuery struct {
	ID                  string `gorm:"column:id"`
	SubClientID         string `gorm:"column:subclient_id"`
	TrunkName           string `gorm:"column:trunk_name"`
	RemoteIP            string `gorm:"column:remote_ip"`
	RemotePort          int    `gorm:"column:remote_port"`
	User                string `gorm:"column:user"`
	Password            string `gorm:"column:password"`
	DefaultANI          string `gorm:"column:default_ani"`
	Enabled             bool   `gorm:"column:enabled"`
	Realm               string `gorm:"column:realm"`
	Domain              string `gorm:"column:domain"`
	TrunkPort           int    `gorm:"column:trunk_port"`
	OptionInterval      int    `gorm:"column:option_interval"`
	RequireRegistration bool   `gorm:"column:require_registration"`
	IsDirect            bool   `gorm:"column:is_direct"`
	ParentCode          string `gorm:"column:parent_code"`
	SBCGroupID          int    `gorm:"column:sbc_group_id"`
	TenantID            string `gorm:"column:tenant_id"`
	TransactionHeader   string `gorm:"column:transaction_header"`

	CreatedAt time.Time             `gorm:"column:created_at"`
	UpdatedAt time.Time             `gorm:"column:updated_at"`
	DeletedAt soft_delete.DeletedAt `gorm:"column:deleted_at"`

	SubClientName string `gorm:"column:subclient_name"`
	ClientID      string `gorm:"column:client_id"`
	ClientName    string `gorm:"column:client_name"`
}

// satisfy XSERVICE.Model
func (stq *SIPTrunkQuery) TableName() string { return "siptrunk" }
func (stq *SIPTrunkQuery) GetID() string     { return stq.ID }
func (stq *SIPTrunkQuery) SetID(id string)   {}

func (stq *SIPTrunkQuery) GetJoins() []string {
	return []string{
		// "lanaguage_map",
		"join subclient on siptrunk.subclient_id = subclient.id",
		"join client on subclient.master_key = client.id"}
}

func (stq *SIPTrunkQuery) GetSelectColumns() []string {
	return []string{
		"siptrunk.id",
		"siptrunk.subclient_id",
		"siptrunk.trunk_name",
		"siptrunk.remote_ip",
		"siptrunk.remote_port",
		"siptrunk.user",
		"siptrunk.password",
		"siptrunk.default_ani",
		"siptrunk.enabled",
		"siptrunk.realm",
		"siptrunk.user",
		"siptrunk.domain",
		"siptrunk.trunk_port",
		"siptrunk.option_interval",
		"siptrunk.require_registration",
		"siptrunk.is_direct",
		"siptrunk.parent_code",
		"siptrunk.sbc_group_id",
		"siptrunk.tenant_id",
		"siptrunk.transaction_header",
		"siptrunk.created_at as created_at",
		"siptrunk.updated_at as updated_at",
		"subclient.subclient_name",
		"client.id as client_id",
		"client.client_name"}
}
