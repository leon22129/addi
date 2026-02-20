package CONFIG

import (
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

// AllCountries represents a country in the world with standard ISO codes
type AllCountries struct {
	ID                string                `gorm:"type:char(36);primaryKey" json:"id" validate:"required,uuid"`
	CountryName       string                `gorm:"type:varchar(100);not null" json:"country_name" validate:"required,max=100"`
	CountryCodeAlpha2 string                `gorm:"type:char(2);not null;index;uniqueIndex:idx_alpha" json:"country_code_alpha2" validate:"required,iso3166_1_alpha2"`
	CountryCodeAlpha3 string                `gorm:"type:char(3);not null;index;uniqueIndex:idx_alpha" json:"country_code_alpha3" validate:"required,iso3166_1_alpha3"`
	CreatedAt         time.Time             `gorm:"type:datetime(3)" json:"created_at"`
	UpdatedAt         time.Time             `gorm:"type:datetime(3)" json:"updated_at"`
	UpdatedBy         string                `gorm:"type:varchar(191);default:'system'" json:"updated_by,omitempty"`
	DeletedAt         soft_delete.DeletedAt `gorm:"column:deleted_at;softDelete:milli;index;uniqueIndex:idx_alpha"`
}

// Before Create is a GORM hook triggered before inserting a new AllCountries record
// It ensures that the ID is assigned a valid UUID if not already set.
//
// Parameters:
//   - tx: *gorm.DB - the database transaction context for this operation
//
// Returns:
//   - error - returns an error if UUID generation is failing..
func (u *AllCountries) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
}

// SET ID sets the ID of the AllCountries instance
// This function parses the provided ID string into a UUID format.
// If parsing fails, it logs an error message and does not set the ID.
// Parameters:
//   - id: string - the ID to set
//
// Returns:
//   - an error if parsing the ID fails
func (c *AllCountries) SetID(id string) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		log.Err(err).Msg("Failed to parse UUID")
		return
	}
	c.ID = parsed.String()
}

// TableName specifies the database table name for the AllCountries model.
// It returns the string "all_countries" as the table name.
func (AllCountries) TableName() string {
	return "all_countries"
}

// GetID returns the ID of the AllCountries instance
// Returns:
//   - string - the ID of the AllCountries instance
func (c *AllCountries) GetID() string {
	return c.ID
}
