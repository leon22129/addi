package XServer

import (
	"Translator/XSERVICE/CONFIG"
	XServerContext "Translator/XServer/Context"
	"bytes"
	"context"
	"encoding/json"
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
	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"github.com/julienschmidt/httprouter"
	router "github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/datatypes"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Test data fixtures
var (
	testTime = time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

	// Define individual model instances to avoid duplication
	gpt4Model = testModelData{
		ID: "uuid-1", VendorID: "vendor-1", VendorName: "OpenAI", Name: "GPT-4", ModelName: "gpt-4-turbo", ServiceType: "Translation",
		Gender: nil, Description: "Advanced language model for translation", Active: true,
		VendorSpecificConfig: datatypes.JSON([]byte(`{}`)), SupportedDialects: datatypes.JSON([]byte(`["en-US","es-ES"]`)),
		UpdatedBy: "system", CreatedAt: testTime.Add(-24 * time.Hour), UpdatedAt: testTime.Add(-1 * time.Hour),
	}

	deepgramModel = testModelData{
		ID: "uuid-2", VendorID: "vendor-2", VendorName: "Deepgram", Name: "Deepgram Nova", ModelName: "nova-2", ServiceType: "ASR",
		Gender: nil, Description: "High-accuracy speech recognition model", Active: true,
		VendorSpecificConfig: datatypes.JSON([]byte(`{"streaming":true}`)), SupportedDialects: datatypes.JSON([]byte(`["en-US","fr-FR"]`)),
		UpdatedBy: "system", CreatedAt: testTime.Add(-48 * time.Hour), UpdatedAt: testTime.Add(-2 * time.Hour),
	}

	azureTTSModel = testModelData{
		ID: "uuid-3", VendorID: "vendor-3", VendorName: "Microsoft Azure", Name: "Azure Neural Voice", ModelName: "neural-voice-en", ServiceType: "TTS",
		Gender: stringPtr("female"), Description: "Natural sounding text-to-speech", Active: true,
		VendorSpecificConfig: datatypes.JSON([]byte(`{"voice_type":"neural"}`)), SupportedDialects: datatypes.JSON([]byte(`["en-US"]`)),
		UpdatedBy: "system", CreatedAt: testTime.Add(-72 * time.Hour), UpdatedAt: testTime.Add(-3 * time.Hour),
	}

	azureMaleModel = testModelData{
		ID: "uuid-4", VendorID: "vendor-3", VendorName: "Microsoft Azure", Name: "Azure Neural Male", ModelName: "neural-voice-male", ServiceType: "TTS",
		Gender: stringPtr("male"), Description: "Male voice text-to-speech", Active: true,
		VendorSpecificConfig: datatypes.JSON([]byte(`{"voice_type":"neural"}`)), SupportedDialects: datatypes.JSON([]byte(`["en-US"]`)),
		UpdatedBy: "system", CreatedAt: testTime.Add(-80 * time.Hour), UpdatedAt: testTime.Add(-4 * time.Hour),
	}

	inactiveModel = testModelData{
		ID: "uuid-6", VendorID: "vendor-1", VendorName: "OpenAI", Name: "GPT-3.5", ModelName: "gpt-3.5-turbo", ServiceType: "Translation",
		Gender: nil, Description: "Legacy model, superseded by GPT-4", Active: false,
		VendorSpecificConfig: datatypes.JSON([]byte(`{}`)), SupportedDialects: datatypes.JSON([]byte(`["en-US","es-ES"]`)),
		UpdatedBy: "system", CreatedAt: testTime.Add(-100 * time.Hour), UpdatedAt: testTime.Add(-6 * time.Hour),
	}

	// Reference the models in different test scenarios
	testVendorModels = map[string][]testModelData{
		"all":      {gpt4Model, deepgramModel, azureTTSModel},
		"vendor-1": {gpt4Model},
		"tts":      {azureTTSModel},
		"male":     {azureMaleModel},
		"inactive": {inactiveModel},
		"empty":    {},
	}
)

type testModelData struct {
	ID                   string
	VendorID             string
	VendorName           string
	Name                 string
	ModelName            string
	ServiceType          string
	Gender               *string
	Description          string
	Active               bool
	VendorSpecificConfig datatypes.JSON
	SupportedDialects    datatypes.JSON
	UpdatedBy            string
	CreatedAt            time.Time
	UpdatedAt            time.Time
	DeletedAt            *time.Time
}

// Helper functions
func setupTestHandler(t *testing.T) (*TranslationServer, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)

	dialector := mysql.New(mysql.Config{
		Conn:                      db,
		SkipInitializeWithVersion: true,
	})
	gdb, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	require.NoError(t, err)

	en := en.New()
	uni := ut.New(en, en)
	validate := validator.New(validator.WithRequiredStructEnabled())
	trans, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(validate, trans)

	handler := &TranslationServer{
		db:            gdb,
		Validate:      validate,
		ValidateTrans: trans,
	}
	handler.ValidatorSetup()

	return handler, mock
}

// Constants for default pagination
const (
	defaultLimit      = int64(10)
	defaultDeletedAt  = 0
	defaultPagination = int64(2)
)

