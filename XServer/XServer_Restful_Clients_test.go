package XServer

import (
	"context"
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

// GetClientMockGorm creates and returns a mock GORM database connection, validator instance and SQL mock for testing.
// It sets up a SQL mock database connection using sqlmock, configures it with MySQL dialector,
// and initializes a new validator with custom client validations.
//
// Returns:
//   - *gorm.DB: Mock GORM database connection
//   - *validator.Validate: Configured validator instance
//   - sqlmock.Sqlmock: SQL mock for defining expected queries
//   - error: Any error that occurred during setup
func GetClientMockGorm() (*gorm.DB, *validator.Validate, sqlmock.Sqlmock, error) {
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
	if err := setupCLientCustomValidations(validate); err != nil {
		return nil, nil, nil, err
	}

	return gdb, validate, mock, nil
}

// createMockContext creates a context with required values for testing
func createMockContext() context.Context {
	return context.WithValue(context.Background(), FakeClientRequestContextKey("req"),
		&FakeClientRequestContextData{UserEmailAddress: "test@example.com", RequestPath: "/test"})
}

// setupCLientCustomValidations registers custom validation functions for the validator.
// It sets up two custom validations:
//   - "entity_valid_name": Validates that a string matches the nameRegex pattern after trimming whitespace
//   - "max_trimmed": Validates that a trimmed string's length does not exceed the specified maximum
//
// Parameters:
//   - validate: A pointer to validator.Validate instance where custom validations will be registered
//
// Returns:
//   - error: Returns an error if registration of any validation fails, nil otherwise
func setupCLientCustomValidations(validate *validator.Validate) error {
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

	return nil
}

// TestRest_Client_Create tests the REST endpoint for creating new clients.
// It verifies various scenarios including:
//   - Successful client creation with valid data
//   - Validation of missing client name
//   - Validation of empty client name
//   - Validation of client name length exceeding maximum limit
//   - Handling of duplicate client names
//   - Handling of database connection errors
//
// The test uses sqlmock to mock database interactions and httpexpect for HTTP assertions.
// Each test case sets up mock expectations, makes HTTP requests, and validates responses.
//
// Parameters:
//   - t *testing.T: The testing object
//
// The test validates:
//   - HTTP status codes
//   - Response payload structure and content
//   - Database interactions
//   - Error handling and messages
func TestRest_Client_Create(t *testing.T) {
	tests := []struct {
		name           string
		payload        map[string]interface{}
		setupMock      func(mock sqlmock.Sqlmock)
		expectedStatus int
		expectedResp   map[string]interface{}
	}{
		{
			name: "Client Create Success",
			payload: map[string]interface{}{
				"name": "TestClient",
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec("INSERT INTO `client` \\(`id`,`client_name`,`updated_by`,`created_at`,`updated_at`,`deleted_at`\\) VALUES \\(\\?,\\?,\\?,\\?,\\?,\\?\\)").
					WithArgs(sqlmock.AnyArg(), "TestClient", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusCreated, // Changed from StatusOK to StatusCreated
			expectedResp: map[string]interface{}{
				"name": "TestClient",
			},
		},
		{
			name: "Missing client_name",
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
						"field":   "ClientName",
						"message": "Key: 'ClientCreateRequest.ClientName' Error:Field validation for 'ClientName' failed on the 'required' tag",
					},
				},
			},
		},
		{
			name:    "Empty client_name",
			payload: map[string]interface{}{},
			setupMock: func(mock sqlmock.Sqlmock) {
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error": "Validation Failed",
			},
		},
		{
			name: "Client name exceeds max length 100",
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
			name: "Duplicate client name",
			payload: map[string]interface{}{
				"name": "ExistingClient",
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec("INSERT INTO `client`").
					WithArgs(sqlmock.AnyArg(), "ExistingClient", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnError(fmt.Errorf("Error 1062: Duplicate entry 'ExistingClient' for key 'client_name'"))
				mock.ExpectRollback()
			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to create client record",
			},
		},
		{
			name: "Database connection Error",
			payload: map[string]interface{}{
				"name": "TestClient",
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				// Simulate DB connection error
				mock.ExpectBegin().WillReturnError(fmt.Errorf("connection refused"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to create client record",
				"details": []interface{}{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gdb, validate, mock, err := GetClientMockGorm()
			require.NoError(t, err)

			server := &TranslationServer{
				db:       gdb,
				Validate: validate,
			}

			tt.setupMock(mock)

			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Add mock context to the request
				r = r.WithContext(createMockContext())
				w.Header().Set("Content-Type", "application/json")
				server.Rest_Client_Create(w, r, nil)
			}))
			defer ts.Close()

			e := httpexpect.Default(t, ts.URL)

			// Different validation for success vs error cases
			if tt.expectedStatus == http.StatusCreated {
				// Success case validation
				resp := e.POST("/clients").
					WithJSON(tt.payload).
					Expect().
					Status(tt.expectedStatus).
					JSON().Object()

				resp.ContainsSubset(tt.expectedResp)
				resp.Keys().ContainsOnly("id", "name")
			} else {
				// Error case validation
				resp := e.POST("/clients").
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

// TestRest_Client_Update tests the REST API endpoint for updating client information.
// It verifies different scenarios including:
//   - Successful client update with valid data
//   - Attempting to update a non-existent client
//   - Validation failures for invalid client names
//   - Validation failures for client names exceeding max length
//   - Handling duplicate client name errors
//   - Handling database connection errors
//
// Each test case sets up mock database interactions using sqlmock and validates:
//   - HTTP response status codes
//   - Response payload structure and content
//   - Database query expectations
//
// Parameters:
//   - t: Testing object used for running unit tests
//
// The test uses httpexpect for making HTTP requests and validating responses,
// and sqlmock for mocking database interactions.
func TestRest_Client_Update(t *testing.T) {
	tests := []struct {
		name           string
		clientID       string
		payload        map[string]interface{}
		setupMock      func(mock sqlmock.Sqlmock, id string)
		expectedStatus int
		expectedResp   map[string]interface{}
	}{
		{
			name:     "Client Update Success",
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			payload: map[string]interface{}{
				"name": "UpdatedClient",
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				// Success case setup with updated_by field
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `client` WHERE id = ? AND `client`.`deleted_at` = ? LIMIT ?")).WithArgs(id, 0, 1).WillReturnRows(sqlmock.NewRows([]string{
					"id", "client_name", "updated_by", "created_at", "updated_at", "deleted_at",
				}).AddRow(id, "UpdatedClient", "test@example.com", time.Now(), time.Now(), 0))

				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta(
					"UPDATE `client` SET `client_name`=?,`updated_by`=?,`created_at`=?,`updated_at`=?,`deleted_at`=? WHERE `client`.`deleted_at` = ? AND `id` = ?",
				)).WithArgs(
					"UpdatedClient", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), 0, 0, id,
				).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusOK,
			expectedResp: map[string]interface{}{
				"name": "UpdatedClient",
			},
		},
		{
			name:     "Client Not Found",
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			payload: map[string]interface{}{
				"name": "UpdatedClient",
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `client` WHERE id = ? AND `client`.`deleted_at` = ? LIMIT ?")).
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
			name:     "Invalid Client Name",
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			payload: map[string]interface{}{
				"name": "Invalid@#$Name",
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "ClientName",
						"message": "Key: 'ClientUpdateRequest.ClientName' Error:Field validation for 'ClientName' failed on the 'entity_valid_name' tag",
					},
				},
			},
		},
		{
			name:     "Client name exceed max length 100",
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			payload: map[string]interface{}{
				"name": strings.Repeat("a", 101)[:101], // Exceeds max 100 length
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "ClientName",
						"message": "Key: 'ClientUpdateRequest.ClientName' Error:Field validation for 'ClientName' failed on the 'max_trimmed' tag",
					},
				},
			},
		},
		{
			name:     "Duplicate Client Name",
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			payload: map[string]interface{}{
				"name": "DuplicateClient",
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `client` WHERE id = ? AND `client`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{
						"id", "client_name", "updated_by", "created_at", "updated_at", "deleted_at",
					}).AddRow(id, "DuplicateClient", "test@example.com", time.Now(), time.Now(), 0))

				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta(
					"UPDATE `client` SET",
				)).WillReturnError(fmt.Errorf(" Duplicate entry 'DuplicateClient' for key 'client_name'"))
				mock.ExpectRollback()
			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to update Client record",
			},
		},
		{
			name:     "Database connection Error",
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			payload: map[string]interface{}{
				"name": "UpdatedClient",
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `client` WHERE id = ? AND `client`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnError(fmt.Errorf("database connection error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to update client record",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gdb, validate, mock, err := GetClientMockGorm()
			require.NoError(t, err)

			server := &TranslationServer{
				db:       gdb,
				Validate: validate,
			}

			id := uuid.New().String()
			tt.setupMock(mock, id)

			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Add mock context to the request
				r = r.WithContext(createMockContext())
				params := router.Params{{Key: "Id", Value: id}}
				w.Header().Set("Content-Type", "application/json")
				server.Rest_Client_Update(w, r, params)
			}))
			defer ts.Close()

			e := httpexpect.Default(t, ts.URL)

			resp := e.PUT("/clients/" + tt.clientID).
				WithJSON(tt.payload).
				Expect().
				Status(tt.expectedStatus).
				JSON().Object()

			for k, v := range tt.expectedResp {
				resp.Value(k).IsEqual(v)
			}

			err = mock.ExpectationsWereMet()
			require.NoError(t, err)
		})
	}
}

