package CONFIG

import (
	"Translator/XSERVICE"
	shared "Translator/XSERVICE/SHARED"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

// SIPTrunk represents a SIP trunk configuration in the database.
type SIPTrunk struct {
	XSERVICE.Model `json:"-" gorm:"-"`
	Scripts        []string    `json:"-" gorm:"-"`
	Handler        interface{} `json:"-" gorm:"-"`

	ID                  string `json:"id,omitempty"                   gorm:"column:id;type:char(36);primaryKey;not null"`
	SubClientID         string `json:"subclient_id,omitempty"         gorm:"column:subclient_id;type:char(36);index;not null"`
	TrunkName           string `json:"trunk_name,omitempty"           gorm:"column:trunk_name;type:varchar(255);not null;uniqueIndex:udx_trunk_name"`
	RemoteIP            string `json:"remote_ip,omitempty"            gorm:"column:remote_ip;type:varchar(45)"`
	RemotePort          int    `json:"remote_port,omitempty"          gorm:"column:remote_port;type:int"`
	User                string `json:"user,omitempty"                 gorm:"column:user;type:varchar(255)"`
	Password            string `json:"password,omitempty"             gorm:"column:password;type:varchar(255)"`
	DefaultANI          string `json:"default_ani,omitempty"          gorm:"column:default_ani;type:varchar(255)"`
	Enabled             bool   `json:"enabled,omitempty"              gorm:"column:enabled;type:tinyint(1)"`
	Realm               string `json:"realm,omitempty"                gorm:"column:realm;type:varchar(255)"`  // For registers
	Domain              string `json:"domain,omitempty"               gorm:"column:domain;type:varchar(255)"` // For auth
	TrunkPort           int    `json:"trunk_port,omitempty"           gorm:"column:trunk_port;type:int"`      // Because registration require dedicated port 0 if not Auth
	OptionInterval      int    `json:"option_interval,omitempty"      gorm:"column:option_interval;type:int"` // 0 == no options otherwise seconds
	RequireRegistration bool   `json:"require_registration,omitempty" gorm:"column:require_registration;type:tinyint(1)"`
	IsDirect            bool   `json:"is_direct,omitempty"            gorm:"column:is_direct;type:tinyint(1)"`
	ParentCode          string `json:"parent_code,omitempty"          gorm:"column:parent_code;type:varchar(255)"`
	SBCGroupID          int    `json:"sbc_group_id,omitempty"         gorm:"column:sbc_group_id;type:int"`
	TenantID            string `json:"tenant_id,omitempty"            gorm:"column:tenant_id;type:varchar(255)"`
	TransactionHeader   string `json:"transaction_header,omitempty"   gorm:"column:transaction_header;type:varchar(255)"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_trunk_name"`
}

// TableName specifies the name of the table in the database
// Returns: string - The name of the table
func (u *SIPTrunk) TableName() string {
	return "siptrunk" // Customize if needed
}

// GetID retrieves the UUID of the SIPTrunk record
// Returns: string - UUID of the SIPTrunk record
func (st *SIPTrunk) GetID() string {
	return st.ID
}

// SetID sets the UUID for the SIPTrunk record
// Validates that the provided string is a valid UUID
// Parameters: id (string) - The UUID to set for the SIPTrunk record
// Returns: error - An error if the UUID is invalid
func (st *SIPTrunk) SetID(id string) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		log.Err(err).Msg("Failed to parse UUID")
		return
	}
	st.ID = parsed.String()
}

// BeforeCreate is a GORM hook that runs before creating a new SIPTrunk record.
// It generates a new UUID for the ID field if it is not already set.
// It also validates the SubClientID to ensure it exists in the database.
// Parameters: tx (gorm.DB) - The database transaction
// Returns: error - An error if the validation fails
func (st *SIPTrunk) BeforeCreate(tx *gorm.DB) error {
	if st.ID == "" {
		st.ID = uuid.New().String()
	}
	return st.validateSubClient(tx)
}

// BeforeUpdate is a GORM hook that is called before updating a record
// It validates the SubClientID to ensure it exists in the database
// Parameters: tx (gorm.DB) - The database transaction
// Returns: error - An error if the validation fails
func (st *SIPTrunk) BeforeUpdate(tx *gorm.DB) error {
	return st.validateSubClient(tx)
}

// BeforeDelete() - adding this hook to handle proper deletion of a SIPTrunk record
// It prevents deletion if any Directory references this SIPTrunk via SipTrunkId
// Parameters: tx (gorm.DB) - The database transaction
// Returns: error - An error if the SIPTrunk is referenced by any Directory
func (st *SIPTrunk) BeforeDelete(tx *gorm.DB) error {
	var dirCount int64
	if err := tx.Model(&Directory{}).Where("siptrunk_id = ?", st.ID).Count(&dirCount).Error; err != nil {
		return err
	}
	if dirCount > 0 {
		return fmt.Errorf(
			"%w: SIPTrunk '%s' is referenced by %d Directory record(s)",
			shared.ErrCustomForeignKeyViolation,
			st.TrunkName,
			dirCount,
		)
	}
	return nil
}

// validateSubClient checks that the referenced subclient actually exists.
// It queries the database for a SubClient record with the given ID.
// If the record does not exist, it returns an error.
// Parameters: tx (gorm.DB) - The database transaction
// Returns: error - An error if the validation fails
// This function is called in BeforeCreate and BeforeUpdate hooks
func (st *SIPTrunk) validateSubClient(tx *gorm.DB) error {
	var sc SubClient
	err := tx.Model(&SubClient{}).
		Take(&sc, "id = ?", st.SubClientID).
		Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf(shared.HookErrorPrefix+"subclient_id: subclient with ID '%s' does not exist", st.SubClientID)
		}
		return fmt.Errorf(shared.HookErrorPrefix + "db error validating subclient record")
	}
	return nil
}
