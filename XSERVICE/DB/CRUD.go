package DB

import (
	"Translator/XSERVICE"
	"Translator/XSERVICE/CONFIG"
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

type DB struct {
	db *gorm.DB
}

type DBInterface interface {
	Create(value interface{}) *gorm.DB
	Find(dest interface{}, conds ...interface{}) *gorm.DB
	Delete(value interface{}, conds ...interface{}) *gorm.DB
	Save(value interface{}) *gorm.DB
	AutoMigrate(values ...interface{}) error
	Model(value interface{}) *gorm.DB
	Table(TableName string, value ...interface{}) *gorm.DB
}

func NewDB(db *gorm.DB) *DB {
	return &DB{
		db: db,
	}
}

func GetDB(db DBInterface) *gorm.DB {
	return db.(*gorm.DB)
}

// Generic CRUD functions:

func Create[T XSERVICE.Model](db DBInterface, model T) error {
	return db.Table(model.TableName()).Create(model).Error
}

func Get[T XSERVICE.Model](db DBInterface, id string, model T) error {
	return db.Table(model.TableName()).First(model, id).Error
}

func Update[T XSERVICE.Model](db DBInterface, model T) error {
	return db.Table(model.TableName()).Save(model).Error
}

func Upsert[T XSERVICE.Model](db DBInterface, model T) error {
	count := db.Table(model.TableName()).Save(model).RowsAffected
	if count == 0 {
		return db.Table(model.TableName()).Create(model).Error
	} else {
		return nil
	}
}

func Delete[T XSERVICE.Model](db DBInterface, id string, model T) error {
	// Important: Zero out the model's Id for GORM to correctly identify the record to delete
	model.SetID(id)
	return db.Table(model.TableName()).Delete(model).Error
}

func List[T XSERVICE.Model](db DBInterface, models []T) error { // Use a slice pointer
	return db.Table((models)[0].TableName()).Find(models).Error // Get table name from first element
}

// GetByField retrieves a single record from the database by matching a specified field with a provided value
// This function can be used generically across various models implementing the XSERVICE.Model interface
//
// Parameters:
//   - db: *gorm.DB - The active database connection.
//   - field: string - The database field name to filter by.
//   - value: interface{} - The value to match in the specified field.
//   - model: T - An instance of the model struct where the result will be stored.
//
// Returns:an error if the retrieval fails or no matching record is found or else it should be nil
func GetByField[T XSERVICE.Model](db DBInterface, field string, value interface{}, model T) error {
	if db == nil {
		return fmt.Errorf("database connection is nil")
	}

	query := fmt.Sprintf("%s = ?", field)

	return db.Table(model.TableName()).Where(query, value).Take(model).Error
}

// CreateRecord inserts a new record into the database.
//
// Parameters:
//   - db: DBInterface - The database interface to interact with the database.
//   - model: T - The model instance to be inserted into the database.
//
// Returns:
//   - error: An error object if the creation fails, or nil if successful.
func CreateRecord[T XSERVICE.Model](ctx context.Context, db DBInterface, model T) error {
	tx := db.Model(model)

	var err error
	defer func() {
		CONFIG.CreateAdminLog(ctx, GetDB(db), model, CONFIG.AdminActionTypeCreate, err)
	}()

	err = tx.Create(&model).Error
	return err
}

// GetRecordById retrieves a single record from the database by its Id.
//
// Parameters:
//   - db: DBInterface - The database interface to interact with the database.
//   - id: string - The Id of the record to retrieve.
//
// Returns:
//   - T: The retrieved model instance.
//   - error: An error object if the retrieval fails, or nil if successful.
func GetRecordById[T XSERVICE.Model](ctx context.Context, db DBInterface, id string) (T, error) {
	var model T

	tx := db.Model(model)

	if err := tx.Take(&model, "id = ?", id).Error; err != nil {
		return model, err
	}

	return model, nil
}

// GetCustomRecords retrieves a filtered, ordered, and paginated list of records from the database
// with support for joins and custom column selection.
//
// Parameters:
//   - ctx: context.Context - The context for the database operation, used for cancellation and timeouts.
//   - db: DBInterface - The database interface to interact with the database.
//   - filters: []map[string]any - A slice of filter conditions, where each map represents a "WHERE" clause.
//     Each map key is a condition string (e.g., "field = ?" or "field IN (?)"), and the value is the argument(s) for the condition.
//   - order: string - The ordering clause (e.g., "field ASC" or "field DESC"). Pass an empty string for no ordering.
//   - limit: int64 - The maximum number of records to retrieve. Pass 0 for no limit.
//   - offset: int64 - The number of records to skip before starting to return results. Pass 0 for no offset.
//   - joins: []string - A slice of JOIN clauses to include related tables (e.g., "JOIN table2 ON table1.id = table2.foreign_id").
//   - columns: []string - A slice of additional column expressions to select beyond the base model fields
//     (e.g., "table2.name", "COUNT(*) as total"). The base model's columns are automatically included.
//
// Returns:
//   - []T: A slice of the retrieved records with any joined data populated in the struct fields.
//   - int64: The total count of records matching the filters (ignoring limit and offset, but including join conditions).
//   - error: An error object if any database operation fails, or nil if successful.
//
// Note: This function automatically applies soft delete conditions and other model scopes.
// The generic type T must implement XSERVICE.Model interface.
func GetCustomRecords[T XSERVICE.Model](
	ctx context.Context,
	db DBInterface,
	filters []map[string]any,
	order string,
	limit int64,
	offset int64,
	joins []string,
	columns []string) ([]T, int64, error) {
	// TODO: think about moving SearchParser to shared pkg and pass parser instead of: filters, order, limit, offset, joins & columns

	var model T
	var records []T

	tx := db.Model(&model)

	for _, filter := range filters {
		for where, args := range filter {
			tx = tx.Where(where, args)
		}
	}

	for _, join := range joins {
		tx.Joins(join)
	}

	var count int64
	if err := tx.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	tx.Select(strings.Join(columns, ","))

	if order != "" {
		tx = tx.Order(order)
	}

	if limit > 0 {
		tx = tx.Limit(int(limit))
	}

	if offset > 0 {
		tx = tx.Offset(int(offset))
	}

	if err := tx.Scan(&records).Error; err != nil {
		return nil, 0, err
	}

	return records, count, nil
}

// FilterList retrieves a filtered, ordered, and paginated list of records from the database.
//
// Parameters:
//   - db: DBInterface - The database interface to interact with the database.
//   - model: T - An instance of the model struct used to determine the table name.
//   - filters: []map[string]interface{} - A slice of filter conditions, where each map represents a "WHERE" clause.
//     Each map key is a condition (e.g., "field = ?"), and the value is the argument for the condition.
//   - order: string - The ordering clause (e.g., "field ASC" or "field DESC"). Pass an empty string for no ordering.
//   - limit: int64 - The maximum number of records to retrieve. Pass 0 for no limit.
//   - offset: int64 - The number of records to skip before starting to return results. Pass 0 for no offset.
//
// Returns:
//   - []T: A slice of the retrieved records.
//   - int64: The total count of records matching the filters (ignoring limit and offset).
//   - error: An error object if any database operation fails, or nil if successful.
func GetRecords[T XSERVICE.Model](ctx context.Context, db DBInterface, filters []map[string]interface{}, order string, limit int64, offset int64) ([]T, int64, error) {
	var model T
	var records []T

	tx := db.Model(model)

	for _, filter := range filters {
		for where, args := range filter {
			tx = tx.Where(where, args)
		}
	}

	var count int64
	if err := tx.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	if order != "" {
		tx = tx.Order(order)
	}

	if limit > 0 {
		tx = tx.Limit(int(limit))
	}

	if offset > 0 {
		tx = tx.Offset(int(offset))
	}

	if err := tx.Find(&records).Error; err != nil {
		return nil, 0, err
	}

	return records, count, nil
}

// DeleteRecord deletes a record from the database by its Id.
//
// Parameters:
//   - db: DBInterface - The database interface to interact with the database.
//   - id: string - The Id of the record to delete.
//
// Returns:
//   - error: An error object if the deletion fails, or nil if successful.
func DeleteRecord[T XSERVICE.Model](ctx context.Context, db DBInterface, id string) error {
	var model T

	var err error
	defer func() {
		CONFIG.CreateAdminLog(ctx, GetDB(db), model, CONFIG.AdminActionTypeDelete, err)
	}()

	tx := db.Model(model)

	if err = tx.Take(&model, "id = ?", id).Error; err != nil {
		return err
	}

	if err = tx.Delete(&model).Error; err != nil {
		return err
	}

	return nil
}

// UpdateRecord updates the record in the database.
//
// Parameters:
//   - db: DBInterface - The database interface to interact with the database.
//   - model: T - The model instance containing the updated values.
//
// Returns:
//   - T: The updated model instance.
//   - error: An error object if the update fails, or nil if successful.
func UpdateRecord[T XSERVICE.Model](ctx context.Context, db DBInterface, model T) (T, error) {
	var err error
	defer func() {
		CONFIG.CreateAdminLog(ctx, GetDB(db), model, CONFIG.AdminActionTypeUpdate, err)
	}()

	id := model.GetID()
	if id == "" {
		err = fmt.Errorf("id cannot be empty")
		return model, err
	}

	if err = db.Save(&model).Error; err != nil {
		return model, err
	}

	return model, nil
}
