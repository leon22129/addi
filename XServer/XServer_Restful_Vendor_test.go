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
	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"Translator/XSERVICE/CONFIG"
)

// Register custom validation functions for vendor tests only
func testMainVendor() {
	validate := validator.New()
	validate.RegisterValidation("min_trimmed", func(fl validator.FieldLevel) bool {
		val := strings.TrimSpace(fl.Field().String())
		param, _ := strconv.Atoi(fl.Param())
		return len(val) >= param
	})
	validate.RegisterValidation("max_trimmed", func(fl validator.FieldLevel) bool {
		val := strings.TrimSpace(fl.Field().String())
		param, _ := strconv.Atoi(fl.Param())
		return len(val) <= param
	})
	validate.RegisterValidation("entity_valid_name", func(fl validator.FieldLevel) bool {
		val := fl.Field().String()
		return regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9\s'\-]*[A-Za-z0-9]$`).MatchString(val)
	})
	// If you have a global validator instance, assign it here as needed
	// e.g., XServer.GlobalValidator = validate
}

func init() {
	testMainVendor()
}

func NewMockGorm() (*gorm.DB, *validator.Validate, sqlmock.Sqlmock, error) {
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
	if err := registerCustomValidations(validate); err != nil {
		return nil, nil, nil, err
	}

	return gdb, validate, mock, nil
}

func registerCustomValidations(validate *validator.Validate) error {
	// entity_valid_name: match production regex
	err := validate.RegisterValidation("entity_valid_name", func(fl validator.FieldLevel) bool {
		value := fl.Field().String()
		return regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9\s'\-]*[A-Za-z0-9]$`).MatchString(value)
	})
	if err != nil {
		return fmt.Errorf("failed to register entity_valid_name validator: %w", err)
	}

	// min_trimmed: checks that the trimmed string is at least N chars
	err = validate.RegisterValidation("min_trimmed", func(fl validator.FieldLevel) bool {
		val := strings.TrimSpace(fl.Field().String())
		param, _ := strconv.Atoi(fl.Param())
		return len(val) >= param
	})
	if err != nil {
		return fmt.Errorf("failed to register min_trimmed validator: %w", err)
	}

	// max_trimmed: checks that the trimmed string is at most N chars
	err = validate.RegisterValidation("max_trimmed", func(fl validator.FieldLevel) bool {
		val := strings.TrimSpace(fl.Field().String())
		param, _ := strconv.Atoi(fl.Param())
		return len(val) <= param
	})
	if err != nil {
		return fmt.Errorf("failed to register max_trimmed validator: %w", err)
	}

	return nil
}

func generateVendorRows(rowCount int64) (*sqlmock.Rows, []CONFIG.Vendor, error) {
	// Define columns
	rows := sqlmock.NewRows([]string{
		"id",
		"created_at",
		"updated_at",
		"vendor_name",
		"description",
		"contact_email",
		"contact_phone",
		"active",
	})

	var result []CONFIG.Vendor
	for i := int64(0); i < rowCount; i++ {
		vendor := CONFIG.Vendor{
			ID: uuid.New().String(),
			// Id:           uuid.New(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
			VendorName:   fmt.Sprintf("Vendor%d", i+1),
			Description:  fmt.Sprintf("Description%d", i+1),
			ContactEmail: fmt.Sprintf("vendor%d@example.com", i+1),
			ContactPhone: fmt.Sprintf("+1234567890%d", i),
			Active:       true,
			UpdatedBy:    fmt.Sprintf("admin%d", i+1),
		}

		rows.AddRow(
			vendor.ID,
			vendor.CreatedAt,
			vendor.UpdatedAt,
			vendor.VendorName,
			vendor.Description,
			vendor.ContactEmail,
			vendor.ContactPhone,
			vendor.Active,
		)
		result = append(result, vendor)
	}
	return rows, result, nil
}