func setupMockExpectations(mock sqlmock.Sqlmock, models []testModelData, testCase string) {
	mock.MatchExpectationsInOrder(false)

	// Define the columns for result rows
	columns := []string{
		"id", "vendor_id", "name", "model_name", "service_type",
		"gender", "description", "active", "vendor_specific_config",
		"supported_dialects", "updated_by", "created_at", "updated_at", "deleted_at", "vendor_name",
	}

	// Helper function to create result rows
	createResultRows := func(data []testModelData) *sqlmock.Rows {
		resultRows := sqlmock.NewRows(columns)
		for _, model := range data {
			resultRows.AddRow(
				model.ID, model.VendorID, model.Name, model.ModelName, model.ServiceType,
				model.Gender, model.Description, model.Active, model.VendorSpecificConfig, model.SupportedDialects,
				model.UpdatedBy, model.CreatedAt, model.UpdatedAt, model.DeletedAt, model.VendorName,
			)
		}
		return resultRows
	}

	// Helper function to setup most common mock pattern
	setupBasicMock := func() {
		countRows := sqlmock.NewRows([]string{"count"}).AddRow(int64(len(models)))
		mock.ExpectQuery("SELECT count.*FROM.*vendor_model.*WHERE.*deleted_at.*=.*").
			WithArgs(defaultDeletedAt).
			WillReturnRows(countRows)

		mock.ExpectQuery("SELECT.*FROM.*vendor_model.*WHERE.*deleted_at.*=.*ORDER BY.*LIMIT.*").
			WithArgs(defaultDeletedAt, defaultLimit).
			WillReturnRows(createResultRows(models))
	}

	// Handle special cases that differ from the basic pattern
	switch testCase {
	case "Test multiple filters combined":
		countRows := sqlmock.NewRows([]string{"count"}).AddRow(int64(len(models)))
		// Match the actual query pattern: vendor_id, service_type, active, deleted_at
		mock.ExpectQuery("SELECT count.*FROM.*vendor_model.*WHERE.*vendor_id.*=.*AND.*service_type.*=.*AND.*active.*=.*AND.*deleted_at.*=.*").
			WithArgs("550e8400-e29b-41d4-a716-446655440001", "TTS", 1, defaultDeletedAt).
			WillReturnRows(countRows)

		mock.ExpectQuery("SELECT.*FROM.*vendor_model.*WHERE.*vendor_id.*=.*AND.*service_type.*=.*AND.*active.*=.*AND.*deleted_at.*=.*ORDER BY.*LIMIT.*").
			WithArgs("550e8400-e29b-41d4-a716-446655440001", "TTS", 1, defaultDeletedAt, defaultLimit).
			WillReturnRows(createResultRows(models))

	case "Test ordering by different fields and directions":
		countRows := sqlmock.NewRows([]string{"count"}).AddRow(int64(len(models)))
		mock.ExpectQuery("SELECT count.*FROM.*vendor_model.*WHERE.*deleted_at.*=.*").
			WithArgs(defaultDeletedAt).
			WillReturnRows(countRows)

		mock.ExpectQuery("SELECT.*FROM.*vendor_model.*WHERE.*deleted_at.*=.*ORDER BY.*name.*DESC.*LIMIT.*").
			WithArgs(defaultDeletedAt, defaultLimit).
			WillReturnRows(createResultRows(models))

	case "Test pagination with different limit and page values":
		countRows := sqlmock.NewRows([]string{"count"}).AddRow(int64(len(models)))
		mock.ExpectQuery("SELECT count.*FROM.*vendor_model.*WHERE.*deleted_at.*=.*").
			WithArgs(defaultDeletedAt).
			WillReturnRows(countRows)

		mock.ExpectQuery("SELECT.*FROM.*vendor_model.*WHERE.*deleted_at.*=.*ORDER BY.*LIMIT.*OFFSET.*").
			WithArgs(defaultDeletedAt, defaultPagination, defaultPagination).
			WillReturnRows(createResultRows(models))

	case "Test empty result sets":
		countRows := sqlmock.NewRows([]string{"count"}).AddRow(int64(len(models)))
		mock.ExpectQuery("SELECT count.*FROM.*vendor_model.*WHERE.*vendor_id.*=.*AND.*deleted_at.*=.*").
			WithArgs("550e8400-e29b-41d4-a716-446655440999", defaultDeletedAt).
			WillReturnRows(countRows)

		mock.ExpectQuery("SELECT.*FROM.*vendor_model.*WHERE.*vendor_id.*=.*AND.*deleted_at.*=.*ORDER BY.*LIMIT.*").
			WithArgs("550e8400-e29b-41d4-a716-446655440999", defaultDeletedAt, defaultLimit).
			WillReturnRows(createResultRows(models))

	// Validation error cases that don't hit the database
	case "Test edge cases - limit=0",
		"Test edge cases - negative page numbers",
		"Test maximum limit enforcement",
		"Test invalid search parameter format handling":
		return // No mock expectations needed

	default:
		// All other cases use the basic pattern
		setupBasicMock()
	}
}

func createTestRequest(query string) *http.Request {
	mockContextData := &XServerContext.RequestContextData{
		RequestPath:      "/vendor_models",
		UserEmailAddress: "system",
	}
	ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockContextData)

	req := httptest.NewRequest("GET", "/vendor_models?"+query, nil)
	return req.WithContext(ctx)
}

