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

type SubClient struct {
	XSERVICE.Model `json:"-" gorm:"-"`
	ID             string `json:"id"              gorm:"column:id;type:char(36);primaryKey"`
	SubClientName  string `json:"subclient_name"  gorm:"column:subclient_name;type:varchar(100);not null;uniqueIndex:udx_subclient_name_master_key"`
	MasterKey      string `json:"master_key"      gorm:"column:master_key;type:char(36);not null;index;uniqueIndex:udx_subclient_name_master_key"`
	LOB            string `json:"lob"             gorm:"column:lob;type:varchar(100);not null"`
	Bucket         string `json:"bucket"          gorm:"column:bucket;type:varchar(255);not null"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_subclient_name_master_key"`
}

// TableName returns the name of the entity
func (sc *SubClient) TableName() string {
	return "subclient"
}

// GetID retrieves the UUID of the SubClient record.
// Returns:string: UUID of the SubClient record
func (sc *SubClient) GetID() string {
	return sc.ID
}

// SetID sets the UUID for the SubClient record
// - Validates that the provided string is a valid UUID
// Parameters:- id (string): The UUID to set for the SubClient record
func (sc *SubClient) SetID(id string) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		log.Error().Err(err).Msg("failed to parse UUID")
		return
	}
	sc.ID = parsed.String()
}

// BeforeCreate is a GORM hook triggered before inserting a new SubClient record
// It performs the following actions:
//    1. Automatically generates a new UUID for ID column
//    2. Validates that MasterKey exists using the validateClient method.
//
// Parameters:
//     tx (*gorm.DB): The database transaction
//
// Returns:
//    An error if the validation fails; otherwise, returns nil
func (sc *SubClient) BeforeCreate(tx *gorm.DB) error {
	if sc.ID == "" {
		sc.ID = uuid.New().String()
	}

	if err := sc.validateClient(tx); err != nil {
		return err
	}
	return nil
}

// BeforeUpdate is a GORM hook that is triggered before an existing SubClient record is updated.
// It performs following validation:
//   - If the MasterKey field is not empty, it Validates that MasterKey exists using the validateClient method.
//
// Parameters:
//    tx (*gorm.DB): The database transaction
//
// Returns:
//   An error if the validation fails; otherwise, returns nil

func (sc *SubClient) BeforeUpdate(tx *gorm.DB) (err error) {
	if err := sc.validateClient(tx); err != nil {
		return err
	}
	return nil
}

// validateClient checks if a client with the given MasterKey exists in the database.
// It returns an error if the client does not exist or if there is a database error.
//
// Parameters:
//    tx *gorm.DB - The database transaction object.
//
// Returns:
//    err error - An error object if the client does not exist or if there is a database error, otherwise nil.
func (sc *SubClient) validateClient(tx *gorm.DB) (err error) {
	var exists Client

	result := tx.
		Model(Client{}).
		Where("id = ?", sc.MasterKey).
		Take(&exists)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%s master_key: client with ID '%s' does not exist", shared.HookErrorPrefix, sc.MasterKey)
		}

		return fmt.Errorf(shared.HookErrorPrefix + "db error validating client record")
	}

	return nil
}

// BeforeDelete is a GORM hook that is triggered before an existing SubClient record is deleted.
// It prevents deletion of the SubClient record if it is referenced by SIPTrunk, LanguageMap, or Directory(Telephony on UI).
// It performs a cascading delete of TranslationMap records that reference the SubClient before the SubClient record is deleted.
// Parameters:tx (*gorm.DB): The database transaction
// Returns:An error if the SubClient record is referenced by other records; otherwise, returns nil
func (sc *SubClient) BeforeDelete(tx *gorm.DB) error {
	var sipTrunkCount, langMapCount, dirCount int64
	if err := tx.Model(&SIPTrunk{}).Where("subclient_id = ?", sc.ID).Count(&sipTrunkCount).Error; err != nil {
		return err
	}
	if err := tx.Model(&LanguageMap{}).Where("subclient_id = ?", sc.ID).Count(&langMapCount).Error; err != nil {
		return err
	}
	if err := tx.Model(&Directory{}).Where("subclient_id = ?", sc.ID).Count(&dirCount).Error; err != nil {
		return err
	}
	if sipTrunkCount > 0 || langMapCount > 0 || dirCount > 0 {
		return fmt.Errorf(
			"%w: subclient '%s' is referenced by %d SIPTrunk(s), %d LanguageMap(s), %d Directory record(s)",
			shared.ErrCustomForeignKeyViolation,
			sc.SubClientName,
			sipTrunkCount,
			langMapCount,
			dirCount,
		)
	}

	if err := tx.Where("subclient_id = ?", sc.ID).Delete(&TranslationMap{}).Error; err != nil {
		return fmt.Errorf("failed to delete TranslationMap records: %v", err)
	}

	return nil
}
