package CONFIG

import (
	"Translator/XSERVICE"
	shared "Translator/XSERVICE/SHARED"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

type Client struct {
	XSERVICE.Model `json:"-" gorm:"-"`
	ID             string `json:"id"          gorm:"column:id;type:char(36);primaryKey;not null"`
	ClientName     string `json:"client_name" gorm:"column:client_name;type:varchar(100);not null;uniqueIndex:udx_client_name"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_client_name"`
}

// TableName returns the name of the entity
func (u *Client) TableName() string {
	return "client"
}

// GetID retrieves the UUID of the Client record.
// Returns:string: UUID of the Client record
func (u *Client) GetID() string {
	return u.ID
}

// SetID sets the UUID for the Client record
// - Validates that the provided string is a valid UUID
// Parameters:- id (string): The UUID to set for the Client record
func (u *Client) SetID(id string) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		log.Error().Err(err).Msg("failed to parse UUID")
		return
	}
	u.ID = parsed.String()
}

// BeforeCreate is a GORM hook triggered before inserting a new Client record
// Automatically generates a new UUID for ID column
// Parameters:- tx (*gorm.DB): The database transaction
// Returns an error if UUID generation or assignment fails; otherwise, nil
func (u *Client) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
}

// BeforeDelete is a GORM hook triggered before deleting a Client record
// It checks if the Client is referenced by any SubClient and prevents deletion if the Client is referenced by any SubClient
// Parameters:- tx (*gorm.DB): The database transaction
// Returns an error if the Client cannot be deleted; otherwise, nil
func (u *Client) BeforeDelete(tx *gorm.DB) error {
	var subClientCount int64
	if err := tx.Model(&SubClient{}).Where("master_key = ?", u.ID).Count(&subClientCount).Error; err != nil {
		return err
	}
	if subClientCount > 0 {
		return fmt.Errorf(
			"%w: Client '%s' is referenced by %d SubClient(s)",
			shared.ErrCustomForeignKeyViolation,
			u.ClientName,
			subClientCount,
		)
	}
	return nil
}