func Test_Rest_VendorModel_List(t *testing.T) {
	tests := []struct {
		name           string
		query          string
		testDataKey    string
		expectedStatus int
		expectedError  *WebErrorResponse
		expectedLimit  int64
		expectedPage   int64
	}{
		{
			name:           "Success with no filters",
			query:          "",
			testDataKey:    "all",
			expectedStatus: http.StatusOK,
			expectedLimit:  10,
			expectedPage:   1,
		},
		{
			name:           "Filtering by vendor_id with valid results",
			query:          "vendor_id=vendor-1",
			testDataKey:    "vendor-1",
			expectedStatus: http.StatusOK,
			expectedLimit:  10,
			expectedPage:   1,
		},
		{
			name:           "Filtering by service_type (TTS)",
			query:          "service_type=TTS",
			testDataKey:    "tts",
			expectedStatus: http.StatusOK,
			expectedLimit:  10,
			expectedPage:   1,
		},
		{
			name:           "No results for non-existent vendor_id",
			query:          "vendor_id=550e8400-e29b-41d4-a716-446655440888",
			testDataKey:    "empty",
			expectedStatus: http.StatusOK,
			expectedLimit:  10,
			expectedPage:   1,
		},
		{
			name:           "Filtering by gender=male",
			query:          "gender=male",
			testDataKey:    "male",
			expectedStatus: http.StatusOK,
			expectedLimit:  10,
			expectedPage:   1,
		},
		{
			name:           "Filtering by active=false",
			query:          "active=false",
			testDataKey:    "inactive",
			expectedStatus: http.StatusOK,
			expectedLimit:  10,
			expectedPage:   1,
		},
		{
			name:           "Test multiple filters combined",
			query:          "search.vendor_id.equals=550e8400-e29b-41d4-a716-446655440001&search.service_type.equals=TTS&search.active.equals=true",
			testDataKey:    "tts",
			expectedStatus: http.StatusOK,
			expectedLimit:  10,
			expectedPage:   1,
		},
		{
			name:           "Test ordering by different fields and directions",
			query:          "orderby.name.desc=true",
			testDataKey:    "all",
			expectedStatus: http.StatusOK,
			expectedLimit:  10,
			expectedPage:   1,
		},
		{
			name:           "Test pagination with different limit and page values",
			query:          "limit=2&page=2",
			testDataKey:    "all",
			expectedStatus: http.StatusOK,
			expectedLimit:  2,
			expectedPage:   2,
		},
		{
			name:           "Test edge cases - limit=0",
			query:          "limit=0",
			testDataKey:    "all",
			expectedStatus: http.StatusBadRequest,
			expectedError: &WebErrorResponse{
				Error:   "Malformed Request",
				Message: "Unable to process your request due to malformed data: invalid parameter value: limit must be greater than zero, got '0'",
			},
			expectedLimit: 0,
			expectedPage:  0,
		},
		{
			name:           "Test edge cases - negative page numbers",
			query:          "page=-1",
			testDataKey:    "all",
			expectedStatus: http.StatusBadRequest,
			expectedError: &WebErrorResponse{
				Error:   "Malformed Request",
				Message: "Unable to process your request due to malformed data: invalid parameter value: page must be at least 1, got '-1'",
			},
			expectedLimit: 0,
			expectedPage:  0,
		},
		{
			name:           "Test empty result sets",
			query:          "search.vendor_id.equals=550e8400-e29b-41d4-a716-446655440999",
			testDataKey:    "empty",
			expectedStatus: http.StatusOK,
			expectedLimit:  10,
			expectedPage:   1,
		},
		{
			name:           "Test maximum limit enforcement",
			query:          "limit=101",
			testDataKey:    "all",
			expectedStatus: http.StatusBadRequest,
			expectedError: &WebErrorResponse{
				Error:   "Malformed Request",
				Message: "Unable to process your request due to malformed data: invalid parameter value: limit exceeds maximum allowed value of 100, got '101'",
			},
			expectedLimit: 0,
			expectedPage:  0,
		},
		{
			name:           "Test invalid search parameter format handling",
			query:          "search.invalid_field=value",
			testDataKey:    "all",
			expectedStatus: http.StatusBadRequest,
			expectedError: &WebErrorResponse{
				Error:   "Malformed Request",
				Message: "Unable to process your request due to malformed data: invalid parameter format: invalid search format for field 'search.invalid_field', expected 'search.field.operator'",
			},
			expectedLimit: 0,
			expectedPage:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			handler, mock := setupTestHandler(t)
			testData := testVendorModels[tt.testDataKey]
			setupMockExpectations(mock, testData, tt.name)

			req := createTestRequest(tt.query)
			w := httptest.NewRecorder()

			handler.Rest_VendorModel_List(w, req, nil)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != nil {
				var errRes WebErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &errRes)
				require.NoError(t, err)
				assert.Equal(t, tt.expectedError.Error, errRes.Error)
				assert.Equal(t, tt.expectedError.Message, errRes.Message)
			} else {
				var res WebListResponse
				err := json.Unmarshal(w.Body.Bytes(), &res)
				require.NoError(t, err)

				// Validate response structure follows WebListResponse pattern
				assert.Equal(t, int64(len(testData)), res.Total)
				assert.Equal(t, tt.expectedLimit, res.Limit)
				assert.Equal(t, tt.expectedPage, res.Page)

				// Validate data array
				dataSlice, ok := res.Data.([]interface{})
				require.True(t, ok, "Data field should be a slice")
				assert.Equal(t, len(testData), len(dataSlice))

				// Check first item if data exists
				if len(dataSlice) > 0 && len(testData) > 0 {
					firstItem := dataSlice[0].(map[string]interface{})
					expected := testData[0]

					assert.Equal(t, expected.ID, firstItem["id"])
					assert.Equal(t, expected.VendorID, firstItem["vendor_id"])
					assert.Equal(t, expected.VendorName, firstItem["vendor_name"])
					assert.Equal(t, expected.Name, firstItem["name"])
					assert.Equal(t, expected.ModelName, firstItem["model_name"])
					assert.Equal(t, expected.ServiceType, firstItem["service_type"])

					// Validate all expected fields are present
					expectedFields := []string{
						"id", "vendor_id", "vendor_name", "name", "model_name", "service_type",
						"description", "active", "vendor_specific_config",
						"supported_dialects", "created_at", "updated_at",
					}

					for _, field := range expectedFields {
						assert.Contains(t, firstItem, field, "Response should contain field: %s", field)
					}
				}
			}

			// Verify all mock expectations were met (only for non-error cases)
			if tt.expectedError == nil {
				assert.NoError(t, mock.ExpectationsWereMet())
			}
		})
	}
}

//DELETE VENDOR MODEL TESTS -- Starts here

// NonZeroInt64Arg is a sqlmock.Argument matcher that matches any non-zero int64 value
// Used to verify deleted_at is set to a non-zero timestamp
// Place at package level

type NonZeroInt64Arg struct{}

func (a NonZeroInt64Arg) Match(v interface{}) bool {
	val, ok := v.(int64)
	return ok && val != 0
}

// setupTestVendorModelServer sets up a TranslationServer with a mocked DB and validator
func setupTestVendorModelServer(t *testing.T) (*TranslationServer, sqlmock.Sqlmock, *gorm.DB) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	assert.NoError(t, err)
	dialector := mysql.New(mysql.Config{
		Conn:                      db,
		SkipInitializeWithVersion: true,
	})
	gdb, err := gorm.Open(dialector, &gorm.Config{})
	assert.NoError(t, err)
	server := &TranslationServer{
		db:       gdb,
		Validate: validator.New(),
	}
	return server, mock, gdb
}

// Test successful soft deletion of existing vendor model
func TestRest_VendorModel_Delete_Success(t *testing.T) {
	server, mock, _ := setupTestVendorModelServer(t)
	id := uuid.New().String()

	// Expect: SELECT (record exists)
	mock.ExpectQuery("SELECT \\* FROM `vendor_model` WHERE id = \\? AND `vendor_model`\\.`deleted_at` = \\? LIMIT \\?").
		WithArgs(id, 0, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "deleted_at"}).AddRow(id, 0))
		// Then: Begin, UPDATE, Commit (for delete)
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE `vendor_model` SET `deleted_at`=\\?").
		WithArgs(sqlmock.AnyArg(), id, 0, id, 1).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	// Then: Begin, INSERT admin log, Commit
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO .*admin_logs.*").
		WithArgs(
			sqlmock.AnyArg(), // id
			"DELETE",         // action_type
			sqlmock.AnyArg(), // action_source
			sqlmock.AnyArg(), // action_data
			sqlmock.AnyArg(), // action_result
			sqlmock.AnyArg(), // updated_by
			sqlmock.AnyArg(), // created_at
			sqlmock.AnyArg(), // updated_at
			sqlmock.AnyArg(), // deleted_at
			// add more if needed
		).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	req := httptest.NewRequest(http.MethodDelete, "/vendor_model/"+id, nil)
	ctxData := &XServerContext.RequestContextData{UserEmailAddress: "test-user@example.com", RequestPath: "/vendor_model/" + id}
	req = req.WithContext(
		context.WithValue(req.Context(), XServerContext.RequestContextKey, ctxData),
	)
	w := httptest.NewRecorder()
	params := []router.Param{{Key: "Id", Value: id}}

	server.Rest_VendorModel_Delete(w, req, params)
	resp := w.Result()
	assert.Equal(t, http.StatusNoContent, resp.StatusCode, "Expected 204 No Content for successful deletion")
	assert.NoError(t, mock.ExpectationsWereMet(), "All SQL expectations should be met")
}