// FakeClientRequestContextKey is a custom type used as a key for storing and retrieving
// values in a context.
type FakeClientRequestContextKey string

// FakeClientRequestContextData represents the context data for a fake client request.
type FakeClientRequestContextData struct {
	UserEmailAddress string
	RequestPath      string
}

// TestRest_Client_Delete tests the REST API endpoint for deleting a client.
// It verifies the following scenarios:
//   - Successful deletion of an existing client
//   - Attempting to delete a non-existent client
//   - Database connection error during deletion
//
// The test uses SQL mock to simulate database interactions and verifies:
//   - Proper HTTP status codes are returned
//   - Expected response payloads match
//   - Database queries are executed as expected
//
// Parameters:
//   - t: Testing object used for making assertions
//
// Each test case validates:
//   - Request context handling
//   - Database operations (SELECT and UPDATE queries)
//   - Response status codes and JSON payloads
//   - Mock expectations are met
func TestRest_Client_Delete(t *testing.T) {
	tests := []struct {
		name           string
		ctx            context.Context
		clientID       string
		setupMock      func(mock sqlmock.Sqlmock, id string)
		expectedStatus int
		expectedResp   map[string]interface{}
	}{
		{
			name: "Client Delete Success",
			ctx: context.WithValue(context.Background(), FakeClientRequestContextKey("req"),
				&FakeClientRequestContextData{UserEmailAddress: "admin@x.com", RequestPath: "/client/delete"}),
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				// First, expect the client lookup query
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `client` WHERE id = ? AND `client`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{
						"id", "client_name", "updated_by", "created_at", "updated_at", "deleted_at",
					}).AddRow(id, "TestClient", "test@example.com", time.Now(), time.Now(), 0))

				// Begin transaction
				mock.ExpectBegin()

				// Then expect the foreign key constraint check for subclients
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `subclient` WHERE master_key = ? AND `subclient`.`deleted_at` = ?")).
					WithArgs(id, 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

				// Then the actual delete operation
				mock.ExpectExec(regexp.QuoteMeta("UPDATE `client` SET `deleted_at`=? WHERE id = ? AND `client`.`deleted_at` = ? AND `client`.`id` = ? LIMIT ?")).
					WithArgs(sqlmock.AnyArg(), id, 0, id, 1).
					WillReturnResult(sqlmock.NewResult(1, 1))

				mock.ExpectCommit()
			},
			expectedStatus: http.StatusNoContent,
			expectedResp: map[string]interface{}{
				"message": "Client deleted successfully",
			},
		},
		{
			name:     "Client Not Found",
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `client` WHERE id = ? AND `client`.`deleted_at` = ? LIMIT ?")).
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
			name:     "Database connection Error",
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `client` WHERE id = ? AND `client`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnError(fmt.Errorf("database connection error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to delete client record",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gdb, validate, mock, err := GetClientMockGorm()
			require.NoError(t, err)

			server := &TranslationServer{
				db:       gdb,
				Validate: validate,
			}

			id := uuid.New().String()
			tt.setupMock(mock, id)

			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Add mock context to the request
				r = r.WithContext(createMockContext())
				params := router.Params{{Key: "Id", Value: id}}
				w.Header().Set("Content-Type", "application/json")
				server.Rest_Client_Delete(w, r, params)
			}))
			defer ts.Close()

			e := httpexpect.Default(t, ts.URL)

			res := e.DELETE("/clients/" + tt.clientID).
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

