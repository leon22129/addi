package DB

import (
	"Translator/XSERVICE/CONFIG"
	"fmt"

	"gorm.io/gorm"
)

// TranslationMapMigrationWithRollback performs the translation map migration
// and handles the rollback if the migration fails.
//
// Parameters:
//   - tx: *gorm.DB - The database connection used to perform the migration and rollback operations.
//
// Returns:
//   - error: Returns an error if the migration fails and the rollback also fails. If successful, it returns nil.
func TranslationMapMigrationWithRollback(tx *gorm.DB) error {
	var err error
	if err = dropIndexIfExists(tx, "udx_translation_map_name", "translation_map"); err != nil {
		return err
	}

	if err = dropIndexIfExists(tx, "udx_translation_map_index", "translation_map"); err != nil {
		return err
	}

	var backupData []*CONFIG.TranslationMap
	if backupData, err = BackupTranslationMaps(tx); err != nil {
		return fmt.Errorf("failed to backup translation maps: %v", err)
	}

	if err = MigrateSubclientID(tx); err != nil {
		if rollbackErr := RollbackMigration(tx, backupData); rollbackErr != nil {
			return fmt.Errorf("migration failed and rollback failed: %v", rollbackErr)
		}

		return fmt.Errorf("migration failed: %v", err)
	}

	return nil
}

// BackupTranslationMaps creates a backup of all translation map records.
//
// Parameters:
//   - tx: *gorm.DB - The database connection used to query the `translation_map` table.
//
// Returns:
//   - []*CONFIG.TranslationMap: A slice containing the backup data of all translation maps.
//   - error: Returns an error if the backup fails, or nil if successful.
func BackupTranslationMaps(tx *gorm.DB) ([]*CONFIG.TranslationMap, error) {
	var maps []*CONFIG.TranslationMap
	if err := tx.Find(&maps).Error; err != nil {
		return nil, fmt.Errorf("failed to back up translation maps: %v", err)
	}

	return maps, nil
}

// RollbackMigration restores the translation map records to their original state using the backup data
// passed from BackupTranslationMaps.
//
// Parameters:
//   - tx: *gorm.DB - The database connection used to restore the records in the `translation_map` table.
//   - backupData: []*CONFIG.TranslationMap - The backup data used to restore the records to their original state.
//
// Returns:
//   - error: Returns an error if any rollback operation fails, or nil if successful.
func RollbackMigration(tx *gorm.DB, backupData []*CONFIG.TranslationMap) error {
	for _, record := range backupData {
		query := `
			UPDATE translation_map
			SET map_name = ?, map_index = ?, subclient_id = ?,source_language = ?, target_language = ?, profile = ?, skip_translation = ?, updated_by = ?,updated_at = ?, created_at = ?, deleted_at = ?
			WHERE id = ?
		`

		// Execute the raw SQL query to restore the record
		if err := tx.Exec(query, record.MapName, record.MapIndex, record.SubClientId, record.SourceLanguage, record.TargetLanguage, record.Profile, record.SkipTranslation, record.UpdatedBy, record.UpdatedAt, record.CreatedAt, record.DeletedAt, record.ID).Error; err != nil {
			return fmt.Errorf("failed to rollback translation map with ID %s: %v", record.ID, err)
		}
	}

	return nil
}

// MigrateSubclientID performs the migration of the subclient_id field in the translation_map table
// If no subclient exists, a default subclient_id is used. The map_index is also updated based on the new subclient_id.
//
// Parameters:
//   - tx: *gorm.DB - The database connection used to perform the migration on the `translation_map` table.
//
// Returns:
//   - error: Returns an error if the migration fails, or nil if successful.
func MigrateSubclientID(tx *gorm.DB) error {
	defaultSubclientID := ""
	subclient := &CONFIG.SubClient{}
	err := tx.Model(CONFIG.SubClient{}).First(subclient).Error
	if err != nil {
		return fmt.Errorf("error checking for subclient existence: %v", err)
	} else {
		defaultSubclientID = subclient.ID
	}

	updateQuery := `
		UPDATE translation_map
		SET 
			subclient_id = COALESCE(NULLIF(subclient_id, ''), ?),
			map_index = CONCAT('[', ?, ']-', map_index)
		WHERE subclient_id IS NULL OR subclient_id = '';
	`

	if err = tx.Exec(updateQuery, defaultSubclientID, defaultSubclientID).Error; err != nil {
		return fmt.Errorf("failed to update translation maps with subclient_id: %v", err)
	}

	return nil
}

// indexExists checks if a specific index exists on a given table in the database.
//
// Parameters:
//   - tx: *gorm.DB - The database connection used to query the information schema.
//   - indexName: string - The name of the index to check.
//   - tableName: string - The name of the table where the index should exist.
//
// Returns:
//   - bool: Returns `true` if the index exists, otherwise `false`.
//   - error: Returns an error if the query to check the index fails, or nil if successful.
func indexExists(tx *gorm.DB, indexName, tableName string) (bool, error) {
	var count int
	query := `
        SELECT COUNT(*) 
        FROM information_schema.statistics 
        WHERE table_schema = DATABASE() 
        AND table_name = ? 
        AND index_name = ?`

	// Check if the index exists
	err := tx.Raw(query, tableName, indexName).Scan(&count).Error
	if err != nil {
		// return false, fmt.Errorf("failed to check index existence: %v", err)
		return false, err
	}
	return count > 0, nil
}

// dropIndexIfExists attempts to drop an index from a table if it exists.
//
// Parameters:
//   - tx: *gorm.DB - The database connection used to check and drop the index.
//   - indexName: string - The name of the index to drop.
//   - tableName: string - The name of the table from which the index will be dropped.
//
// Returns:
//   - error: Returns an error if there is an issue with checking or dropping the index, or nil if successful.
func dropIndexIfExists(tx *gorm.DB, indexName, tableName string) error {
	var isIdxExists bool
	var err error
	if isIdxExists, err = indexExists(tx, indexName, tableName); err != nil {
		return fmt.Errorf("migration failed: %v", err)
	}

	if isIdxExists {
		if err = tx.Exec(fmt.Sprintf("DROP INDEX %s ON %s;", indexName, tableName)).Error; err != nil {
			return fmt.Errorf("failed to drop index %s on table %s: %v", indexName, tableName, err)
		}
	}
	return nil
}
