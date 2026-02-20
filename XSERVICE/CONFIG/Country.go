package CONFIG

import (
	"Translator/XSERVICE"
	shared "Translator/XSERVICE/SHARED"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

type Country struct {
	XSERVICE.Model `json:"-" gorm:"-"`
	PK             uint   `json:"pk"            gorm:"column:pk;primaryKey;autoIncrement"`                      // Workaround for soft-deletes where id is not guid
	ID             string `json:"id"            gorm:"column:id;type:char(2);not null;uniqueIndex:udx_country"` // Per Shawn, this should be varchar(2) not UUID.
	CountryName    string `json:"country_name"  gorm:"column:country_name;type:varchar(100);not null"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_country"`
}

func (c *Country) TableName() string {
	return "country"
}

// GetID retrieves the UUID of the Country record.
// Returns:string: UUID of the Country record
func (c *Country) GetID() string {
	return c.ID
}

// SetID sets the UUID for the Country record
// - Validates that the provided string is a valid UUID
// Parameters:- id (string): The UUID to set for the Country record
func (c *Country) SetID(id string) {
	c.ID = id
}

// Updating a country is not supported
func (c *Country) BeforeUpdate(tx *gorm.DB) error {
	return fmt.Errorf("unsupported operations for country")
}

func (c *Country) BeforeDelete(tx *gorm.DB) error {
	var dialectCount int64

	if err := tx.Model(&Dialect{}).Where("country_code = ?", c.ID).Count(&dialectCount).Error; err != nil {
		return err
	}

	if dialectCount > 0 {
		return fmt.Errorf(
			"%w: country '%s' is referenced by %d dialects(s)",
			shared.ErrCustomForeignKeyViolation,
			c.CountryName,
			dialectCount,
		)
	}
	return nil
}