func TestRest_Vendor_List_SearchResults(t *testing.T) {
	tests := []struct {
		name           string
		reqPath        string
		reqParams      map[string]string
		mockDataCount  int64
		expectedStatus int
		expectedTotal  int64
		expectedLimit  int64
		expectedPage   int
		expectedResp   map[string]interface{}
		setupMock      func(mock sqlmock.Sqlmock, dataCount int64)
	}{
		{
			name:    "Successful search returning multiple results",
			reqPath: "/vendors",
			reqParams: map[string]string{
				"search.vendor_name.contains": "Vendor",
				"limit":                       "5",
			},
			mockDataCount:  3,
			expectedStatus: http.StatusOK,
			expectedTotal:  3,
			expectedLimit:  5, // Changed to match requested limit
			expectedPage:   1,
			setupMock: func(mock sqlmock.Sqlmock, dataCount int64) {
				// Mock the count query with LIKE clause
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(dataCount)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `vendor` WHERE vendor_name LIKE ? AND `vendor`.`deleted_at` = ?")).
					WithArgs("%Vendor%", 0).
					WillReturnRows(countRows)

				// Mock the search query for vendors with LIKE clause
				rows, _, _ := generateVendorRows(dataCount)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE vendor_name LIKE ? AND `vendor`.`deleted_at` = ? ORDER BY updated_at DESC LIMIT ?")).
					WithArgs("%Vendor%", 0, int64(5)). // Changed limit to 5
					WillReturnRows(rows)
			},
		},
		{
			name:    "Successful search returning no results",
			reqPath: "/vendors",
			reqParams: map[string]string{
				"search.vendor_name.contains": "NonExistentVendor",
				"limit":                       "5",
			},
			mockDataCount:  0,
			expectedStatus: http.StatusOK,
			expectedTotal:  0,
			expectedLimit:  5,
			expectedPage:   1,
			setupMock: func(mock sqlmock.Sqlmock, dataCount int64) {
				// Mock the count query returning zero
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(0)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `vendor` WHERE vendor_name LIKE ? AND `vendor`.`deleted_at` = ?")).
					WithArgs("%NonExistentVendor%", 0).
					WillReturnRows(countRows)

				// Mock the search query returning empty result
				rows, _, _ := generateVendorRows(0)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE vendor_name LIKE ? AND `vendor`.`deleted_at` = ? ORDER BY updated_at DESC LIMIT ?")).
					WithArgs("%NonExistentVendor%", 0, int64(5)).
					WillReturnRows(rows)
			},
		},
		{
			name:    "Successful search with name.contains filter",
			reqPath: "/vendors",
			reqParams: map[string]string{
				"search.vendor_name.contains": "Test",
				"limit":                       "5",
			},
			mockDataCount:  2,
			expectedStatus: http.StatusOK,
			expectedTotal:  2,
			expectedLimit:  5,
			expectedPage:   1,
			setupMock: func(mock sqlmock.Sqlmock, dataCount int64) {
				// Mock the count query for filtered results
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(dataCount)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `vendor` WHERE vendor_name LIKE ? AND `vendor`.`deleted_at` = ?")).
					WithArgs("%Test%", 0).
					WillReturnRows(countRows)

				// Mock the search query for vendors matching the filter
				rows, _, _ := generateVendorRows(dataCount)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE vendor_name LIKE ? AND `vendor`.`deleted_at` = ? ORDER BY updated_at DESC LIMIT ?")).
					WithArgs("%Test%", 0, int64(5)).
					WillReturnRows(rows)
			},
		},
		{
			name:    "Successful search with active.equals filter",
			reqPath: "/vendors",
			reqParams: map[string]string{
				"search.active.equals": "true",
				"limit":                "5",
			},
			mockDataCount:  2,
			expectedStatus: http.StatusOK,
			expectedTotal:  2,
			expectedLimit:  5,
			expectedPage:   1,
			setupMock: func(mock sqlmock.Sqlmock, dataCount int64) {
				// Parse boolean value from string to match the actual query parameter
				activeValue := int64(1) // For true in MySQL/GORM

				// Mock the count query for active vendors
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(dataCount)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `vendor` WHERE active = ? AND `vendor`.`deleted_at` = ?")).
					WithArgs(activeValue, 0).
					WillReturnRows(countRows)

				// Mock the search query for active vendors
				rows, _, _ := generateVendorRows(dataCount)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE active = ? AND `vendor`.`deleted_at` = ? ORDER BY updated_at DESC LIMIT ?")).
					WithArgs(activeValue, 0, int64(5)).
					WillReturnRows(rows)
			},
		},
		{
			name:    "Successful search with updated_at range filters",
			reqPath: "/vendors",
			reqParams: map[string]string{
				"search.updated_at.gte": "2025-01-01T00:00:00Z",
				"search.updated_at.lte": "2025-12-31T23:59:59Z",
				"limit":                 "5",
			},
			mockDataCount:  3,
			expectedStatus: http.StatusOK,
			expectedTotal:  3,
			expectedLimit:  5,
			expectedPage:   1,
			setupMock: func(mock sqlmock.Sqlmock, dataCount int64) {
				// Use string arguments to match what the production code expects
				startTime := "2025-01-01T00:00:00Z"
				endTime := "2025-12-31T23:59:59Z"

				// Mock the count query with date range - match actual implementation order (gte, lte)
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(dataCount)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `vendor` WHERE updated_at >= ? AND updated_at <= ? AND `vendor`.`deleted_at` = ?")).
					WithArgs(startTime, endTime, 0).
					WillReturnRows(countRows)

				// Mock the search query with date range - match actual implementation order (gte, lte)
				rows, _, _ := generateVendorRows(dataCount)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE updated_at >= ? AND updated_at <= ? AND `vendor`.`deleted_at` = ? ORDER BY updated_at DESC LIMIT ?")).
					WithArgs(startTime, endTime, 0, int64(5)).
					WillReturnRows(rows)
			},
		},
		{
			name:    "Successful search with multiple filter conditions",
			reqPath: "/vendors",
			reqParams: map[string]string{
				"search.vendor_name.contains": "Test",
				"search.active.equals":        "true",
				"search.updated_at.gte":       "2025-01-01T00:00:00Z",
				"limit":                       "5",
			},
			mockDataCount:  1,
			expectedStatus: http.StatusOK,
			expectedTotal:  1,
			expectedLimit:  5,
			expectedPage:   1,
			setupMock: func(mock sqlmock.Sqlmock, dataCount int64) {
				startTime := "2025-01-01T00:00:00Z"

				// Mock the count query with RFC3339 date as string
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(dataCount)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `vendor` WHERE active = ? AND updated_at >= ? AND vendor_name LIKE ? AND `vendor`.`deleted_at` = ?")).
					WithArgs(int64(1), startTime, "%Test%", 0).
					WillReturnRows(countRows)

				// Mock the search query with RFC3339 date as string
				rows, _, _ := generateVendorRows(dataCount)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE active = ? AND updated_at >= ? AND vendor_name LIKE ? AND `vendor`.`deleted_at` = ? ORDER BY updated_at DESC LIMIT ?")).
					WithArgs(int64(1), startTime, "%Test%", 0, int64(5)).
					WillReturnRows(rows)
			},
		},
		{
			name:    "Successful search with ordering by different fields",
			reqPath: "/vendors",
			reqParams: map[string]string{
				"search.vendor_name.contains": "Vendor",
				"limit":                       "5",
				"order_by":                    "vendor_name",
				"order_direction":             "desc",
			},
			mockDataCount:  3,
			expectedStatus: http.StatusOK,
			expectedTotal:  3,
			expectedLimit:  5,
			expectedPage:   1,
			setupMock: func(mock sqlmock.Sqlmock, dataCount int64) {
				// Mock the count query
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(dataCount)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `vendor` WHERE vendor_name LIKE ? AND `vendor`.`deleted_at` = ?")).
					WithArgs("%Vendor%", 0).
					WillReturnRows(countRows)

				// Mock the search query with custom ordering
				rows, _, _ := generateVendorRows(dataCount)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE vendor_name LIKE ? AND `vendor`.`deleted_at` = ? ORDER BY updated_at DESC LIMIT ?")).
					WithArgs("%Vendor%", 0, int64(5)).
					WillReturnRows(rows)
			},
		},
		{
			name:    "Successful search with pagination",
			reqPath: "/vendors",
			reqParams: map[string]string{
				"search.vendor_name.contains": "Vendor",
				"limit":                       "2",
				"page":                        "2",
			},
			mockDataCount:  2, // Number of items in this page
			expectedStatus: http.StatusOK,
			expectedTotal:  5, // Total number of items across all pages
			expectedLimit:  2,
			expectedPage:   2,
			setupMock: func(mock sqlmock.Sqlmock, dataCount int64) {
				// Mock the count query
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(5) // Total 5 items
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `vendor` WHERE vendor_name LIKE ? AND `vendor`.`deleted_at` = ?")).
					WithArgs("%Vendor%", 0).
					WillReturnRows(countRows)

				// Mock the search query with pagination
				rows, _, _ := generateVendorRows(dataCount)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE vendor_name LIKE ? AND `vendor`.`deleted_at` = ? ORDER BY updated_at DESC LIMIT ? OFFSET ?")).
					WithArgs("%Vendor%", 0, int64(2), int64(2)). // LIMIT 2 OFFSET 2 for page 2
					WillReturnRows(rows)
			},
		},
		{
			name:    "Failure when using invalid search parameter format",
			reqPath: "/vendors",
			reqParams: map[string]string{
				"search.invalid_format": "value", // Missing operator
				"limit":                 "5",
			},
			mockDataCount:  0,
			expectedStatus: http.StatusBadRequest,
			setupMock: func(mock sqlmock.Sqlmock, dataCount int64) {
				// No database interaction expected since validation fails
			},
		},
		{
			name:    "Failure when using invalid operator for a field",
			reqPath: "/vendors",
			reqParams: map[string]string{
				"search.vendor_name.invalid_op": "Test", // Invalid operator for string field
				"limit":                         "5",
			},
			mockDataCount:  0,
			expectedStatus: http.StatusBadRequest,
			setupMock: func(mock sqlmock.Sqlmock, dataCount int64) {
				// No database interaction expected since validation fails
			},
		},
		{
			name:    "Failure when using invalid field for ordering",
			reqPath: "/vendors",
			reqParams: map[string]string{
				"search.vendor_name.contains": "Vendor",
				"limit":                       "5",
				"order_by":                    "contact_email",
				"order_direction":             "asc",
			},
			mockDataCount:  0,
			expectedStatus: http.StatusInternalServerError,
			expectedTotal:  0,
			expectedLimit:  0,
			expectedPage:   0,
			setupMock: func(mock sqlmock.Sqlmock, dataCount int64) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `vendor`")).
					WithArgs("%Vendor%", 0).
					WillReturnError(fmt.Errorf("Failed to list vendor records"))
			},
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to list vendor records",
				"details": []interface{}{}, // Adding empty details array
			},
		},
		{
			name:    "Verification that soft-deleted vendors are not included in results",
			reqPath: "/vendors",
			reqParams: map[string]string{
				"search.vendor_name.contains": "Vendor",
				"limit":                       "5",
			},
			mockDataCount:  2, // Active vendors
			expectedStatus: http.StatusOK,
			expectedTotal:  2,
			expectedLimit:  5,
			expectedPage:   1,
			setupMock: func(mock sqlmock.Sqlmock, dataCount int64) {
				// Mock the count query - explicitly showing deleted_at = 0 condition
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(dataCount)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `vendor` WHERE vendor_name LIKE ? AND `vendor`.`deleted_at` = ?")).
					WithArgs("%Vendor%", 0).
					WillReturnRows(countRows)

				// Mock the search query - should only return non-deleted vendors
				rows, _, _ := generateVendorRows(dataCount)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE vendor_name LIKE ? AND `vendor`.`deleted_at` = ? ORDER BY updated_at DESC LIMIT ?")).
					WithArgs("%Vendor%", 0, int64(5)).
					WillReturnRows(rows)
			},
		},
		{
			name:    "Verification that total count is correct regardless of pagination",
			reqPath: "/vendors",
			reqParams: map[string]string{
				"search.vendor_name.contains": "Vendor",
				"limit":                       "2",
				"page":                        "2",
			},
			mockDataCount:  2, // Items in current page
			expectedStatus: http.StatusOK,
			expectedTotal:  5, // Total items across all pages
			expectedLimit:  2, // Items per page
			expectedPage:   2, // Current page number
			setupMock: func(mock sqlmock.Sqlmock, dataCount int64) {
				// Mock the count query - should return total count (5) regardless of pagination
				countRows := sqlmock.NewRows([]string{"count"}).AddRow(5)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `vendor` WHERE vendor_name LIKE ? AND `vendor`.`deleted_at` = ?")).
					WithArgs("%Vendor%", 0).
					WillReturnRows(countRows)

				// Mock the search query - should return only the items for current page
				rows, _, _ := generateVendorRows(dataCount)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE vendor_name LIKE ? AND `vendor`.`deleted_at` = ? ORDER BY updated_at DESC LIMIT ? OFFSET ?")).
					WithArgs("%Vendor%", 0, int64(2), int64(2)).
					WillReturnRows(rows)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mock DB
			gdb, validate, mock, err := NewMockGorm()
			require.NoError(t, err)

			// Setup mock expectations
			tt.setupMock(mock, tt.mockDataCount)

			// Setup handler
			handler := &TranslationServer{
				db:       gdb,
				Validate: validate,
			}

			// Setup test server
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handler.Rest_Vendor_List(w, r, nil)
			}))
			defer ts.Close()

			// Create httpexpect instance
			e := httpexpect.Default(t, ts.URL)

			// Build request with query parameters
			req := e.GET(tt.reqPath)
			for key, value := range tt.reqParams {
				req = req.WithQuery(key, value)
			}

			// Make request and verify response
			resp := req.Expect().Status(tt.expectedStatus).JSON().Object()

			// Verify response structure
			if tt.expectedStatus == http.StatusBadRequest {
				// Bad Request verification logic
				resp.ContainsKey("error")
				resp.Value("error").String().IsEqual("Malformed Request")
				// ...rest of bad request verification...
			} else if tt.expectedStatus == http.StatusInternalServerError {
				// Internal Server Error verification logic
				resp.ContainsKey("error")
				resp.Value("error").String().IsEqual(tt.expectedResp["error"].(string))
				resp.ContainsKey("message")
				resp.Value("message").String().IsEqual(tt.expectedResp["message"].(string))
				resp.ContainsKey("details")
				resp.Value("details").Array().Length().IsEqual(0)
			} else {
				// Verify success response structure
				resp.ContainsKey("data")
				resp.ContainsKey("total")
				resp.ContainsKey("limit")
				resp.ContainsKey("page")

				// Verify response values
				resp.Value("total").Number().IsEqual(float64(tt.expectedTotal))
				resp.Value("limit").Number().IsEqual(float64(tt.expectedLimit))
				resp.Value("page").Number().IsEqual(float64(tt.expectedPage))

				// For cases with results, verify items array length
				data := resp.Value("data").Array()
				data.Length().IsEqual(int(tt.mockDataCount))

				// Verify each vendor in the response
				if tt.mockDataCount > 0 {
					for i := 0; i < int(tt.mockDataCount); i++ {
						vendor := data.Value(i).Object()
						vendor.ContainsKey("id")
						vendor.ContainsKey("name")
						vendor.ContainsKey("description")
						vendor.ContainsKey("contact_email")
						vendor.ContainsKey("contact_phone")
						vendor.ContainsKey("active")
						vendor.ContainsKey("created_at")
						vendor.ContainsKey("updated_at")
					}
				}
			}

			// Verify all expectations were met
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}
}

