package XServer

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gavv/httpexpect/v2"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	router "github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func GetSubClientMockGorm() (*gorm.DB, *validator.Validate, sqlmock.Sqlmock, error) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		return nil, nil, nil, err
	}

	dialector := mysql.New(mysql.Config{
		DSN:                       "sqlmock_db_0",
		DriverName:                "mysql",
		Conn:                      db,
		SkipInitializeWithVersion: true,
	})

	gdb, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, nil, nil, err
	}

	validate := validator.New(validator.WithRequiredStructEnabled())
	// Register custom validations
	if err := setupSubCLientCustomValidations(validate); err != nil {
		return nil, nil, nil, err
	}

	return gdb, validate, mock, nil
}

func setupSubCLientCustomValidations(validate *validator.Validate) error {
	// Register entity_valid_name validation
	err := validate.RegisterValidation("entity_valid_name", func(fl validator.FieldLevel) bool {
		value := strings.TrimSpace(fl.Field().String())
		return nameRegex.MatchString(value)
	})
	if err != nil {
		return fmt.Errorf("failed to register entity_valid_name validator: %w", err)
	}

	// Register max_trimmed validation
	err = validate.RegisterValidation("max_trimmed", func(fl validator.FieldLevel) bool {
		value := strings.TrimSpace(fl.Field().String())
		length := len(value)
		maxLength, err := strconv.Atoi(fl.Param())
		if err != nil {
			return false
		}
		return length <= maxLength
	})
	if err != nil {
		return fmt.Errorf("failed to register max_trim validator: %w", err)
	}

	// Register min_trimmed validation
	err = validate.RegisterValidation("min_trimmed", func(fl validator.FieldLevel) bool {
		value := strings.TrimSpace(fl.Field().String())
		length := len(value)
		minLength, err := strconv.Atoi(fl.Param())
		if err != nil {
			return false
		}
		return length >= minLength
	})
	if err != nil {
		return fmt.Errorf("failed to register min_trim validator: %w", err)
	}

	return nil
}