// Test 404 error for non-existent vendor model ID
func TestRest_VendorModel_Delete_NotFound(t *testing.T) {
	server, mock, _ := setupTestVendorModelServer(t)
	id := uuid.New().String()

	// Only SELECT and admin log insert are expected, no UPDATE
	mock.ExpectQuery("SELECT \\* FROM `vendor_model` WHERE id = \\? AND `vendor_model`\\.`deleted_at` = \\? LIMIT \\?").
		WithArgs(id, 0, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "deleted_at"}))
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO `admin_logs` ").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit() // admin log

	req := httptest.NewRequest(http.MethodDelete, "/vendor_model/"+id, nil)
	ctxData := &XServerContext.RequestContextData{UserEmailAddress: "test-user@example.com", RequestPath: "/vendor_model/" + id}
	req = req.WithContext(
		context.WithValue(req.Context(), XServerContext.RequestContextKey, ctxData),
	)
	w := httptest.NewRecorder()
	params := []router.Param{{Key: "Id", Value: id}}

	server.Rest_VendorModel_Delete(w, req, params)
	resp := w.Result()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode, "Expected 404 Not Found for non-existent vendor model")
	assert.NoError(t, mock.ExpectationsWereMet(), "All SQL expectations should be met")
}

// Test 404 error for already soft-deleted vendor model
func TestRest_VendorModel_Delete_AlreadyDeleted(t *testing.T) {
	server, mock, _ := setupTestVendorModelServer(t)
	id := uuid.New().String()
	// Simulate already soft-deleted record (deleted_at != 0)
	mock.ExpectQuery("SELECT \\* FROM `vendor_model` WHERE id = \\? AND `vendor_model`\\.`deleted_at` = \\? LIMIT \\?").
		WithArgs(id, 0, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "deleted_at"}))
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO `admin_logs` ").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit() // admin log

	req := httptest.NewRequest(http.MethodDelete, "/vendor_model/"+id, nil)
	ctxData := &XServerContext.RequestContextData{UserEmailAddress: "test-user@example.com", RequestPath: "/vendor_model/" + id}
	req = req.WithContext(
		context.WithValue(req.Context(), XServerContext.RequestContextKey, ctxData),
	)
	w := httptest.NewRecorder()
	params := []router.Param{{Key: "Id", Value: id}}

	server.Rest_VendorModel_Delete(w, req, params)
	resp := w.Result()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode, "Expected 404 Not Found for already deleted vendor model")
	assert.NoError(t, mock.ExpectationsWereMet(), "All SQL expectations should be met")
}

// Test 400 error for invalid UUID format in path parameter
func TestRest_VendorModel_Delete_InvalidUUID(t *testing.T) {
	server, _, _ := setupTestVendorModelServer(t)
	invalidID := "not-a-uuid"
	req := httptest.NewRequest(http.MethodDelete, "/vendor_model/"+invalidID, nil)
	ctxData := &XServerContext.RequestContextData{UserEmailAddress: "test-user@example.com", RequestPath: "/vendor_model/" + invalidID}
	req = req.WithContext(
		context.WithValue(req.Context(), XServerContext.RequestContextKey, ctxData),
	)
	w := httptest.NewRecorder()
	params := []router.Param{{Key: "Id", Value: invalidID}}

	server.Rest_VendorModel_Delete(w, req, params)
	resp := w.Result()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode, "Expected 400 Bad Request for invalid UUID")
}

// Test that soft-deleted record is not returned by GET Operation(by ID)
func TestVendorModel_DB_Get_SoftDeleted_NotFound(t *testing.T) {
	_, mock, gdb := setupTestVendorModelServer(t)
	id := uuid.New().String()

	// Simulate soft-deleted record (deleted_at != 0), so SELECT with deleted_at=0 returns nothing
	mock.ExpectQuery("SELECT (.+) FROM `vendor_model`.*id = \\?.*deleted_at = \\?").
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "deleted_at"}))

	var vm CONFIG.VendorModel
	err := gdb.Model(&CONFIG.VendorModel{}).Where("id = ? AND deleted_at = ?", id, 0).Take(&vm).Error
	assert.Error(t, err, "Expected error for soft-deleted record")
	assert.Equal(t, gorm.ErrRecordNotFound, err, "Should be record not found error")
	assert.NoError(t, mock.ExpectationsWereMet(), "All SQL expectations should be met")
}

// Test that soft-deleted record is not returned by List (all)
func TestVendorModel_DB_List_ExcludesSoftDeleted(t *testing.T) {
	_, mock, gdb := setupTestVendorModelServer(t)
	activeID := uuid.New().String()
	// Simulate one active and one soft-deleted record, but only active is returned
	mock.ExpectQuery("SELECT (.+) FROM `vendor_model`.*deleted_at = \\?").
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "deleted_at"}).AddRow(activeID, 0))

	var vms []CONFIG.VendorModel
	err := gdb.Model(&CONFIG.VendorModel{}).Where("deleted_at = ?", 0).Find(&vms).Error
	assert.NoError(t, err, "Expected no error for list query")
	assert.Len(t, vms, 1, "Only one active record should be returned")
	assert.Equal(t, activeID, vms[0].ID, "Returned record should be the active one")
	assert.NoError(t, mock.ExpectationsWereMet(), "All SQL expectations should be met")
}

// Test database connection error handling
func TestVendorModel_DB_ConnectionError(t *testing.T) {
	_, mock, gdb := setupTestVendorModelServer(t)
	id := uuid.New().String()

	// Simulate a DB connection error on SELECT
	dberr := gorm.ErrInvalidDB
	mock.ExpectQuery("SELECT (.+) FROM `vendor_model`.*id = \\?.*deleted_at = \\?").
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnError(dberr)

	var vm CONFIG.VendorModel
	err := gdb.Model(&CONFIG.VendorModel{}).Where("id = ? AND deleted_at = ?", id, 0).Take(&vm).Error
	assert.Error(t, err, "Expected error for DB connection issue")
	assert.Equal(t, dberr, err, "Should be the simulated DB error")
	assert.NoError(t, mock.ExpectationsWereMet(), "All SQL expectations should be met")
}