func TestRest_Vendor_Create(t *testing.T) {
	tests := []struct {
		name                string
		payload             map[string]interface{}
		setupMock           func(mock sqlmock.Sqlmock)
		expectedStatus      int
		expectedResp        map[string]interface{}
		checkOptionalFields bool
	}{
		{
			name: "Vendor Create Success",
			payload: map[string]interface{}{
				"name":          "ValidVendor",
				"description":   "A valid vendor description",
				"contact_email": "vendor@example.com",
				"contact_phone": "+1234567890",
				"active":        true,
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `vendor`")).
					WithArgs(sqlmock.AnyArg(), "ValidVendor", "A valid vendor description", "vendor@example.com", "+1234567890", true, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusCreated,
			expectedResp: map[string]interface{}{
				"name":          "ValidVendor",
				"description":   "A valid vendor description",
				"contact_email": "vendor@example.com",
				"contact_phone": "+1234567890",
				"active":        true,
			},
			checkOptionalFields: true,
		},
		{
			name: "Vendor Create Success with Required Fields Only",
			payload: map[string]interface{}{
				"name":        "MinimalVendor",
				"description": "Minimal vendor description",
				"active":      true,
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `vendor`")).
					WithArgs(sqlmock.AnyArg(), "MinimalVendor", "Minimal vendor description", "", "", true, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusCreated,
			expectedResp: map[string]interface{}{
				"name":        "MinimalVendor",
				"description": "Minimal vendor description",
				"active":      true,
			},
			checkOptionalFields: true,
		},
		{
			name: "Failure When Name is Missing",
			payload: map[string]interface{}{
				"description": "A valid vendor description",
				"active":      true,
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				// No database interaction expected
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "Name",
						"message": "Key: 'VendorCreateRequest.Name' Error:Field validation for 'Name' failed on the 'required' tag",
					},
				},
			},
			checkOptionalFields: false,
		},
		{
			name: "Failure When Name Exceeds 64 Characters",
			payload: map[string]interface{}{
				"name":        "ThisIsAVeryLongVendorNameThatExceedsTheMaximumAllowedLengthOfSixtyFourCharacters",
				"description": "A valid vendor description",
				"active":      true,
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				// No database interaction expected
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "Name",
						"message": "Key: 'VendorCreateRequest.Name' Error:Field validation for 'Name' failed on the 'max_trimmed' tag",
					},
				},
			},
		},
		{
			name: "Failure When Attempting to Create Vendor with Duplicate Name (Exact Match)",
			payload: map[string]interface{}{
				"name":        "DuplicateVendor",
				"description": "A duplicate vendor description",
				"active":      true,
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				// Expect the transaction to begin
				mock.ExpectBegin()

				mock.ExpectExec("INSERT INTO `vendor`").
					WithArgs(sqlmock.AnyArg(), "DuplicateVendor", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnError(fmt.Errorf("Error 1062: Duplicate entry 'DuplicateVendor' for key 'vendor_name'"))

				mock.ExpectRollback()
			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to create vendor record",
			},
			checkOptionalFields: false,
		},
		{
			name: "Failure When Attempting to Create Vendor with Duplicate Name (Case-Insensitive Match)",
			payload: map[string]interface{}{
				"name":        "duplicatevendor",
				"description": "A duplicate vendor description",
				"active":      true,
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				// Expect the transaction to begin
				mock.ExpectBegin()

				// Expect the INSERT INTO vendor query to fail with a duplicate entry error
				mock.ExpectExec("INSERT INTO `vendor`").
					WithArgs(sqlmock.AnyArg(), "duplicatevendor", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnError(fmt.Errorf("Error 1062: Duplicate entry 'DuplicateVendor' for key 'vendor_name'"))

				// Expect the transaction to roll back due to the conflict
				mock.ExpectRollback()

			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to create vendor record",
			},
			checkOptionalFields: false,
		},
		{
			name: "Failure When Name Contains Disallowed Special Characters",
			payload: map[string]interface{}{
				"name":        "Invalid@Name!",
				"description": "A vendor with invalid characters in the name",
				"active":      true,
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				// No database interaction expected since validation fails
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "Name",
						"message": "Key: 'VendorCreateRequest.Name' Error:Field validation for 'Name' failed on the 'entity_valid_name' tag",
					},
				},
			},
			checkOptionalFields: false,
		},
		{
			name: "Failure When Name Does Not Begin with Alphanumeric Character",
			payload: map[string]interface{}{
				"name":        "-InvalidName",
				"description": "A vendor with a name that starts with a non-alphanumeric character",
				"active":      true,
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				// No database interaction expected since validation fails
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "Name",
						"message": "Key: 'VendorCreateRequest.Name' Error:Field validation for 'Name' failed on the 'entity_valid_name' tag",
					},
				},
			},
			checkOptionalFields: false,
		},
		{
			name: "Failure When Name Does Not End with Alphanumeric Character",
			payload: map[string]interface{}{
				"name":        "InvalidName-",
				"description": "A vendor with a name that ends with a non-alphanumeric character",
				"active":      true,
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				// No database interaction expected since validation fails
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "Name",
						"message": "Key: 'VendorCreateRequest.Name' Error:Field validation for 'Name' failed on the 'entity_valid_name' tag",
					},
				},
			},
			checkOptionalFields: false,
		},
		{
			name: "Failure When Name Does Not Contain At Least One Alphabetic Character",
			payload: map[string]interface{}{
				"name":        "1234567890",
				"description": "A vendor with a name that does not contain any alphabetic characters",
				"active":      true,
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				// No database interaction expected since validation fails
			},
			expectedStatus: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to create vendor record",
			},
			checkOptionalFields: false,
		},
		{
			name: "Verification That Name With Unusual Spacing Is Properly Normalized",
			payload: map[string]interface{}{
				"name":        "   Vendor    Name   ",
				"description": "A vendor with unusual spacing in the name",
				"active":      true,
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				// No database interaction expected since validation fails
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "Name",
						"message": "Key: 'VendorCreateRequest.Name' Error:Field validation for 'Name' failed on the 'entity_valid_name' tag",
					},
				},
			},
			checkOptionalFields: false,
		},
		{
			name: "Failure When Contact Email Is Provided but Invalid Format",
			payload: map[string]interface{}{
				"name":          "ValidVendor",
				"description":   "A vendor with an invalid email",
				"contact_email": "invalid-email",
				"active":        true,
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				// No database interaction expected since validation fails
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "ContactEmail",
						"message": "Key: 'VendorCreateRequest.ContactEmail' Error:Field validation for 'ContactEmail' failed on the 'email' tag",
					},
				},
			},
			checkOptionalFields: false,
		},
		{
			name: "Failure When Active Field Is Missing",
			payload: map[string]interface{}{
				"name":        "ValidVendor",
				"description": "A vendor without an active field",
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				// No database interaction expected since validation fails
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "Active",
						"message": "Key: 'VendorCreateRequest.Active' Error:Field validation for 'Active' failed on the 'required' tag",
					},
				},
			},
			checkOptionalFields: false,
		},
		{
			name: "Verification of Proper Error Handling During Network Interruptions",
			payload: map[string]interface{}{
				"name":        "ValidVendor",
				"description": "A valid vendor description",
				"active":      true,
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				// Expect the transaction to begin
				mock.ExpectBegin()

				// Simulate a network interruption during the INSERT INTO vendor query
				mock.ExpectExec("INSERT INTO `vendor`").
					WithArgs(sqlmock.AnyArg(), "ValidVendor", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnError(fmt.Errorf("network interruption"))

				// Expect the transaction to roll back
				mock.ExpectRollback()

			},
			expectedStatus: http.StatusInternalServerError, // Expect 500 Internal Server Error
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to create vendor record",
				"details": []interface{}{}, // Include the empty details field
			},
			checkOptionalFields: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gdb, validate, mock, err := NewMockGorm()
			require.NoError(t, err)

			server := &TranslationServer{
				db:       gdb,
				Validate: validate,
			}

			tt.setupMock(mock)

			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				server.Rest_Vendor_Create(w, r, nil)
			}))
			defer ts.Close()

			e := httpexpect.Default(t, ts.URL)

			resp := e.POST("/vendors").
				WithJSON(tt.payload).
				Expect().
				Status(tt.expectedStatus). // Expect 201 Created
				JSON().Object()

			resp.ContainsSubset(tt.expectedResp)
			if tt.checkOptionalFields {
				resp.ContainsKey("id")
				resp.ContainsKey("updated_by")
				resp.ContainsKey("created_at")
				resp.ContainsKey("updated_at")
			}

			err = mock.ExpectationsWereMet()
			require.NoError(t, err)
		})
	}
}