// TestRest_SubClient_Create tests the REST API endpoint for creating sub-clients.
// It verifies various scenarios including:
//   - Successful creation of a sub-client with valid data
//   - Validation of missing required fields (subclient_name)
//   - Validation of empty subclient name
//   - Validation of subclient name length exceeding maximum limit
//   - Handling of duplicate subclient name
//   - Handling of database connection errors
//
// The test uses SQL mock to simulate database interactions and httpexpect for HTTP assertions.
// For successful creation, it validates:
//   - HTTP 201 Created status
//   - Response contains expected subclient data
//   - Response has correct fields (id, name, client_id, lob)
//
// For error cases, it validates:
//   - Appropriate HTTP error status codes
//   - Error response structure and messages
//   - Validation error details when applicable
func TestRest_SubClient_Create(t *testing.T) {
	tests := []struct {
		name           string
		payload        map[string]interface{}
		setupMock      func(mock sqlmock.Sqlmock)
		expectedStatus int
		expectedResp   map[string]interface{}
	}{
		{
			name: "SubClient Create Success",
			payload: map[string]interface{}{
				"name":      "TestSubClient",
				"client_id": "702ebeff-3e75-40f8-ad8c-afcd55160000",
				"lob":       "insurance",
				"bucket":    "test-bucket",
			},
			setupMock: func(mock sqlmock.Sqlmock) {

				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `client` WHERE id = ? AND `client`.`deleted_at` = ? LIMIT ?")).
					WithArgs("702ebeff-3e75-40f8-ad8c-afcd55160000", 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{
						"id", "client_name", "created_at", "updated_at", "deleted_at",
					}).AddRow("702ebeff-3e75-40f8-ad8c-afcd55160000", "TestClient", time.Now(), time.Now(), 0))
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `subclient` (`id`,`subclient_name`,`master_key`,`lob`,`bucket`,`updated_by`,`created_at`,`updated_at`,`deleted_at`) VALUES (?,?,?,?,?,?,?,?,?)")).
					WithArgs(sqlmock.AnyArg(), "TestSubClient", "702ebeff-3e75-40f8-ad8c-afcd55160000", "insurance", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusCreated,
			expectedResp: map[string]interface{}{
				"name":      "TestSubClient",
				"client_id": "702ebeff-3e75-40f8-ad8c-afcd55160000",
				"lob":       "insurance",
				"bucket":    "test-bucket",
			},
		},
		{
			name: "Missing subclient_name",
			payload: map[string]interface{}{
				"name": "",
			},
			setupMock: func(mock sqlmock.Sqlmock) {
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "SubClientName",
						"message": "Key: 'SubClientCreateRequest.SubClientName' Error:Field validation for 'SubClientName' failed on the 'required' tag",
					},
					map[string]interface{}{
						"field":   "MasterKey",
						"message": "Key: 'SubClientCreateRequest.MasterKey' Error:Field validation for 'MasterKey' failed on the 'required' tag",
					},
					map[string]interface{}{
						"field":   "Bucket",
						"message": "Key: 'SubClientCreateRequest.Bucket' Error:Field validation for 'Bucket' failed on the 'min_trimmed' tag",
					},
				},
			},
		},
		{
			name:    "Empty subclient_name",
			payload: map[string]interface{}{},
			setupMock: func(mock sqlmock.Sqlmock) {
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error": "Validation Failed",
			},
		},
		{
			name: "subclient_name  exceeds max length 100",
			payload: map[string]interface{}{
				"name": strings.Repeat("a", 101)[:101], // Exceeds max length 100
			},
			setupMock: func(mock sqlmock.Sqlmock) {
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error": "Validation Failed",
			},
		},
		{
			name: "Duplicate subclient_name",
			payload: map[string]interface{}{
				"name":      "ExistingSubClient",
				"client_id": "702ebeff-3e75-40f8-ad8c-afcd55160000",
				"bucket":    "test-bucket",
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin().WillReturnError(fmt.Errorf("Error 1062: Duplicate entry 'ExistingSubClient' for key 'subclient_name'"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to create SubClient record",
				"details": []interface{}{},
			},
		},
		{
			name: "Database connection Error",
			payload: map[string]interface{}{
				"name":      "TestSubClient",
				"client_id": "702ebeff-3e75-40f8-ad8c-afcd55160000",
				"bucket":    "test-bucket",
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				// Simulate DB connection error
				mock.ExpectBegin().WillReturnError(fmt.Errorf("database connection error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to create SubClient record",
				"details": []interface{}{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gdb, validate, mock, err := GetSubClientMockGorm()
			require.NoError(t, err)

			server := &TranslationServer{
				db:       gdb,
				Validate: validate,
			}

			tt.setupMock(mock)

			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				ctx := r.Context()
				r = r.WithContext(ctx)
				server.Rest_SubClient_Create(w, r, nil)
			}))
			defer ts.Close()

			e := httpexpect.Default(t, ts.URL)

			// Different validation for success vs error cases
			if tt.expectedStatus == http.StatusCreated {
				// Success case validation
				resp := e.POST("/subclients").
					WithJSON(tt.payload).
					Expect().
					Status(tt.expectedStatus).
					JSON().Object()

				resp.ContainsSubset(tt.expectedResp)
				resp.Keys().ContainsOnly("id", "name", "client_id", "lob", "bucket")
			} else {
				// Error case validation
				resp := e.POST("/subclients").
					WithJSON(tt.payload).
					Expect().
					Status(tt.expectedStatus).
					JSON().Object()

				resp.ContainsSubset(tt.expectedResp)
				// Verify error response structure without checking for ID
				resp.Keys().ContainsOnly("error", "message", "details")
			}

			err = mock.ExpectationsWereMet()
			require.NoError(t, err)
		})
	}
}

// TestRest_SubClient_Update tests the REST API endpoint for updating sub-clients.
// It verifies various scenarios including:
//   - Successful update of a sub-client with valid data
//   - Validation when subclient does not exist
//   - Validation of subclient name length exceeding maximum limit
//   - Handling of duplicate subclient name
//   - Handling of database connection errors
//
// The test uses SQL mock to simulate database interactions and httpexpect for HTTP assertions.
// For successful updates, it validates:
//   - HTTP 200 OK status
//   - Response contains updated subclient data
//   - Response has correct fields (id, name, client_id, lob)
//
// For error cases, it validates:
//   - Appropriate HTTP error status codes
//   - Error response structure and messages
//   - Validation error details when applicable
func TestRest_SubClient_Update(t *testing.T) {
	tests := []struct {
		name           string
		clientID       string
		payload        map[string]interface{}
		setupMock      func(mock sqlmock.Sqlmock, id string)
		expectedStatus int
		expectedResp   map[string]interface{}
	}{
		{
			name:     "SubClient Update Success",
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			payload: map[string]interface{}{
				"name":      "UpdatedSubClient",
				"client_id": "702ebeff-3e75-40f8-ad8c-afcd55160000",
				"lob":       "insurance",
				"bucket":    "test-bucket",
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `subclient` WHERE id = ? AND `subclient`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{
						"id", "subclient_name", "master_key", "lob", "bucket", "created_at", "updated_at", "deleted_at",
					}).AddRow(id, "OldSubClient", "702ebeff-3e75-40f8-ad8c-afcd55160000", "oldlob", "old-bucket", time.Now(), time.Now(), 0))

				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `client` WHERE id = ? AND `client`.`deleted_at` = ? LIMIT ?")).
					WithArgs("702ebeff-3e75-40f8-ad8c-afcd55160000", 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{
						"id", "client_name", "created_at", "updated_at", "deleted_at",
					}).AddRow("702ebeff-3e75-40f8-ad8c-afcd55160000", "TestClient", time.Now(), time.Now(), 0))

				mock.ExpectExec(regexp.QuoteMeta(
					"UPDATE `subclient` SET",
				)).WithArgs(
					"UpdatedSubClient", "702ebeff-3e75-40f8-ad8c-afcd55160000", "insurance", "test-bucket", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), 0, 0, id,
				).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusOK,
			expectedResp: map[string]interface{}{
				"name":      "UpdatedSubClient",
				"client_id": "702ebeff-3e75-40f8-ad8c-afcd55160000",
				"lob":       "insurance",
				"bucket":    "test-bucket",
			},
		},
		{
			name:     "SubClient Not Found",
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			payload: map[string]interface{}{
				"name":      "UpdatedSubClient",
				"client_id": "23b2159a-af83-44a7-873d-753cd4732b2d",
				"lob":       "insurance",
				"bucket":    "test-bucket",
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `subclient` WHERE id = ? AND `subclient`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{}))
			},
			expectedStatus: http.StatusNotFound,
			expectedResp: map[string]interface{}{
				"error":   "Resource Not Found",
				"message": "The requested resource does not exist or is not accessible with the provided identifier.",
			},
		},
		{
			name:     "subclient_name exceeds max length 100",
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			payload: map[string]interface{}{
				"name": strings.Repeat("a", 101)[:101],
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
			},
		},
		{
			name:     "Duplicate subclient_name",
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			payload: map[string]interface{}{
				"name":      "DuplicateSubClient",
				"client_id": "23b2159a-af83-44a7-873d-753cd4732b2d",
				"lob":       "insurance",
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `subclient` WHERE id = ? AND `subclient`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{
						"id", "subclient_name", "master_key", "lob", "created_at", "updated_at", "deleted_at",
					}).AddRow(id, "ExistingSubClient", "23b2159a-af83-44a7-873d-753cd4732b2d", "insurance", time.Now(), time.Now(), 0))
				mock.ExpectBegin().WillReturnError(fmt.Errorf("Error 1062: Duplicate entry 'ExistingSubClient' for key 'subclient_name'"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to update Sub-client record",
				"details": []interface{}{},
			},
		},
		{
			name:     "Database Connection Error",
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			payload: map[string]interface{}{
				"name":      "UpdatedSubClient",
				"client_id": "23b2159a-af83-44a7-873d-753cd4732b2d",
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `subclient`")).
					WillReturnError(fmt.Errorf("connection refused"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"details": []interface{}{},
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to update Sub-client record",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gdb, validate, mock, err := GetSubClientMockGorm()
			require.NoError(t, err)

			server := &TranslationServer{
				db:       gdb,
				Validate: validate,
			}

			id := uuid.New().String()
			tt.setupMock(mock, id)

			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				params := router.Params{{Key: "Id", Value: id}}
				w.Header().Set("Content-Type", "application/json")
				server.Rest_SubClient_Update(w, r, params)
			}))
			defer ts.Close()

			e := httpexpect.Default(t, ts.URL)

			resp := e.PUT("/subclients/" + tt.clientID).
				WithJSON(tt.payload).
				Expect().
				Status(tt.expectedStatus).
				JSON().Object()

			if tt.expectedStatus == http.StatusOK {
				resp.ContainsSubset(tt.expectedResp)
				resp.Keys().ContainsOnly("id", "name", "client_id", "lob", "bucket")
			} else {
				resp.ContainsSubset(tt.expectedResp)
				resp.Keys().ContainsOnly("error", "message", "details")
			}

			err = mock.ExpectationsWereMet()
			require.NoError(t, err)
		})
	}
}

