package DB

import (
	"Translator/XSERVICE/CONFIG"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func GetDBConnection(config *CONFIG.AppConfig) (*gorm.DB, error) {
	// Construct the DSN (Data Source Name) string based on the database type.
	// Example for MySQL:  username:password@tcp(host:port)/database_name?charset=utf8mb4&parseTime=True&loc=Local
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=UTC",
		config.DBUser,
		config.DBPass,
		config.DBIP,
		config.DBPort,
		config.DBSchema,
	)

	// Connect to the database using gorm.Open with the chosen driver.
	// Example for MySQL: mysql.Open
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{}) //&gorm.Config{} is important
	//adding a logger statment here..
	//db = db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Info)})

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Optional: Perform database migrations or other initialization here if needed.
	// Example: db.AutoMigrate(&YourModel{})

	return db, nil
}

func DBMIgrate(db DBInterface) {
	db.AutoMigrate(&CONFIG.Vendor{})
	db.AutoMigrate(&CONFIG.Dialect{})
	db.AutoMigrate(&CONFIG.ASRProfile{})
	db.AutoMigrate(&CONFIG.LanguageMap{})
	db.AutoMigrate(&CONFIG.TTSProfile{})
	db.AutoMigrate(&CONFIG.XEngine{})
	db.AutoMigrate(&CONFIG.SIPTrunk{})
	db.AutoMigrate(&CONFIG.SubClient{})
	db.AutoMigrate(&CONFIG.Client{})
	db.AutoMigrate(&CONFIG.Country{})
	db.AutoMigrate(&CONFIG.Directory{})
	db.AutoMigrate(&CONFIG.TranscriptionProfile{})
	db.AutoMigrate(&CONFIG.VendorModel{})
	db.AutoMigrate(&CONFIG.AdminLogs{})
	db.AutoMigrate(&CONFIG.RefreshRequest{})
	db.AutoMigrate(&CONFIG.MessageProcessingLog{})
	MigrateModel(db.(*gorm.DB), &CONFIG.AllCountries{}, SeedAllCountries)
	MigrateModel(db.(*gorm.DB), &CONFIG.TranslationMap{}, TranslationMapMigrationWithRollback)
}

func DBLoad_ASREngines(db DBInterface) {
	var list []CONFIG.ASRProfile
	db.Find(&list)

	for _, item := range list {
		CONFIG.PtrTables.ASRProfiles[item.ID] = &item

		// Workaround to replace to the actual VendorName
		if vendor, exists := CONFIG.PtrTables.Vendors[item.VendorID]; exists {
			item.VendorID = vendor.VendorName
		} else {
			item.VendorID = "UNKNOWN"
		}
	}
}

func DBLoad_Vendors(db DBInterface) {
	var list []CONFIG.Vendor
	db.Find(&list)

	for _, item := range list {
		CONFIG.PtrTables.Vendors[item.ID] = &item
	}

}

func DBLoad_VendorModels(db DBInterface) {
	var list []CONFIG.VendorModel
	db.Find(&list)

	for _, item := range list {
		CONFIG.PtrTables.VendorModels[item.ID] = &item
	}

}

func DBLoad_LanguageMaps(db DBInterface) {
	var list []CONFIG.LanguageMap
	db.Find(&list)

	for _, item := range list {
		CONFIG.PtrTables.LanguageMaps[item.ID] = &item
	}
}

func DBLoad_TranslationMaps(db DBInterface) {
	var list []CONFIG.TranslationMap
	db.Find(&list)

	for _, item := range list {
		CONFIG.PtrTables.TranslationMaps[item.MapIndex] = &item
	}
}

func DBLoad_TTSEngines(db DBInterface) {
	var list []CONFIG.TTSProfile
	db.Find(&list)

	for _, item := range list {
		CONFIG.PtrTables.TTSProfiles[item.Id] = &item

		// Workaround to replace to the actual VendorName
		if vendor, exists := CONFIG.PtrTables.Vendors[item.VendorId]; exists {
			item.VendorId = vendor.VendorName
		} else {
			item.VendorId = "UNKNOWN"
		}

	}
}

func DBLoad_XEngines(db DBInterface) {
	var list []CONFIG.XEngine
	db.Find(&list)

	for _, item := range list {
		CONFIG.PtrTables.TranslateProfiles[item.ID] = &item

		googleAccount := os.Getenv("GCP_PROJECT_ID")
		if googleAccount == "" {
			log.Warn().Msg("GCP_PROJECT_ID environment variable is not set")
		}

		deepLAccount := os.Getenv("DEEPL_ACCOUNT_KEY")
		if deepLAccount == "" {
			log.Warn().Msg("DEEPL_ACCOUNT_KEY environment variable is not set")
		}

		modernmtAccount := os.Getenv("MODERNMT_API_KEY")
		if modernmtAccount == "" {
			log.Warn().Msg("MODERNMT_API_KEY environment variable is not set")
		}

		awsAccessKeyID := os.Getenv("AWS_ACCESS_KEY_ID")
		awsSecretAccessKey := os.Getenv("AWS_SECRET_ACCESS_KEY")
		if awsAccessKeyID == "" || awsSecretAccessKey == "" {
			log.Warn().Msg("AWS_ACCESS_KEY_ID or AWS_SECRET_ACCESS_KEY environment variable is not set")
		}
		awsAccount := awsAccessKeyID + ":" + awsSecretAccessKey

		// Workaround to replace to the actual VendorName
		if vendor, exists := CONFIG.PtrTables.Vendors[item.VendorId]; exists {
			item.VendorId = vendor.VendorName
			switch strings.ToLower(item.VendorId) {
			case "google":
				item.VendorAccount = googleAccount
			case "deepl":
				item.VendorAccount = deepLAccount
			case "aws":
				item.VendorAccount = awsAccount
			case "modernmt":
				item.VendorAccount = modernmtAccount
			default:
				item.VendorAccount = "UNKNOWN"
			}
		} else {
			item.VendorId = "UNKNOWN"
		}
	}
}