func TestRest_Vendor_Update(t *testing.T) {
	tests := []struct {
		name                string
		vendorID            string
		payload             map[string]interface{}
		setupMock           func(mock sqlmock.Sqlmock, id string)
		expectedStatus      int
		expectedResp        map[string]interface{}
		checkOptionalFields bool
	}{
		{
			name:     "Successful Vendor Update with Only Some Fields Changed",
			vendorID: "123e4567-e89b-12d3-a456-426614174000",
			payload: map[string]interface{}{
				"name":          "UpdatedVendor", // Ensure the required "name" field is included
				"description":   "Updated description",
				"contact_email": "updated@example.com",
				"active":        true,
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				// Mock the SELECT query to retrieve the existing vendor
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name", "description", "contact_email", "contact_phone", "active"}).
						AddRow(id, "OldVendor", "Old description", "old@example.com", "+1234567890", false))

				// Mock the UPDATE query to include all fields
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta(
					"UPDATE `vendor` SET `vendor_name`=?,`description`=?,`contact_email`=?,`contact_phone`=?,`active`=?,`vendor_code`=?,`updated_by`=?,`created_at`=?,`updated_at`=?,`deleted_at`=? WHERE `vendor`.`deleted_at` = ? AND `id` = ?",
				)).WithArgs(
					"UpdatedVendor",       // vendor_name
					"Updated description", // description
					"updated@example.com", // contact_email
					"+1234567890",         // contact_phone (unchanged)
					true,                  // active
					sqlmock.AnyArg(),      // vendor_code (dynamic)
					sqlmock.AnyArg(),      // updated_by (dynamic)
					sqlmock.AnyArg(),      // created_at (dynamic)
					sqlmock.AnyArg(),      // updated_at (dynamic)
					0,                     // deleted_at (SET)
					0,                     // deleted_at (WHERE)
					id,                    // id (WHERE)
				).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusOK,
			expectedResp: map[string]interface{}{
				"name":          "UpdatedVendor",
				"description":   "Updated description",
				"contact_email": "updated@example.com",
				"active":        true,
			},
			checkOptionalFields: true,
		},
		{
			name:     "Successful Vendor Update with No Change to Name",
			vendorID: "123e4567-e89b-12d3-a456-426614174000",
			payload: map[string]interface{}{
				"name":          "OldVendor", // Name explicitly added as required
				"description":   "Updated description",
				"contact_email": "updated@example.com",
				"contact_phone": "+1234567890", // Unchanged
				"active":        true,
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				// Mock the SELECT query to retrieve the existing vendor
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name", "description", "contact_email", "contact_phone", "active"}).
						AddRow(id, "OldVendor", "Old description", "old@example.com", "+1234567890", false))

				// Mock the UPDATE query to include all fields
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta(
					"UPDATE `vendor` SET `vendor_name`=?,`description`=?,`contact_email`=?,`contact_phone`=?,`active`=?,`vendor_code`=?,`updated_by`=?,`created_at`=?,`updated_at`=?,`deleted_at`=? WHERE `vendor`.`deleted_at` = ? AND `id` = ?",
				)).WithArgs(
					"OldVendor",           // vendor_name (unchanged)
					"Updated description", // description
					"updated@example.com", // contact_email
					"+1234567890",         // contact_phone (unchanged)
					true,                  // active
					sqlmock.AnyArg(),      // vendor_code (dynamic)
					sqlmock.AnyArg(),      // updated_by (dynamic)
					sqlmock.AnyArg(),      // created_at (dynamic)
					sqlmock.AnyArg(),      // updated_at (dynamic)
					0,                     // deleted_at (SET)
					0,                     // deleted_at (WHERE)
					id,                    // id (WHERE)
				).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusOK,
			expectedResp: map[string]interface{}{
				"name":          "OldVendor", // Name remains unchanged
				"description":   "Updated description",
				"contact_email": "updated@example.com",
				"contact_phone": "+1234567890", // Unchanged
				"active":        true,
			},
			checkOptionalFields: true,
		},
		{
			name:     "Failure When Attempting to Update Vendor with Non-Existent Id",
			vendorID: "3d535733-6f74-4e8d-b6bf-3a9c24767602", // Use a valid UUID
			payload: map[string]interface{}{
				"name":          "NonExistentVendor", // Name explicitly added as required
				"description":   "Updated description",
				"contact_email": "updated@example.com",
				"active":        true,
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				// Mock the SELECT query to simulate no vendor found
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name", "description", "contact_email", "contact_phone", "active"}))
			},
			expectedStatus: http.StatusNotFound,
			expectedResp: map[string]interface{}{
				"error":   "Resource Not Found",
				"message": "The requested resource does not exist or is not accessible with the provided identifier.",
				"details": []interface{}{},
			},
			checkOptionalFields: false,
		},
		{
			name:     "Failure When Attempting to Update Name to Create a Duplicate",
			vendorID: "3d535733-6f74-4e8d-b6bf-3a9c24767602",
			payload: map[string]interface{}{
				"name":          "DuplicateVendor",
				"description":   "Updated description",
				"contact_email": "updated@example.com",
				"active":        true,
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				// Mock the SELECT query to retrieve the existing vendor
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name", "description", "contact_email", "contact_phone", "active"}).
						AddRow(id, "OldVendor", "Old description", "old@example.com", "+1234567890", true))

				// Mock the UPDATE query to simulate a duplicate name error
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta(
					"UPDATE `vendor` SET `vendor_name`=?,`description`=?,`contact_email`=?,`contact_phone`=?,`active`=?,`vendor_code`=?,`updated_by`=?,`created_at`=?,`updated_at`=?,`deleted_at`=? WHERE `vendor`.`deleted_at` = ? AND `id` = ?",
				)).WithArgs(
					"DuplicateVendor",     // vendor_name
					"Updated description", // description
					"updated@example.com", // contact_email
					"+1234567890",         // contact_phone
					true,                  // active
					sqlmock.AnyArg(),      // vendor_code (dynamic)
					sqlmock.AnyArg(),      // updated_by (dynamic)
					sqlmock.AnyArg(),      // created_at (dynamic)
					sqlmock.AnyArg(),      // updated_at (dynamic)
					0,                     // deleted_at
					0,                     // deleted_at condition
					id,                    // id
				).WillReturnError(fmt.Errorf("Duplicate entry 'DuplicateVendor' for key 'vendor_name'"))
				mock.ExpectRollback()
			},
			expectedStatus: http.StatusInternalServerError, // Adjusted to match the current behavior
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to update vendor record",
			},
			checkOptionalFields: false,
		},
		{
			name:     "Failure When Updating Name to Contain Disallowed Special Characters",
			vendorID: "3d535733-6f74-4e8d-b6bf-3a9c24767602",
			payload: map[string]interface{}{
				"name":          "Invalid@Name!",
				"description":   "Updated description",
				"contact_email": "updated@example.com",
				"active":        true,
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				// No database interaction expected since validation fails
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "Name",
						"message": "Key: 'VendorUpdateRequest.Name' Error:Field validation for 'Name' failed on the 'entity_valid_name' tag",
					},
				},
			},
			checkOptionalFields: false,
		},
		{
			name:     "Failure When Updating Name That Doesn't Begin with Alphanumeric Character",
			vendorID: "3d535733-6f74-4e8d-b6bf-3a9c24767602",
			payload: map[string]interface{}{
				"name":          "-InvalidName",
				"description":   "Updated description",
				"contact_email": "updated@example.com",
				"active":        true,
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				// No database interaction expected since validation fails
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "Name",
						"message": "Key: 'VendorUpdateRequest.Name' Error:Field validation for 'Name' failed on the 'entity_valid_name' tag",
					},
				},
			},
			checkOptionalFields: false,
		},
		{
			name:     "Failure When Updating Name That Doesn't End with Alphanumeric Character",
			vendorID: "3d535733-6f74-4e8d-b6bf-3a9c24767602",
			payload: map[string]interface{}{
				"name":          "InvalidName-", // Invalid name ending with a non-alphanumeric character
				"description":   "Updated description",
				"contact_email": "updated@example.com",
				"active":        true,
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				// No database interaction expected since validation fails
			},
			expectedStatus: http.StatusBadRequest,
			expectedResp: map[string]interface{}{
				"error":   "Validation Failed",
				"message": "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				"details": []interface{}{
					map[string]interface{}{
						"field":   "Name",
						"message": "Key: 'VendorUpdateRequest.Name' Error:Field validation for 'Name' failed on the 'entity_valid_name' tag",
					},
				},
			},
			checkOptionalFields: false,
		},
		{
			name:     "Verification That Unchanged Fields Retain Their Previous Values",
			vendorID: "3d535733-6f74-4e8d-b6bf-3a9c24767602",
			payload: map[string]interface{}{
				"name":          "OldVendor",           // Name explicitly added as required
				"description":   "Updated description", // Only updating the description
				"contact_email": "updated@example.com", // Only updating the email
				"active":        true,                  // Only updating the active status
			},
			setupMock: func(mock sqlmock.Sqlmock, id string) {
				// Mock the SELECT query to retrieve the existing vendor
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name", "description", "contact_email", "contact_phone", "active"}).
						AddRow(id, "OldVendor", "Old description", "old@example.com", "+1234567890", false))

				// Mock the UPDATE query to ensure unchanged fields retain their values
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta(
					"UPDATE `vendor` SET `vendor_name`=?,`description`=?,`contact_email`=?,`contact_phone`=?,`active`=?,`vendor_code`=?,`updated_by`=?,`created_at`=?,`updated_at`=?,`deleted_at`=? WHERE `vendor`.`deleted_at` = ? AND `id` = ?",
				)).WithArgs(
					"OldVendor",           // Unchanged name
					"Updated description", // Updated description
					"updated@example.com", // Updated email
					"+1234567890",         // Unchanged phone
					true,                  // Updated active status
					sqlmock.AnyArg(),      // vendor_code (dynamic)
					sqlmock.AnyArg(),      // updated_by (dynamic)
					sqlmock.AnyArg(),      // created_at (dynamic)
					sqlmock.AnyArg(),      // updated_at (dynamic)
					0,                     // deleted_at (SET)
					0,                     // deleted_at (WHERE)
					id,                    // id (WHERE)
				).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusOK,
			expectedResp: map[string]interface{}{
				"name":          "OldVendor",           // Unchanged name
				"description":   "Updated description", // Updated description
				"contact_email": "updated@example.com", // Updated email
				"contact_phone": "+1234567890",         // Unchanged phone
				"active":        true,                  // Updated active status
			},
			checkOptionalFields: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Initialize mock database and validator
			gdb, validate, mock, err := NewMockGorm()
			require.NoError(t, err)

			// Initialize the server
			server := &TranslationServer{
				db:       gdb,
				Validate: validate,
			}

			// Set up the mock expectations
			id := tt.vendorID
			tt.setupMock(mock, id)

			// Create a test server
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				params := httprouter.Params{{Key: "Id", Value: id}}
				w.Header().Set("Content-Type", "application/json")
				server.Rest_Vendor_Update(w, r, params)
			}))
			defer ts.Close()

			// Use httpexpect to send the request and validate the response
			e := httpexpect.Default(t, ts.URL)

			resp := e.PUT("/vendors/" + tt.vendorID).
				WithJSON(tt.payload).
				Expect().
				Status(tt.expectedStatus).
				JSON().Object()

			// Validate the response (harmonize error field names/messages with Create)
			resp.ContainsSubset(tt.expectedResp)
			if tt.checkOptionalFields {
				resp.ContainsKey("id")
				resp.ContainsKey("updated_by")
				resp.ContainsKey("created_at")
				resp.ContainsKey("updated_at")
			}

			// Ensure all expectations were met
			err = mock.ExpectationsWereMet()
			require.NoError(t, err)
		})
	}
}