// TestRest_SubClient_Delete tests the REST API endpoint for deleting sub-clients.
// It verifies various scenarios including:
//   - Successful deletion of a sub-client
//   - Validation when subclient does not exist
//   - Validation of invalid UUID format
//   - Handling of database connection errors
//
// The test uses SQL mock to simulate database interactions and httpexpect for HTTP assertions.
// For successful deletion, it validates:
//   - HTTP 204 No Content status
//
// For error cases, it validates:
//   - Appropriate HTTP error status codes (400, 404, 500)
//   - Error response structure and messages
//   - Validation error details for invalid UUID
func TestRest_SubClient_Delete(t *testing.T) {
	tests := []struct {
		name           string
		subClientID    string
		setupMock      func(mock sqlmock.Sqlmock, id string)
		expectedStatus int
		expectedResp   map[string]interface{}
	}{
		{
			name:        "SubClient Delete Success",
			subClientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `subclient` WHERE id = ? AND `subclient`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{
						"id", "subclient_name", "created_at", "updated_at", "deleted_at",
					}).AddRow(id, "TestSubClient", time.Now(), time.Now(), 0))

				// Expect BEGIN before the foreign key checks
				mock.ExpectBegin()

				// Expect the foreign key check for SIPTrunk after BEGIN
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `siptrunk` WHERE subclient_id = ? AND `siptrunk`.`deleted_at` = ?")).
					WithArgs(id, 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

				// Expect the foreign key check for language_map after SIPTrunk check
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `language_map` WHERE subclient_id = ? AND `language_map`.`deleted_at` = ?")).
					WithArgs(id, 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

				// Expect the foreign key check for directory after language_map check
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `directory` WHERE subclient_id = ? AND `directory`.`deleted_at` = ?")).
					WithArgs(id, 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

				mock.ExpectExec(regexp.QuoteMeta("UPDATE `subclient` SET `deleted_at`=? WHERE id = ? AND `subclient`.`deleted_at` = ? AND `subclient`.`id` = ?  LIMIT ?")).
					WithArgs(sqlmock.AnyArg(), id, 0, id, 1).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusNoContent,
			expectedResp:   nil,
		},
		{
			name:        "SubClient Not Found",
			subClientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `subclient` WHERE id = ? AND `subclient`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{}))
			},
			expectedStatus: http.StatusNotFound,
			expectedResp: map[string]interface{}{
				"error":   "Resource Not Found",
				"message": "The requested resource does not exist or is not accessible with the provided identifier.",
			},
		},
		{
			name:        "Invalid UUID",
			subClientID: "invalid-uuid",
			setupMock: func(mock sqlmock.Sqlmock, id string) {
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "id",
						"message": "id must be a valid UUID",
					},
				},
			},
		},
		{
			name:        "Database Connection Error",
			subClientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `subclient` WHERE id = ? AND `subclient`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnError(fmt.Errorf("database connection error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to delete subclient record",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gdb, validate, mock, err := GetSubClientMockGorm()
			require.NoError(t, err)

			server := &TranslationServer{
				db:       gdb,
				Validate: validate,
			}

			id := tt.subClientID
			tt.setupMock(mock, id)

			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				params := router.Params{{Key: "Id", Value: id}}
				w.Header().Set("Content-Type", "application/json")
				server.Rest_SubClient_Delete(w, r, params)
			}))
			defer ts.Close()

			e := httpexpect.Default(t, ts.URL)

			res := e.DELETE("/subclients/" + tt.subClientID).
				Expect().
				Status(tt.expectedStatus)

			if tt.expectedStatus != http.StatusNoContent {
				resp := res.JSON().Object()
				for k, v := range tt.expectedResp {
					resp.Value(k).IsEqual(v)
				}
			}

			err = mock.ExpectationsWereMet()
			require.NoError(t, err)
		})
	}
}

