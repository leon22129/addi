package CONFIG

import (
	"Translator/XSERVICE"
	shared "Translator/XSERVICE/SHARED"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

type XEngine struct {
	XSERVICE.Model `json:"-" gorm:"-"`
	ID             string `json:"id"              gorm:"column:id;type:char(36);primaryKey"`
	EngineName     string `json:"engine_name"     gorm:"column:engine_name;type:varchar(64);not null;uniqueIndex:udx_engine_name"`
	VendorId       string `json:"vendor_id"       gorm:"column:vendor_id;type:char(36);not null;uniqueIndex:udx_vendor_dialects"`
	Product        string `json:"product"         gorm:"column:product;type:char(255);not null"`
	VendorAccount  string `json:"vendor_account"  gorm:"column:vendor_account;type:char(255);not null"`
	SourceDialect  string `json:"source_dialect"  gorm:"column:source_dialect;type:char(36);not null;uniqueIndex:udx_vendor_dialects"`
	TargetDialect  string `json:"target_dialect"  gorm:"column:target_dialect;type:char(36);not null;uniqueIndex:udx_vendor_dialects"`
	SourceOverride string `json:"source_override" gorm:"column:source_override;type:varchar(255)"`
	TargetOverride string `json:"target_override" gorm:"column:target_override;type:varchar(255)"`
	VendorModel    string `json:"ml_model"        gorm:"column:ml_model;type:varchar(255);not null"`

	UpdatedBy string                `json:"updated_by" gorm:"column:updated_by;type:varchar(255);not null;default:system"`
	CreatedAt time.Time             `json:"created_at" gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt time.Time             `json:"updated_at" gorm:"column:updated_at;type:datetime(3);not null"`
	DeletedAt soft_delete.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;softDelete:milli;not null;index;uniqueIndex:udx_engine_name;uniqueIndex:udx_vendor_dialects"`
}

// TableName specifies the database table name for the XEngine model
// It returns the string "translation_engine" as the table name
func (te *XEngine) TableName() string {
	return "translation_engine"
}

// GetID retrieves the UUID of the XEngine record.
// Returns:string: UUID of the XEngine record
func (te *XEngine) GetID() string {
	return te.ID
}

// SetID sets the UUID for the XEngine record
// - Validates that the provided string is a valid UUID
// Parameters:- id (string): The UUID to set for the XEngine record
func (te *XEngine) SetID(id string) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		log.Err(err).Msg("Failed to parse UUID")
		return
	}
	te.ID = parsed.String()
}

// BeforeCreate is a GORM hook triggered before inserting a new Translation Engine record
// Automatically generates a new UUID for ID column
// Parameters:- tx (*gorm.DB): The database transaction
// Returns an error if UUID generation or assignment fails; otherwise, nil
func (te *XEngine) BeforeCreate(tx *gorm.DB) error {
	if te.ID == "" {
		te.ID = uuid.New().String()
	}
	te.SourceDialect = strings.ToUpper(te.SourceDialect)
	te.TargetDialect = strings.ToUpper(te.TargetDialect)
	if err := te.validateVendor(tx); err != nil {
		return err
	}
	if err := te.validateDialects(tx); err != nil {
		return err
	}
	return nil
}

// BeforeUpdate is a GORM hook triggered before updating a Translation Engine record
// Ensures uniqueness and dialect integrity remain valid
// Parameters:- tx (*gorm.DB): The database transaction
// Returns an error if any validation fails; otherwise, nil
func (te *XEngine) BeforeUpdate(tx *gorm.DB) error {
	te.SourceDialect = strings.ToUpper(te.SourceDialect)
	te.TargetDialect = strings.ToUpper(te.TargetDialect)
	if err := te.validateVendor(tx); err != nil {
		return err
	}
	if err := te.validateDialects(tx); err != nil {
		return err
	}
	return nil
}

// BeforeDelete is a GORM hook triggered before deleting a Translation Engine record
// It checks if the Translation Engine is referenced by any TranslationMap records.. If it is referenced, it returns an error to prevent deletion
// Parameters:- tx (*gorm.DB): The database transaction
// Returns an error if the Translation Engine is referenced; otherwise, nil
func (te *XEngine) BeforeDelete(tx *gorm.DB) error {
	var mapCount int64
	if err := tx.Model(&TranslationMap{}).Where("profile = ?", te.ID).Count(&mapCount).Error; err != nil {
		return err
	}
	if mapCount > 0 {
		return fmt.Errorf(
			"%w: Translation Engine '%s' is referenced by %d TranslationMap(s)",
			shared.ErrCustomForeignKeyViolation,
			te.EngineName,
			mapCount,
		)
	}
	return nil
}

// validateVendor checks if VendorId exists in the database
// This function is used in BeforeCreate and BeforeUpdate hooks
// to ensure that the vendor associated with the translation engine exists!
// Parameters:- tx (*gorm.DB): The database transaction
// Returns an error if the VendorId does not exist; otherwise, nil
func (te *XEngine) validateVendor(tx *gorm.DB) (err error) {
	var exists Vendor
	result := tx.
		Model(Vendor{}).
		Take(&exists, "id = ?", te.VendorId)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%svendor_id: vendor with Id '%s' does not exist", shared.HookErrorPrefix, te.VendorId)
		}
		return fmt.Errorf(shared.HookErrorPrefix + "db error validating vendor record")
	}

	return nil
}

// validateDialects checks if the source and target dialects exist in the database
// This function is used in BeforeCreate and BeforeUpdate hooks
// to ensure that the dialects associated with the translation engine exist
// Parameters:- tx (*gorm.DB): The database transaction
// Returns an error if the dialects do not exist; otherwise, nil
func (te *XEngine) validateDialects(tx *gorm.DB) error {
	// Checking if the source and target dialects are the same here..
	if te.SourceDialect == te.TargetDialect {
		return fmt.Errorf("%ssource_dialect/target_dialect: Source dialect and target dialect cannot be the same", shared.HookErrorPrefix)
	}
	// Checking here incase.. if both teh source and target dialects exist in the database
	var missing []string
	for _, id := range []string{te.SourceDialect, te.TargetDialect} {
		var d Dialect
		if err := tx.Select("id").Take(&d, "id = ?", id).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			missing = append(missing, id)
		} else if err != nil {
			return fmt.Errorf("%sdb error validating dialect record", shared.HookErrorPrefix)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%sdialect_id: dialect(s) not found: %s",
			shared.HookErrorPrefix, strings.Join(missing, ", "))
	}
	return nil
}