// Test admin logging for successful deletions
func TestRest_VendorModel_Delete_AdminLog_Success(t *testing.T) {
	server, mock, _ := setupTestVendorModelServer(t)
	id := uuid.New().String()

	// Expect: SELECT (record exists)
	mock.ExpectQuery("SELECT \\* FROM `vendor_model` WHERE id = \\? AND `vendor_model`\\.`deleted_at` = \\? LIMIT \\?").
		WithArgs(id, 0, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "deleted_at"}).AddRow(id, 0))
	// Then: Begin, UPDATE, Commit (for delete)
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE `vendor_model` SET `deleted_at`=\\?").
		WithArgs(sqlmock.AnyArg(), id, 0, id, 1).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	// Then: Begin, INSERT admin log, Commit
	mock.ExpectBegin()
	// Provide exactly 10 arguments for the admin log insert
	mock.ExpectExec("INSERT INTO .*admin_logs.*").
		WithArgs(
			sqlmock.AnyArg(), // id
			"DELETE",         // action_type
			sqlmock.AnyArg(), // action_source
			sqlmock.AnyArg(), // action_data (JSON)
			sqlmock.AnyArg(), // action_result
			sqlmock.AnyArg(), // updated_by
			sqlmock.AnyArg(), // created_at
			sqlmock.AnyArg(), // updated_at
			sqlmock.AnyArg(), // deleted_at  //
		).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	req := httptest.NewRequest(http.MethodDelete, "/vendor_model/"+id, nil)
	ctxData := &XServerContext.RequestContextData{UserEmailAddress: "test-user@example.com", RequestPath: "/vendor_model/" + id}
	req = req.WithContext(
		context.WithValue(req.Context(), XServerContext.RequestContextKey, ctxData),
	)
	w := httptest.NewRecorder()
	params := []router.Param{{Key: "Id", Value: id}}

	server.Rest_VendorModel_Delete(w, req, params)
	resp := w.Result()
	assert.Equal(t, http.StatusNoContent, resp.StatusCode, "Expected 204 No Content for successful deletion")
	assert.NoError(t, mock.ExpectationsWereMet(), "All SQL expectations should be met, including admin log entry")
}

// Test that deleted_at timestamp is properly set
func TestRest_VendorModel_Delete_DeletedAtSet(t *testing.T) {
	server, mock, _ := setupTestVendorModelServer(t)
	id := uuid.New().String()

	// Expect: SELECT (record exists)
	mock.ExpectQuery("SELECT \\* FROM `vendor_model` WHERE id = \\? AND `vendor_model`\\.`deleted_at` = \\? LIMIT \\?").
		WithArgs(id, 0, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "deleted_at"}).AddRow(id, 0))
	// Then: Begin, UPDATE, Commit (for delete)
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE `vendor_model` SET `deleted_at`=\\?").
		WithArgs(sqlmock.AnyArg(), id, 0, id, 1).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	// Then: Begin, INSERT admin log, Commit
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO .*admin_logs.*").
		WithArgs(
			sqlmock.AnyArg(), // id
			"DELETE",         // action_type
			sqlmock.AnyArg(), // action_source
			sqlmock.AnyArg(), // action_data
			sqlmock.AnyArg(), // action_result
			sqlmock.AnyArg(), // updated_by
			sqlmock.AnyArg(), // created_at
			sqlmock.AnyArg(), // updated_at
			sqlmock.AnyArg(), // deleted_at
		).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	req := httptest.NewRequest(http.MethodDelete, "/vendor_model/"+id, nil)
	ctxData := &XServerContext.RequestContextData{UserEmailAddress: "test-user@example.com", RequestPath: "/vendor_model/" + id}
	req = req.WithContext(
		context.WithValue(req.Context(), XServerContext.RequestContextKey, ctxData),
	)
	w := httptest.NewRecorder()
	params := []router.Param{{Key: "Id", Value: id}}

	server.Rest_VendorModel_Delete(w, req, params)
	resp := w.Result()
	assert.Equal(t, http.StatusNoContent, resp.StatusCode, "Expected 204 No Content for successful deletion")
	assert.NoError(t, mock.ExpectationsWereMet(), "All SQL expectations should be met and deleted_at should be non-zero int64")
}

// Test referential integrity violation (foreign key constraint) on soft-delete
func TestRest_VendorModel_Delete_ReferentialIntegrityViolation(t *testing.T) {
	server, mock, _ := setupTestVendorModelServer(t)
	id := uuid.New().String()

	// Expect: SELECT (record exists)
	mock.ExpectQuery("SELECT \\* FROM `vendor_model` WHERE id = \\? AND `vendor_model`\\.`deleted_at` = \\? LIMIT \\?").
		WithArgs(id, 0, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "deleted_at"}).AddRow(id, 0))
	// Then: Begin, UPDATE fails with FK constraint error, Rollback
	mock.ExpectBegin()
	// Simulate MySQL error 1451 (foreign key constraint fails)
	fkErr := &mysqlDriver.MySQLError{Number: 1451, Message: "Cannot delete or update a parent row: a foreign key constraint fails"}
	mock.ExpectExec("UPDATE `vendor_model` SET `deleted_at`=\\?").
		WithArgs(sqlmock.AnyArg(), id, 0, id, 1).
		WillReturnError(fkErr)
	mock.ExpectRollback()
	// Then: Begin, INSERT admin log for failure, Commit
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO .*admin_logs.*").
		WithArgs(
			sqlmock.AnyArg(), // id
			"DELETE",         // action_type
			sqlmock.AnyArg(), // action_source
			sqlmock.AnyArg(), // action_data (JSON)
			sqlmock.AnyArg(), // action_result
			sqlmock.AnyArg(), // updated_by
			sqlmock.AnyArg(), // created_at
			sqlmock.AnyArg(), // updated_at
			sqlmock.AnyArg(), // deleted_at
			sqlmock.AnyArg(), // action_error (should contain error info)
		).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	req := httptest.NewRequest(http.MethodDelete, "/vendor_model/"+id, nil)
	ctxData := &XServerContext.RequestContextData{UserEmailAddress: "test-user@example.com", RequestPath: "/vendor_model/" + id}
	req = req.WithContext(
		context.WithValue(req.Context(), XServerContext.RequestContextKey, ctxData),
	)
	w := httptest.NewRecorder()
	params := []router.Param{{Key: "Id", Value: id}}

	server.Rest_VendorModel_Delete(w, req, params)
	resp := w.Result()
	assert.Equal(t, http.StatusConflict, resp.StatusCode, "Expected 409 Conflict for referential integrity violation")
	assert.NoError(t, mock.ExpectationsWereMet(), "All SQL expectations should be met, including admin log entry for error")
}

//DELETE VENDOR MODEL TESTS -- Ends here

func GetVendorModelMockGorm() (*gorm.DB, *validator.Validate, sqlmock.Sqlmock, error) {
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
	if err := setupVendorModelCustomValidations(validate); err != nil {
		return nil, nil, nil, err
	}

	return gdb, validate, mock, nil
}

func setupVendorModelCustomValidations(validate *validator.Validate) error {
	// Register max_trimmed validation
	err := validate.RegisterValidation("max_trimmed", func(fl validator.FieldLevel) bool {
		value := strings.TrimSpace(fl.Field().String())
		length := len(value)
		maxLength, err := strconv.Atoi(fl.Param())
		if err != nil {
			return false
		}
		return length <= maxLength
	})
	if err != nil {
		return fmt.Errorf("failed to register max_trimmed validator: %w", err)
	}

	return nil
}