func DBLoad_SIPTrunks(db DBInterface) {
	var list []CONFIG.SIPTrunk
	db.Find(&list)

	for _, item := range list {
		CONFIG.PtrTables.SIPTrunks[item.ID] = &item
	}
}

func DBLoad_SubClients(db DBInterface) {
	var list []CONFIG.SubClient
	db.Find(&list)

	for _, item := range list {
		CONFIG.PtrTables.SubClients[item.ID] = &item
	}
}

func DBLoad_Clients(db DBInterface) {
	var list []CONFIG.Client
	db.Find(&list)

	for _, item := range list {
		CONFIG.PtrTables.Clients[item.ID] = &item
	}
}

func DBLoad_Countrys(db DBInterface) {
	var list []CONFIG.Country
	db.Find(&list)

	for _, item := range list {
		CONFIG.PtrTables.Countries[item.ID] = &item
	}
}

func DBLoad_Dialects(db DBInterface) {
	var list []CONFIG.Dialect
	db.Find(&list)

	for _, item := range list {
		CONFIG.PtrTables.Dialects[item.ID] = &item
	}
}

func DBLoad_Directorys(db DBInterface) {
	var list []CONFIG.Directory
	db.Find(&list)

	for _, item := range list {
		// Create DirectoryMap for this SubClient if it doesn't exist
		if CONFIG.PtrTables.ClientTelMapping[item.SubClientId] == nil {
			clientmap := &CONFIG.DirectoryMap{}
			clientmap.TelNumbers = make(map[string]*CONFIG.Directory)
			CONFIG.PtrTables.ClientTelMapping[item.SubClientId] = clientmap
		}
		// Add directory using Directory.PhoneNumber as key
		CONFIG.PtrTables.ClientTelMapping[item.SubClientId].TelNumbers[item.PhoneNumber] = &item
	}
}

func DBLoad_TranscriptionEngines(db DBInterface) {
	var list []CONFIG.TranscriptionProfile
	db.Find(&list)

	for _, item := range list {
		CONFIG.PtrTables.TranscriptionProfiles[item.ID] = &item
	}
}

// MigrateModel performs AutoMigrate and runs data migration incase iif necessary
// Parameters:
//   - db: *gorm.DB - the database connection, used to do the migration
//   - model: interface{} - the model will be migrated if the "AutoMigrate" is run on any model
//   - dataMigrationFunc: func(*gorm.DB) error - this will do the additional data migration after AutoMigrate is completed
//
// Returns:
//   - error - returns an error if AutoMigrate or the data migration function fails, or nil if successful
func MigrateModel(db *gorm.DB, model interface{}, dataMigrationFunc func(*gorm.DB) error) error {
	// This will be an attempt to auto-migration with up to 3 tries
	if err := migrateWithRetry(db, model, 3, 2*time.Second); err != nil {
		return fmt.Errorf("autoMigrate error after retries for model %T: %w", model, err)
	}

	// in case if there is a dataMigrationFunc sucg as like for 'Country'), this will run
	if dataMigrationFunc != nil {
		if err := dataMigrationFunc(db); err != nil {
			return fmt.Errorf("data migration failed for model %T: %w", model, err)
		}
	}
	return nil
}

// migrateWithRetry attempts AutoMigrate on a given model, up to >>attempts times!
// I have added sleeping so that the system can delay in between attempts..
// Parameters:
//   - db: *gorm.DB - the database connection used for the migration.
//   - model: interface{} - the model to be migrated
//   - attempts: int - the maximum number of retry attempts.
//   - delay: time.Duration - time to wait between the retry attempts
//
// Returns: returns an error if AutoMigrate is failing.. after all retry attempts. or else it should returns nil
func migrateWithRetry(db *gorm.DB, model interface{}, attempts int, delay time.Duration) error {
	var err error
	for i := 0; i < attempts; i++ {
		err = db.AutoMigrate(model)
		if err == nil {
			log.Info().Msgf("AutoMigrate success for model %T on attempt %d", model, i+1)
			return nil
		}
		log.Info().Msgf("AutoMigrate attempt %d failed for model %T: %v. Retrying in %v...", i+1, model, err, delay)
		time.Sleep(delay)
	}
	return fmt.Errorf("autoMigrate failed after %d attempts: %w", attempts, err)
}

// MigrateCountryData runs a custom update on the existing rows
// MigrateCountryData runs a custom update on the existing rows in the "country" table.
// For older records where the 'country_code' column is empty or NULL, it sets the country_code
// to the first 2 characters of the country_name, converted to uppercase.
// Parameter: db: *gorm.DB - for the DB connection used to execute the custom SQL commands
// Returns: returns an error if the custom update query fails, or else it will return nil
func MigrateCountryData(db *gorm.DB) error {
	// For older records if the column had no 'country_code', below code will set code to the first 2 letters of the 'country_name'
	return db.Exec(`
        UPDATE country
        SET country_code = UPPER(SUBSTRING(country_name, 1, 2))
        WHERE country_code = '' OR country_code IS NULL
    `).Error
}