// TestRest_SubClient_List tests the REST API endpoint for listing sub-clients.
// It verifies various scenarios including:
//   - Successful listing of sub-clients with default parameters
//   - List filtering with search and pagination parameters
//   - Invalid pagination parameter handling (limit)
//   - Invalid pagination parameter handling (page)
//   - Database error handling
//
// The test uses SQL mock to simulate database interactions and httpexpect for HTTP assertions.
// For successful listing, it validates:
//   - HTTP 200 OK status
//   - Response contains correct pagination metadata (total, limit, page)
//   - Response data array contains expected number of items
//   - Response items have required fields (id, name, client_id, lob)
//
// For error cases, it validates:
//   - Appropriate HTTP error status codes (400 for invalid params, 500 for DB errors)
//   - Error response structure and messages
//   - Proper handling of malformed request parameters
func TestRest_SubClient_List(t *testing.T) {
	tests := []struct {
		name           string
		queryParams    map[string]string
		setupMock      func(mock sqlmock.Sqlmock)
		expectedStatus int
		expectedResp   map[string]interface{}
		checkResponse  func(*httpexpect.Object)
	}{
		{
			name:        "List SubClients Success Default Parameters",
			queryParams: map[string]string{},
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock the count query
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `subclient` WHERE `subclient`.`deleted_at` = ?")).
					WithArgs(0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

				// Mock the main query
				mock.ExpectQuery("SELECT \\* FROM `subclient` WHERE `subclient`\\.`deleted_at` = \\? ORDER BY updated_at DESC LIMIT \\?").
					WithArgs(0, 10).
					WillReturnRows(sqlmock.NewRows([]string{
						"id", "subclient_name", "master_key", "lob", "created_at", "updated_at", "deleted_at",
					}).AddRow(
						"id-1", "SubClient1", "master1", "insurance", time.Now(), time.Now(), 0,
					).AddRow(
						"id-2", "SubClient2", "master2", "banking", time.Now(), time.Now(), 0,
					))
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(obj *httpexpect.Object) {
				obj.Value("total").Number().IsEqual(2)
				obj.Value("limit").Number().IsEqual(10)
				obj.Value("page").Number().IsEqual(1)
				obj.Value("data").Array().Length().IsEqual(2)
				obj.Value("data").Array().Element(0).Object().ContainsKey("id")
				obj.Value("data").Array().Element(0).Object().ContainsKey("name")
				obj.Value("data").Array().Element(0).Object().ContainsKey("client_id")
				obj.Value("data").Array().Element(0).Object().ContainsKey("lob")
			},
		},
		{
			name: "List SubClients with Search and Filter",
			queryParams: map[string]string{
				"search":    "insurance",
				"search_by": "lob",
				"limit":     "5",
				"page":      "1",
				"order_by":  "subclient_name",
				"order":     "ASC",
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock the count query
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `subclient` WHERE `subclient`.`deleted_at` = ?")).
					WithArgs(0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

				// Mock the main query
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `subclient` WHERE `subclient`.`deleted_at` = ? ORDER BY updated_at DESC LIMIT ?")).
					WithArgs(0, 5).
					WillReturnRows(sqlmock.NewRows([]string{
						"id", "subclient_name", "master_key", "created_at", "updated_at", "deleted_at",
					}).AddRow(
						"id-1", "SubClient1", "master1", time.Now(), time.Now(), 0,
					))
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(obj *httpexpect.Object) {
				obj.Value("total").Number().IsEqual(1)
				obj.Value("limit").Number().IsEqual(5)
				obj.Value("page").Number().IsEqual(1)
				obj.Value("data").Array().Length().IsEqual(1)
			},
		},
		{
			name: "Invalid Pagination Parameters for limit",
			queryParams: map[string]string{
				"limit": "invalid",
			},
			setupMock:      func(mock sqlmock.Sqlmock) {},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Malformed Request",
				"message": "Unable to process your request due to malformed data: invalid parameter value: limit must be a valid number, got 'invalid'",
				"details": []interface{}{},
			},
		},
		{
			name: "Invalid Pagination Parameters for page",
			queryParams: map[string]string{
				"page": "0",
			},
			setupMock:      func(mock sqlmock.Sqlmock) {},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Malformed Request",
				"message": "Unable to process your request due to malformed data: invalid parameter value: page must be at least 1, got '0'",
				"details": []interface{}{},
			},
		},
		{
			name:        "Database Error",
			queryParams: map[string]string{},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `subclient`")).
					WillReturnError(fmt.Errorf("database connection error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"details": []interface{}{},
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to list subclient records",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gdb, validate, mock, err := GetSubClientMockGorm()
			require.NoError(t, err)

			server := &TranslationServer{
				db:       gdb,
				Validate: validate,
			}

			tt.setupMock(mock)

			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				server.Rest_SubClient_List(w, r, nil)
			}))
			defer ts.Close()

			e := httpexpect.Default(t, ts.URL)

			// Build query string
			req := e.GET("/subclients")
			for key, value := range tt.queryParams {
				req = req.WithQuery(key, value)
			}

			resp := req.Expect().Status(tt.expectedStatus)

			if tt.expectedStatus == http.StatusOK {
				obj := resp.JSON().Object()
				if tt.checkResponse != nil {
					tt.checkResponse(obj)
				}
			} else {
				resp.JSON().Object().ContainsSubset(tt.expectedResp)
			}

			err = mock.ExpectationsWereMet()
			require.NoError(t, err)
		})
	}
}