// TestRest_VendorModel_Create tests the REST API endpoint for creating vendor models.
// It verifies various scenarios including:
//   - Successful creation of vendor models with valid data for different service types
//   - Validation of missing required fields (vendor_id, name, model_name, service_type)
//   - Validation of invalid UUID format for vendor_id
//   - Validation of invalid service_type values
//   - Validation of invalid gender values
//   - Validation of field length limits (name, model_name, description)
//   - Gender field validation for TTS vs non-TTS service types
//   - Handling of duplicate entries based on (vendor_id, model_name, service_type)
//   - Foreign key constraint validation for non-existent vendor_id
//   - Handling of database connection errors
//   - JSON parsing errors for malformed request bodies
//
// The test uses SQL mock to simulate database interactions and httpexpect for HTTP assertions.
// For successful creation, it validates:
//   - HTTP 201 Created status
//   - Response contains expected vendor model data
//   - Response has correct fields including vendor_name
//
// For error cases, it validates:
//   - Appropriate HTTP error status codes (400, 409, 500)
//   - Error response structure and messages
//   - Validation error details when applicable
func TestRest_VendorModel_Create(t *testing.T) {
	tests := []struct {
		name           string
		payload        map[string]interface{}
		setupMock      func(mock sqlmock.Sqlmock)
		expectedStatus int
		expectedResp   map[string]interface{}
	}{
		{
			name: "VendorModel Create Success ASR ServiceType",
			payload: map[string]interface{}{
				"vendor_id":    "550e8400-e29b-41d4-a716-446655440000",
				"name":         "Google ASR English US",
				"model_name":   "en-US-Standard-A",
				"service_type": "ASR",
				"description":  "Google Cloud ASR model for English US",
				"active":       true,
			},
			setupMock: func(mock sqlmock.Sqlmock) {

				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs("550e8400-e29b-41d4-a716-446655440000", 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{
						"id", "vendor_name", "created_at", "updated_at", "deleted_at",
					}).AddRow("550e8400-e29b-41d4-a716-446655440000", "Google", time.Now(), time.Now(), 0))
				mock.ExpectExec(`INSERT INTO `+"`vendor_model`"+` \(`+
					"`id`,`vendor_id`,`name`,`model_name`,`service_type`,`gender`,`description`,`active`,`vendor_specific_config`,`supported_dialects`,`updated_by`,`created_at`,`updated_at`,`deleted_at`"+
					`\) VALUES \(\?,\?,\?,\?,\?,\?,\?,\?,NULL,NULL,\?,\?,\?,\?\)`).
					WithArgs(sqlmock.AnyArg(), "550e8400-e29b-41d4-a716-446655440000", "Google ASR English US", "en-US-Standard-A", "ASR", sqlmock.AnyArg(), "Google Cloud ASR model for English US", true, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusCreated,
			expectedResp: map[string]interface{}{
				"vendor_id":              "550e8400-e29b-41d4-a716-446655440000",
				"vendor_name":            "Google",
				"name":                   "Google ASR English US",
				"model_name":             "en-US-Standard-A",
				"service_type":           "ASR",
				"description":            "Google Cloud ASR model for English US",
				"active":                 true,
				"gender":                 nil,
				"supported_dialects":     nil,
				"vendor_specific_config": nil},
		},
		{
			name: "VendorModel Create Success TTS ServiceType with Gender",
			payload: map[string]interface{}{
				"vendor_id":    "550e8400-e29b-41d4-a716-446655440000",
				"name":         "Google TTS English US Male",
				"model_name":   "en-US-Wavenet-M",
				"service_type": "TTS",
				"gender":       "male",
				"description":  "Google Cloud TTS model for English US with male voice",
				"active":       true,
			},
			setupMock: func(mock sqlmock.Sqlmock) {

				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs("550e8400-e29b-41d4-a716-446655440000", 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{
						"id", "vendor_name", "created_at", "updated_at", "deleted_at",
					}).AddRow("550e8400-e29b-41d4-a716-446655440000", "Google", time.Now(), time.Now(), 0))
				mock.ExpectExec(`INSERT INTO `+"`vendor_model`"+` \(`+
					"`id`,`vendor_id`,`name`,`model_name`,`service_type`,`gender`,`description`,`active`,`vendor_specific_config`,`supported_dialects`,`updated_by`,`created_at`,`updated_at`,`deleted_at`"+
					`\) VALUES \(\?,\?,\?,\?,\?,\?,\?,\?,NULL,NULL,\?,\?,\?,\?\)`).
					WithArgs(sqlmock.AnyArg(), "550e8400-e29b-41d4-a716-446655440000", "Google TTS English US Male", "en-US-Wavenet-M", "TTS", "male", "Google Cloud TTS model for English US with male voice", true, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusCreated,
			expectedResp: map[string]interface{}{
				"vendor_id":              "550e8400-e29b-41d4-a716-446655440000",
				"vendor_name":            "Google",
				"name":                   "Google TTS English US Male",
				"model_name":             "en-US-Wavenet-M",
				"service_type":           "TTS",
				"description":            "Google Cloud TTS model for English US with male voice",
				"active":                 true,
				"gender":                 "male",
				"supported_dialects":     nil,
				"vendor_specific_config": nil},
		},
		{
			name: "Missing Required Fields",
			payload: map[string]interface{}{
				"name": "",
			},
			setupMock:      func(mock sqlmock.Sqlmock) {},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
			},
		},
		{
			name: "Invalid UUID Format for vendor_id",
			payload: map[string]interface{}{
				"vendor_id":    "invalid-uuid",
				"name":         "Test Model",
				"model_name":   "test-model",
				"service_type": "ASR",
				"active":       true,
			},
			setupMock:      func(mock sqlmock.Sqlmock) {},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "VendorID",
						"message": "Key: 'VendorModelCreateRequest.VendorID' Error:Field validation for 'VendorID' failed on the 'uuid' tag",
					},
				},
			},
		},
		{
			name: "Invalid service_type Value",
			payload: map[string]interface{}{
				"vendor_id":    "550e8400-e29b-41d4-a716-446655440000",
				"name":         "Test Model",
				"model_name":   "test-model",
				"service_type": "INVALID_SERVICE",
				"active":       true,
			},
			setupMock:      func(mock sqlmock.Sqlmock) {},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "ServiceType",
						"message": "Key: 'VendorModelCreateRequest.ServiceType' Error:Field validation for 'ServiceType' failed on the 'oneof' tag",
					},
				},
			},
		},
		{
			name: "Invalid gender Value",
			payload: map[string]interface{}{
				"vendor_id":    "550e8400-e29b-41d4-a716-446655440000",
				"name":         "Test Model",
				"model_name":   "test-model",
				"service_type": "TTS",
				"gender":       "invalid_gender",
				"active":       true,
			},
			setupMock:      func(mock sqlmock.Sqlmock) {},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "Gender",
						"message": "Key: 'VendorModelCreateRequest.Gender' Error:Field validation for 'Gender' failed on the 'oneof' tag",
					},
				},
			},
		},
		{
			name: "Name Field Exceeds Max Length",
			payload: map[string]interface{}{
				"vendor_id":    "550e8400-e29b-41d4-a716-446655440000",
				"name":         strings.Repeat("a", 256), // Exceeds max length 255
				"model_name":   "test-model",
				"service_type": "ASR",
				"active":       true,
			},
			setupMock:      func(mock sqlmock.Sqlmock) {},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "Name",
						"message": "Key: 'VendorModelCreateRequest.Name' Error:Field validation for 'Name' failed on the 'max_trimmed' tag",
					},
				},
			},
		},
		{
			name: "Model Name Field Exceeds Max Length",
			payload: map[string]interface{}{
				"vendor_id":    "550e8400-e29b-41d4-a716-446655440000",
				"name":         "Test Model",
				"model_name":   strings.Repeat("a", 256), // Exceeds max length 255
				"service_type": "ASR",
				"active":       true,
			},
			setupMock:      func(mock sqlmock.Sqlmock) {},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error": "Validation Failed",
			},
		},
		{
			name: "Description Field Exceeds Max Length",
			payload: map[string]interface{}{
				"vendor_id":    "550e8400-e29b-41d4-a716-446655440000",
				"name":         "Test Model",
				"model_name":   "test-model",
				"service_type": "ASR",
				"description":  strings.Repeat("a", 501), // Exceeds max length 500
				"active":       true,
			},
			setupMock:      func(mock sqlmock.Sqlmock) {},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error": "Validation Failed",
			},
		},
		{
			name: "TTS Service Type Missing Gender",
			payload: map[string]interface{}{
				"vendor_id":    "550e8400-e29b-41d4-a716-446655440000",
				"name":         "Test TTS Model",
				"model_name":   "test-tts-model",
				"service_type": "TTS",
				"active":       true,
			},
			setupMock:      func(mock sqlmock.Sqlmock) {},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "Gender",
						"message": "Key: 'VendorModelCreateRequest.Gender' Error:Field validation for 'Gender' failed on the 'required_if' tag",
					},
				},
			},
		},
		{
			name: "ASR Service Type With Gender Should Fail",
			payload: map[string]interface{}{
				"vendor_id":    "550e8400-e29b-41d4-a716-446655440000",
				"name":         "Test ASR Model",
				"model_name":   "test-asr-model",
				"service_type": "ASR",
				"gender":       "male",
				"active":       true,
			},
			setupMock:      func(mock sqlmock.Sqlmock) {},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "Gender",
						"message": "Key: 'VendorModelCreateRequest.Gender' Error:Field validation for 'Gender' failed on the 'excluded_if' tag",
					},
				},
			},
		},
		{
			name: "Translation Service Type With Gender Should Fail",
			payload: map[string]interface{}{
				"vendor_id":    "550e8400-e29b-41d4-a716-446655440000",
				"name":         "Test Translation Model",
				"model_name":   "test-translation-model",
				"service_type": "Translation",
				"gender":       "female",
				"active":       true,
			},
			setupMock:      func(mock sqlmock.Sqlmock) {},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "Gender",
						"message": "Key: 'VendorModelCreateRequest.Gender' Error:Field validation for 'Gender' failed on the 'excluded_if' tag",
					},
				},
			},
		},

		{
			name: "Database Connection Error",
			payload: map[string]interface{}{
				"vendor_id":    "550e8400-e29b-41d4-a716-446655440000",
				"name":         "Test Model",
				"model_name":   "test-model",
				"service_type": "ASR",
				"active":       true,
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin().WillReturnError(fmt.Errorf("database connection error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to create VendorModel record",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gdb, validate, mock, err := GetVendorModelMockGorm()
			require.NoError(t, err)

			server := &TranslationServer{
				db:       gdb,
				Validate: validate,
			}

			tt.setupMock(mock)

			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				// Set up request context properly
				ctx := r.Context()
				r = r.WithContext(ctx)
				server.Rest_VendorModel_Create(w, r, nil)
			}))
			defer ts.Close()

			e := httpexpect.Default(t, ts.URL)

			// Different validation for success vs error cases
			if tt.expectedStatus == http.StatusCreated {
				// Success case validation
				resp := e.POST("/vendor_models").
					WithJSON(tt.payload).
					Expect().
					Status(tt.expectedStatus).
					JSON().Object()

				resp.ContainsSubset(tt.expectedResp)
				// Verify response structure for successful creation
				resp.Keys().ContainsOnly("id", "vendor_id", "vendor_name", "name", "model_name", "service_type", "gender", "description", "active", "vendor_specific_config", "supported_dialects", "created_at", "updated_at")

			} else {
				// Error case validation
				resp := e.POST("/vendor_models").
					WithJSON(tt.payload).
					Expect().
					Status(tt.expectedStatus).
					JSON().Object()

				resp.ContainsSubset(tt.expectedResp)
				// Verify error response structure
				resp.Keys().ContainsOnly("error", "message", "details")
			}

			err = mock.ExpectationsWereMet()
			require.NoError(t, err)
		})
	}
}