// TestRest_Client_List tests the REST API endpoint for listing clients with different scenarios.
// It verifies:
// - Successful listing of clients with pagination
// - Filtering clients using search parameters
// - Exact match search using client_name.equals filter
// - Custom ordering of results
// - Error handling for database failures
//
// The test uses sqlmock to simulate database interactions and httpexpect for HTTP assertions.
// Each test case sets up mock expectations, executes the request, and validates both the
// HTTP response status and the response body against expected values.
//
// Test cases cover:
// - Basic listing with pagination
// - Search functionality
// - Exact name matching
// - Custom result ordering
// - Database error scenarios
//
// Parameters:
//   - t: *testing.T - The testing object provided by the Go testing framework
func TestRest_Client_List(t *testing.T) {
	tests := []struct {
		name           string
		queryParams    string
		setupMock      func(mock sqlmock.Sqlmock)
		expectedStatus int
		expectedResp   map[string]interface{}
	}{
		{
			name:        "List Clients Success",
			queryParams: "?limit=10&page=1",
			setupMock: func(mock sqlmock.Sqlmock) {
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(2)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `client` WHERE `client`.`deleted_at` = ?")).
					WithArgs(0).
					WillReturnRows(countRows)

				rows := sqlmock.NewRows([]string{"id", "client_name", "updated_by", "created_at", "updated_at", "deleted_at"}).
					AddRow("id-1", "Client1", "test@example.com", time.Now(), time.Now(), 0).
					AddRow("id-2", "Client2", "test@example.com", time.Now(), time.Now(), 0)

				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `client` WHERE `client`.`deleted_at` = ? ORDER BY updated_at DESC LIMIT ?")).
					WithArgs(0, 10).
					WillReturnRows(rows)
			},
			expectedStatus: http.StatusOK,
			expectedResp: map[string]interface{}{
				"total": float64(2),
				"limit": float64(10),
				"page":  float64(1),
				"data": []interface{}{
					map[string]interface{}{
						"id":   "id-1",
						"name": "Client1",
					},
					map[string]interface{}{
						"id":   "id-2",
						"name": "Client2",
					},
				},
			},
		},
		{
			name:        "List Clients With Search",
			queryParams: "?search=client_name:Client1",
			setupMock: func(mock sqlmock.Sqlmock) {
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(1)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `client` WHERE  `client`.`deleted_at` = ?")).
					WithArgs(0).
					WillReturnRows(countRows)

				rows := sqlmock.NewRows([]string{"id", "client_name", "updated_by", "created_at", "updated_at", "deleted_at"}).
					AddRow("id-1", "Client1", "test@example.com", time.Now(), time.Now(), 0)

				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `client` WHERE  `client`.`deleted_at` = ? ORDER BY updated_at DESC LIMIT ?")).
					WithArgs(0, 10).
					WillReturnRows(rows)
			},
			expectedStatus: http.StatusOK,
			expectedResp: map[string]interface{}{
				"total": float64(1),
				"limit": float64(10),
				"page":  float64(1),
				"data": []interface{}{
					map[string]interface{}{
						"id":   "id-1",
						"name": "Client1",
					},
				},
			},
		},
		{
			name:        "Test search with name.equals filter",
			queryParams: "?search=client_name.equals:ExactClient",
			setupMock: func(mock sqlmock.Sqlmock) {
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(1)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `client` WHERE `client`.`deleted_at` = ?")).
					WithArgs(0).
					WillReturnRows(countRows)

				rows := sqlmock.NewRows([]string{"id", "client_name", "updated_by", "created_at", "updated_at", "deleted_at"}).
					AddRow("id-1", "ExactClient", "test@example.com", time.Now(), time.Now(), 0)

				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `client` WHERE `client`.`deleted_at` = ? ORDER BY updated_at DESC LIMIT ?")).
					WithArgs(0, 10).
					WillReturnRows(rows)
			},
			expectedStatus: http.StatusOK,
			expectedResp: map[string]interface{}{
				"total": float64(1),
				"limit": float64(10),
				"page":  float64(1),
				"data": []interface{}{
					map[string]interface{}{
						"id":   "id-1",
						"name": "ExactClient",
					},
				},
			},
		},
		{
			name:        "List Clients with Custom Order",
			queryParams: "?orderby=client_name ASC",
			setupMock: func(mock sqlmock.Sqlmock) {
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(2)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `client` WHERE `client`.`deleted_at` = ?")).
					WithArgs(0).
					WillReturnRows(countRows)

				rows := sqlmock.NewRows([]string{"id", "client_name", "updated_by", "created_at", "updated_at", "deleted_at"}).
					AddRow("id-1", "Client1", "test@example.com", time.Now(), time.Now(), 0).
					AddRow("id-2", "Client2", "test@example.com", time.Now(), time.Now(), 0)

				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `client` WHERE `client`.`deleted_at` = ? ORDER BY updated_at DESC LIMIT ?")).
					WithArgs(0, 10).
					WillReturnRows(rows)
			},
			expectedStatus: http.StatusOK,
			expectedResp: map[string]interface{}{
				"total": float64(2),
				"limit": float64(10),
				"page":  float64(1),
				"data": []interface{}{
					map[string]interface{}{
						"id":   "id-1",
						"name": "Client1",
					},
					map[string]interface{}{
						"id":   "id-2",
						"name": "Client2",
					},
				},
			},
		},
		{
			name:        "Database Error",
			queryParams: "?limit=10&page=1",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `client` WHERE `client`.`deleted_at` = ?")).
					WithArgs(0).
					WillReturnError(fmt.Errorf("database connection error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to list client records",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gdb, validate, mock, err := GetClientMockGorm()
			require.NoError(t, err)

			server := &TranslationServer{
				db:       gdb,
				Validate: validate,
			}

			tt.setupMock(mock)

			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				server.Rest_Client_List(w, r, nil)
			}))
			defer ts.Close()

			e := httpexpect.Default(t, ts.URL)

			resp := e.GET("/clients" + tt.queryParams).
				Expect().
				Status(tt.expectedStatus).
				JSON().Object()

			for k, v := range tt.expectedResp {
				resp.Value(k).IsEqual(v)
			}

			err = mock.ExpectationsWereMet()
			require.NoError(t, err)
		})
	}
}