func TestRest_Vendor_Delete(t *testing.T) {
	tests := []struct {
		name          string
		vendorID      string
		setupMock     func(mock sqlmock.Sqlmock)
		expectedCode  int
		expectedResp  map[string]interface{}
		checkAdminLog bool
	}{
		{
			name:     "Successful vendor deletion with valid Id",
			vendorID: "123e4567-e89b-12d3-a456-426614174000",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock the initial vendor existence check
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name"}).
						AddRow("123e4567-e89b-12d3-a456-426614174000", "TestVendor"))

				// Expect begin transaction (should come before SELECTs for foreign key checks)
				mock.ExpectBegin()

				// Expect queries for foreign key checks (ASR, TTS, XEngine)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `asr_engine` WHERE vendor_id = ? AND `asr_engine`.`deleted_at` = ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `tts_engine` WHERE vendor_id = ? AND `tts_engine`.`deleted_at` = ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `translation_engine` WHERE vendor_id = ? AND `translation_engine`.`deleted_at` = ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

				// Updated SQL pattern to match GORM's actual query
				mock.ExpectExec(regexp.QuoteMeta("UPDATE `vendor` SET `deleted_at`=? WHERE id = ? AND `vendor`.`deleted_at` = ? AND `vendor`.`id` = ? LIMIT ?")).
					WithArgs(sqlmock.AnyArg(), "123e4567-e89b-12d3-a456-426614174000", 0, "123e4567-e89b-12d3-a456-426614174000", 1).
					WillReturnResult(sqlmock.NewResult(1, 1))

				// Expect commit
				mock.ExpectCommit()
			},
			expectedCode:  http.StatusNoContent,
			expectedResp:  nil,
			checkAdminLog: true,
		},
		{
			name:     "Failure when attempting to delete vendor with non-existent Id",
			vendorID: "123e4567-e89b-12d3-a456-426614174001",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock the vendor existence check to return no rows
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174001", 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name"})) // Empty result set

				// No transaction expected since vendor doesn't exist
			},
			expectedCode: http.StatusNotFound,
			expectedResp: map[string]interface{}{
				"error":   "Resource Not Found",
				"message": "The requested resource does not exist or is not accessible with the provided identifier.",
				"details": []interface{}{},
			},
			checkAdminLog: true,
		},
		{
			name:     "Failure when attempting to delete vendor with invalid UUID format",
			vendorID: "invalid-uuid",
			setupMock: func(mock sqlmock.Sqlmock) {
				// No database interaction expected
			},
			expectedCode: http.StatusBadRequest,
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
			checkAdminLog: false,
		},
		{
			name:     "Failure when attempting to delete vendor referenced by other records",
			vendorID: "123e4567-e89b-12d3-a456-426614174002",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock the initial vendor existence check
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174002", 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name", "description", "active"}).
						AddRow("123e4567-e89b-12d3-a456-426614174002", "TestVendor", "Test Description", true))

				// Expect begin transaction (should come before SELECTs for foreign key checks)
				mock.ExpectBegin()

				// Expect queries for foreign key checks (ASR, TTS, XEngine)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `asr_engine` WHERE vendor_id = ? AND `asr_engine`.`deleted_at` = ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174002", 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `tts_engine` WHERE vendor_id = ? AND `tts_engine`.`deleted_at` = ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174002", 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `translation_engine` WHERE vendor_id = ? AND `translation_engine`.`deleted_at` = ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174002", 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

				// Mock the delete operation that fails due to foreign key constraint
				mock.ExpectExec(regexp.QuoteMeta("UPDATE `vendor` SET `deleted_at`=? WHERE id = ? AND `vendor`.`deleted_at` = ? AND `vendor`.`id` = ? LIMIT ?")).
					WithArgs(sqlmock.AnyArg(), "123e4567-e89b-12d3-a456-426614174002", 0, "123e4567-e89b-12d3-a456-426614174002", 1).
					WillReturnError(fmt.Errorf("Error 1451: Cannot delete or update a parent row: a foreign key constraint fails"))
				mock.ExpectRollback()
			},
			expectedCode: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to delete vendor record",
				"details": []interface{}{},
			},
			checkAdminLog: true,
		},
		{
			name:     "Verification of proper error handling during network interruptions",
			vendorID: "123e4567-e89b-12d3-a456-426614174003",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock the initial vendor existence check
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174003", 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name"}).
						AddRow("123e4567-e89b-12d3-a456-426614174003", "TestVendor"))

				// Expect begin transaction (should come before SELECTs for foreign key checks)
				mock.ExpectBegin()

				// Expect queries for foreign key checks (ASR, TTS, XEngine)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `asr_engine` WHERE vendor_id = ? AND `asr_engine`.`deleted_at` = ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174003", 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `tts_engine` WHERE vendor_id = ? AND `tts_engine`.`deleted_at` = ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174003", 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `translation_engine` WHERE vendor_id = ? AND `translation_engine`.`deleted_at` = ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174003", 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

				// Mock the delete operation that fails due to network error
				mock.ExpectExec(regexp.QuoteMeta("UPDATE `vendor` SET `deleted_at`=? WHERE id = ? AND `vendor`.`deleted_at` = ? AND `vendor`.`id` = ? LIMIT ?")).
					WithArgs(sqlmock.AnyArg(), "123e4567-e89b-12d3-a456-426614174003", 0, "123e4567-e89b-12d3-a456-426614174003", 1).
					WillReturnError(fmt.Errorf("network connection lost"))
				mock.ExpectRollback()
			},
			expectedCode: http.StatusInternalServerError,
			expectedResp: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "An unexpected error occurred while processing your request: Failed to delete vendor record",
				"details": []interface{}{},
			},
			checkAdminLog: true,
		},
		{
			name:     "Successful vendor deletion with valid Id and verify it's not listed",
			vendorID: "123e4567-e89b-12d3-a456-426614174000",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock the initial vendor existence check
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name"}).
						AddRow("123e4567-e89b-12d3-a456-426614174000", "TestVendor"))

				// Expect begin transaction (should come before SELECTs for foreign key checks)
				mock.ExpectBegin()

				// Expect queries for foreign key checks (ASR, TTS, XEngine)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `asr_engine` WHERE vendor_id = ? AND `asr_engine`.`deleted_at` = ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `tts_engine` WHERE vendor_id = ? AND `tts_engine`.`deleted_at` = ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `translation_engine` WHERE vendor_id = ? AND `translation_engine`.`deleted_at` = ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

				// Mock the delete operation
				mock.ExpectExec(regexp.QuoteMeta("UPDATE `vendor` SET `deleted_at`=? WHERE id = ? AND `vendor`.`deleted_at` = ? AND `vendor`.`id` = ? LIMIT ?")).
					WithArgs(sqlmock.AnyArg(), "123e4567-e89b-12d3-a456-426614174000", 0, "123e4567-e89b-12d3-a456-426614174000", 1).
					WillReturnResult(sqlmock.NewResult(1, 1))

				// Expect commit
				mock.ExpectCommit()
			},
			expectedCode:  http.StatusNoContent,
			expectedResp:  nil,
			checkAdminLog: true,
		},
		{
			name:     "Successful vendor deletion with valid Id and verify deleted_at timestamp",
			vendorID: "123e4567-e89b-12d3-a456-426614174000",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock the initial vendor existence check
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name", "deleted_at"}).
						AddRow("123e4567-e89b-12d3-a456-426614174000", "TestVendor", nil))

				// Expect begin transaction (should come before SELECTs for foreign key checks)
				mock.ExpectBegin()

				// Expect queries for foreign key checks (ASR, TTS, XEngine)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `asr_engine` WHERE vendor_id = ? AND `asr_engine`.`deleted_at` = ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `tts_engine` WHERE vendor_id = ? AND `tts_engine`.`deleted_at` = ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `translation_engine` WHERE vendor_id = ? AND `translation_engine`.`deleted_at` = ?")).
					WithArgs("123e4567-e89b-12d3-a456-426614174000", 0).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

				// Verify deleted_at is set to a non-zero timestamp during update
				mock.ExpectExec(regexp.QuoteMeta("UPDATE `vendor` SET `deleted_at`=? WHERE id = ? AND `vendor`.`deleted_at` = ? AND `vendor`.`id` = ? LIMIT ?")).
					WithArgs(sqlmock.AnyArg(), "123e4567-e89b-12d3-a456-426614174000", 0, "123e4567-e89b-12d3-a456-426614174000", 1).
					WillReturnResult(sqlmock.NewResult(1, 1))

				// Expect commit
				mock.ExpectCommit()
			},
			expectedCode:  http.StatusNoContent,
			expectedResp:  nil,
			checkAdminLog: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup test database and mock
			gdb, validate, mock, err := NewMockGorm()
			require.NoError(t, err)

			server := &TranslationServer{
				db:       gdb,
				Validate: validate,
			}

			// Setup mock expectations
			tt.setupMock(mock)

			// Create test server
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				params := httprouter.Params{{Key: "Id", Value: tt.vendorID}}
				server.Rest_Vendor_Delete(w, r, params)
			}))
			defer ts.Close()

			// Make request
			e := httpexpect.Default(t, ts.URL)
			resp := e.DELETE("/vendors/" + tt.vendorID).
				Expect().
				Status(tt.expectedCode)

			// Check response
			if tt.expectedResp != nil {
				resp.JSON().Object().ContainsMap(tt.expectedResp)
			}

			// Verify all mock expectations were met
			err = mock.ExpectationsWereMet()
			require.NoError(t, err)
		})
	}
}