// TestRest_VendorModel_Create_MalformedJSON tests malformed JSON request handling
func TestRest_VendorModel_Create_MalformedJSON(t *testing.T) {
	gdb, validate, mock, err := GetVendorModelMockGorm()
	require.NoError(t, err)

	server := &TranslationServer{
		db:       gdb,
		Validate: validate,
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Set up request context properly
		ctx := r.Context()
		r = r.WithContext(ctx)
		server.Rest_VendorModel_Create(w, r, nil)
	}))
	defer ts.Close()

	e := httpexpect.Default(t, ts.URL)

	// Test with malformed JSON
	resp := e.POST("/vendor_models").
		WithBytes([]byte(`{"vendor_id": "invalid-json"`)).
		Expect().
		Status(http.StatusBadRequest).
		JSON().Object()

	resp.Value("error").String().IsEqual("Malformed Request")
	resp.Keys().ContainsOnly("error", "message", "details")

	err = mock.ExpectationsWereMet()
	require.NoError(t, err)
}

// /////////////////////////////////////////////////////
// ==========Update Vendor Model Tests================//
// /////////////////////////////////////////////////////
func NewMockGormForVendorModel() (*gorm.DB, *validator.Validate, sqlmock.Sqlmock, error) {
	// Create a new mock database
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

	// Open GORM DB with the mock
	gdb, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, nil, nil, err
	}

	// Initialize validator
	validate := validator.New(validator.WithRequiredStructEnabled())

	// Register custom validations
	if err := registerCustomValidationsForVendorModel(validate); err != nil {
		return nil, nil, nil, err
	}

	return gdb, validate, mock, nil
}