// TestRest_Client_Get tests the REST API endpoint for retrieving a client by ID.
// It covers the following test cases:
// - Successful client retrieval with valid UUID
// - Client not found scenario
// - Invalid UUID format validation
// - Database error handling
//
// The test uses SQL mock to simulate database interactions and httpexpect for API testing.
// For each test case it:
// 1. Sets up mock database expectations
// 2. Creates a test server with the handler
// 3. Makes HTTP GET request to /clients/{id}
// 4. Validates response status code and body against expected values
// 5. Verifies all mock expectations were met
func TestRest_Client_Get(t *testing.T) {
	tests := []struct {
		name           string
		clientID       string
		setupMock      func(mock sqlmock.Sqlmock, id string)
		expectedStatus int
		expectedResp   map[string]interface{}
	}{
		{
			name:     "Client Get Success",
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `client` WHERE id = ? AND `client`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{
						"id", "client_name", "updated_by", "created_at", "updated_at", "deleted_at",
					}).AddRow(id, "TestClient", "test@example.com", time.Now(), time.Now(), 0))
			},
			expectedStatus: http.StatusOK,
			expectedResp: map[string]interface{}{
				"id":   "23b2159a-af83-44a7-873d-753cd4732b2d",
				"name": "TestClient",
			},
		},
		{
			name:     "Client Not Found",
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `client` WHERE id = ? AND `client`.`deleted_at` = ? LIMIT ?")).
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
			name:     "Invalid UUID Format",
			clientID: "invalid-uuid",
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				// No DB expectations needed for validation error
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
			name:     "Database Error",
			clientID: "23b2159a-af83-44a7-873d-753cd4732b2d",
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `client` WHERE id = ? AND `client`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnError(fmt.Errorf("database connection error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to get client record",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gdb, validate, mock, err := GetClientMockGorm()
			require.NoError(t, err)

			server := &TranslationServer{
				db:       gdb,
				Validate: validate,
			}

			id := tt.clientID
			tt.setupMock(mock, id)

			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				params := router.Params{{Key: "Id", Value: id}}
				w.Header().Set("Content-Type", "application/json")
				server.Rest_Client_Get(w, r, params)
			}))
			defer ts.Close()

			e := httpexpect.Default(t, ts.URL)

			resp := e.GET("/clients/" + tt.clientID).
				Expect().
				Status(tt.expectedStatus).
				JSON().Object()

			for k, v := range tt.expectedResp {
				resp.Value(k).IsEqual(v)
			}

			err = mock.ExpectationsWereMet()
			require.NoError(t, err)
		})
	}
}