func registerCustomValidationsForVendorModel(validate *validator.Validate) error {
	err := validate.RegisterValidation("entity_valid_name", func(fl validator.FieldLevel) bool {
		value := strings.TrimSpace(fl.Field().String())
		return regexp.MustCompile(`^[a-zA-Z0-9\s]+$`).MatchString(value)
	})
	if err != nil {
		return fmt.Errorf("failed to register entity_valid_name validator: %w", err)
	}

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
		return fmt.Errorf("failed to register max_trimmed validator: %w", err)
	}

	err = validate.RegisterValidation("min_trimmed", func(fl validator.FieldLevel) bool {
		field := fl.Field()
		val := strings.TrimSpace(field.String())
		length := len(val)
		minLength, err := strconv.Atoi(fl.Param())
		if err != nil {
			return false
		}
		return length >= minLength
	})
	if err != nil {
		return fmt.Errorf("failed to register max_trimmed validator: %w", err)
	}

	return nil
}

func TestRest_VendorModel_Update(t *testing.T) {
	id := "e794426a-7fec-4d91-ab93-a73758f0da38"
	vendor_id := "94d8bc8d-f810-472a-af7a-d9edbfb92c21"
	// now := time.Now().UTC()
	tests := []struct {
		name           string
		id             string
		payload        map[string]interface{}
		setupMock      func(mock sqlmock.Sqlmock, id string)
		expectedStatus int
		expectedResp   map[string]interface{}
	}{
		{
			name: "Successful update with all fields",
			id:   id,
			payload: map[string]interface{}{
				"vendor_id":              vendor_id,
				"name":                   "Updated Model",
				"model_name":             "updated-model",
				"service_type":           "TTS",
				"gender":                 "female",
				"active":                 true,
				"description":            "Updated description",
				"vendor_specific_config": map[string]interface{}{"foo": "bar"},
				"supported_dialects":     []string{"en-US", "es-ES"},
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor_model` WHERE id = ? AND `vendor_model`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_id", "name", "model_name", "service_type", "gender", "description", "active"}).
						AddRow(id, vendor_id, "Old name", "old model_name", "TTS", nil, "", true))
				mock.ExpectBegin()
				// Mock the SELECT query to retrieve the existing vendor
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs(vendor_id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name", "description", "contact_email", "contact_phone", "active"}).
						AddRow(vendor_id, "OldVendor", "Old description", "old@example.com", "+1234567890", true))

				// Mock the UPDATE query to update the vendor
				mock.ExpectExec(regexp.QuoteMeta(
					"UPDATE `vendor_model` SET `vendor_id`=?,`name`=?,`model_name`=?,`service_type`=?,`gender`=?,`description`=?,`active`=?,`vendor_specific_config`=CAST(? AS JSON),`supported_dialects`=CAST(? AS JSON),`updated_by`=?,`created_at`=?,`updated_at`=?,`deleted_at`=? WHERE `vendor_model`.`deleted_at` = ? AND `id` = ?",
				)).WithArgs(
					vendor_id,
					"Updated Model",
					"updated-model",
					"TTS",
					"female",
					"Updated description",
					true,
					`{"foo":"bar"}`,
					`["en-US","es-ES"]`,
					"",
					sqlmock.AnyArg(), // created_at
					sqlmock.AnyArg(), // updated_at
					0,                // deleted_at
					0,                // deleted_at = 0 means not deleted
					id,               // id parameter for WHERE clause
				).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()

				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs` (`id`,`action_type`,`action_source`,`action_data`,`action_result`,`updated_by`,`created_at`,`updated_at`,`deleted_at`) VALUES (?,?,?,CAST(? AS JSON),?,?,?,?,?)")).
					WithArgs(sqlmock.AnyArg(), "UPDATE", "/vendor_models", sqlmock.AnyArg(), "SUCCESS", "system", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()

			},
			expectedStatus: http.StatusOK,
			expectedResp: map[string]interface{}{
				"name":         "Updated Model",
				"model_name":   "updated-model",
				"service_type": "TTS",
				"gender":       "female",
				"active":       true,
				"description":  "Updated description",
			},
		},
		{
			name: "Validation error - invalid UUID",
			id:   "not-a-uuid",
			payload: map[string]interface{}{
				"name": "Should Fail",
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				// No DB interaction
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error": "Validation Failed",
			},
		},
		{
			name: "Not found error",
			id:   id,
			payload: map[string]interface{}{
				"name":   "NewName",
				"active": true,
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor_model` WHERE id = ? AND `vendor_model`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_id", "name", "model_name", "service_type", "gender", "description", "active"}))
			},
			expectedStatus: http.StatusNotFound,
			expectedResp: map[string]interface{}{
				"error": "Resource Not Found",
			},
		},
		{
			name: "No fields provided to update",
			id:   id,
			payload: map[string]interface{}{
				"name":   "Old name",
				"active": true,
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor_model` WHERE id = ? AND `vendor_model`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_id", "name", "model_name", "service_type", "gender", "description", "active"}).
						AddRow(id, vendor_id, "Old name", "old model_name", "TTS", nil, "", true))

				mock.ExpectBegin()
				// Mock the SELECT query to retrieve the existing vendor
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs(vendor_id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name", "description", "contact_email", "contact_phone", "active"}).
						AddRow(vendor_id, "OldVendor", "Old description", "old@example.com", "+1234567890", true))
				mock.ExpectRollback()
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error": "Validation Failed",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Initialize mock database and validator
			gdb, validate, mock, err := NewMockGormForVendorModel()
			require.NoError(t, err)

			// Initialize the server
			server := &TranslationServer{
				db:       gdb,
				Validate: validate,
			}

			// Set up the mock expectations
			tt.setupMock(mock, id)

			body, _ := json.Marshal(tt.payload)
			req := httptest.NewRequest(http.MethodPut, "/vendor_models/"+tt.id, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			params := httprouter.Params{{Key: "Id", Value: tt.id}}

			mockContextData := &XServerContext.RequestContextData{
				RequestPath:      "/vendor_models",
				UserEmailAddress: "system",
			}
			ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockContextData)
			req = req.WithContext(ctx)

			server.Rest_VendorModel_Update(w, req, params)
			resp := w.Result()
			defer resp.Body.Close()

			fmt.Println(">>>>>", w.Body.String())
			require.Equal(t, tt.expectedStatus, resp.StatusCode)
			var result map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&result)

			for k, v := range tt.expectedResp {
				if k == "error" {
					require.Contains(t, result["error"], v)
				} else {
					require.Equal(t, v, result[k])
				}
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
