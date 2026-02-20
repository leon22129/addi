package XServer

import (
	"Translator/XSERVICE/CONFIG"
	XServerContext "Translator/XServer/Context"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
	"github.com/google/uuid"
	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestRest_Refresh_Row(t *testing.T) {
	en := en.New()
	uni := ut.New(en, en)
	validate := validator.New(validator.WithRequiredStructEnabled())
	trans, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(validate, trans)

	type testCase struct {
		name           string
		requestBody    RowRefreshRequest
		expectedCode   int
		expectedResult interface{}
		setupMock      func(sqlmock.Sqlmock)
	}

	tests := []testCase{
		{
			name: "Success with valid input",
			requestBody: RowRefreshRequest{
				TableName: "vendor",
				Action:    "CREATE",
				RowData: map[string]interface{}{
					"vendor_name": "New Vendor",
					"active":      true,
					"vendor_code": "NEWV001",
				},
			},
			expectedCode: http.StatusCreated,
			expectedResult: RowRefreshResponse{
				RequestType: string(CONFIG.RowRequest),
				Action:      "CREATE",
				TableName:   "vendor",
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `tbl_refresh_requests`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
		},
		{
			name:         "Validation error for missing fields",
			requestBody:  RowRefreshRequest{},
			expectedCode: http.StatusBadRequest,
			expectedResult: WebErrorResponse{
				Error:   "Validation Failed",
				Message: "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				Details: []WebErrorDetail{
					{Field: "table_name", Message: "table_name is a required field"},
					{Field: "action", Message: "action is a required field"},
					{Field: "row_data", Message: "row_data is a required field"},
				},
			},
		},
		{
			name: "Validation error for invalid field values",
			requestBody: RowRefreshRequest{
				TableName: string(bytes.Repeat([]byte("A"), 256)),
				Action:    "INVALID ACTION",
				RowData:   nil,
			},
			expectedCode: http.StatusBadRequest,
			expectedResult: WebErrorResponse{
				Error:   "Validation Failed",
				Message: "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				Details: []WebErrorDetail{
					{Field: "table_name", Message: "table_name must have a maximum length of 255 characters"},
					{Field: "action", Message: "action must be one of [CREATE UPDATE DELETE]"},
					{Field: "row_data", Message: "row_data is a required field"},
				},
			},
		},
		{
			name: "Hook validation failure (invalid table)",
			requestBody: RowRefreshRequest{
				TableName: "invalid table",
				Action:    "CREATE",
				RowData: map[string]interface{}{
					"vendor_name": "New Vendor",
					"active":      true,
					"vendor_code": "NEWV001",
				},
			},
			expectedCode: http.StatusBadRequest,
			expectedResult: WebErrorResponse{
				Error:   "Validation Failed",
				Message: "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				Details: []WebErrorDetail{
					{Field: "table_name", Message: "'invalid table' is not valid"},
				},
			},
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectRollback()
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
			require.NoError(t, err)

			if tc.setupMock != nil {
				tc.setupMock(mock)
			}

			dialector := mysql.New(mysql.Config{
				Conn:                      db,
				SkipInitializeWithVersion: true,
			})
			gdb, err := gorm.Open(dialector, &gorm.Config{
				Logger: logger.Default.LogMode(logger.Silent),
			})
			require.NoError(t, err)

			handler := &TranslationServer{
				db:            gdb,
				Validate:      validate,
				ValidateTrans: trans,
			}
			handler.ValidatorSetup()

			body, _ := json.Marshal(tc.requestBody)
			mockContextData := &XServerContext.RequestContextData{
				RequestPath:      "/refresh/row",
				UserEmailAddress: "system",
			}

			ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockContextData)

			req := httptest.NewRequest("POST", "/refresh/row", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req = req.WithContext(ctx)
			w := httptest.NewRecorder()

			handler.Rest_Refresh_Row(w, req, nil)

			assert.Equal(t, tc.expectedCode, w.Code)

			if tc.expectedCode == http.StatusCreated {
				var res RowRefreshResponse
				err = json.Unmarshal(w.Body.Bytes(), &res)
				require.NoError(t, err)
				assert.Equal(t, tc.expectedResult.(RowRefreshResponse).Action, res.Action)
				assert.Equal(t, tc.expectedResult.(RowRefreshResponse).TableName, res.TableName)
				assert.Equal(t, tc.expectedResult.(RowRefreshResponse).RequestType, res.RequestType)
			} else {
				var res WebErrorResponse
				err = json.Unmarshal(w.Body.Bytes(), &res)
				require.NoError(t, err)
				assert.Equal(t, tc.expectedResult, res)
			}
		})
	}
}

func TestRest_Refresh_Table(t *testing.T) {
	en := en.New()
	uni := ut.New(en, en)
	validate := validator.New(validator.WithRequiredStructEnabled())
	trans, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(validate, trans)

	type testCase struct {
		name           string
		reqBody        TableRefreshRequest
		expectedCode   int
		expectedResult interface{}
		mockSetup      func(sqlmock.Sqlmock)
	}

	tests := []testCase{
		{
			name: "Success with valid table name",
			reqBody: TableRefreshRequest{
				TableName: "vendor",
			},
			expectedCode: http.StatusCreated,
			expectedResult: TableRefreshResponse{
				RequestType: string(CONFIG.TableRequest),
				TableName:   "vendor",
			},
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `tbl_refresh_requests`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()

				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
		},
		{
			name:         "Validation error – missing table_name",
			reqBody:      TableRefreshRequest{},
			expectedCode: http.StatusBadRequest,
			expectedResult: WebErrorResponse{
				Error:   "Validation Failed",
				Message: "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				Details: []WebErrorDetail{
					{Field: "table_name", Message: "table_name is a required field"},
				},
			},
		},
		{
			name: "Validation error – whitespace-only table_name",
			reqBody: TableRefreshRequest{
				TableName: "        ",
			},
			expectedCode: http.StatusBadRequest,
			expectedResult: WebErrorResponse{
				Error:   "Validation Failed",
				Message: "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				Details: []WebErrorDetail{
					{Field: "table_name", Message: "table_name must have a minimum length of 1 characters"},
				},
			},
		},
		{
			name: "Hook validation error – invalid table name",
			reqBody: TableRefreshRequest{
				TableName: "INVALID TABLENAME",
			},
			expectedCode: http.StatusBadRequest,
			expectedResult: WebErrorResponse{
				Error:   "Validation Failed",
				Message: "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				Details: []WebErrorDetail{
					{Field: "table_name", Message: "'INVALID TABLENAME' is not valid"},
				},
			},
			mockSetup: func(m sqlmock.Sqlmock) {
				m.ExpectBegin()
				m.ExpectRollback()
				m.ExpectBegin()
				m.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				m.ExpectCommit()
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
			require.NoError(t, err)

			if tc.mockSetup != nil {
				tc.mockSetup(mock)
			}

			gdb, err := gorm.Open(mysql.New(mysql.Config{
				Conn:                      db,
				SkipInitializeWithVersion: true,
			}), &gorm.Config{
				Logger: logger.Default.LogMode(logger.Silent),
			})
			require.NoError(t, err)

			handler := &TranslationServer{
				db:            gdb,
				Validate:      validate,
				ValidateTrans: trans,
			}
			handler.ValidatorSetup()

			body, _ := json.Marshal(tc.reqBody)
			mockCtx := &XServerContext.RequestContextData{
				RequestPath:      "/refresh/table",
				UserEmailAddress: "system",
			}
			ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockCtx)

			req := httptest.NewRequest("POST", "/refresh/table", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req = req.WithContext(ctx)
			w := httptest.NewRecorder()

			handler.Rest_Refresh_Table(w, req, nil)

			assert.Equal(t, tc.expectedCode, w.Code)

			if tc.expectedCode == http.StatusCreated {
				var res TableRefreshResponse
				err = json.Unmarshal(w.Body.Bytes(), &res)
				require.NoError(t, err)
				assert.Equal(t, tc.expectedResult.(TableRefreshResponse).TableName, res.TableName)
				assert.Equal(t, tc.expectedResult.(TableRefreshResponse).RequestType, res.RequestType)
			} else {
				var res WebErrorResponse
				err = json.Unmarshal(w.Body.Bytes(), &res)
				require.NoError(t, err)
				assert.Equal(t, tc.expectedResult, res)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRest_Refresh_Status(t *testing.T) {
	en := en.New()
	uni := ut.New(en, en)
	validate := validator.New(validator.WithRequiredStructEnabled())
	trans, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(validate, trans)

	type testCase struct {
		name            string
		reqID           string
		setupDBMock     func(sqlmock.Sqlmock, string, time.Time)
		expectedStatus  int
		expectedSuccess *RefreshStatusResponse
		expectedError   *WebErrorResponse
	}

	cases := []testCase{
		{
			name:  "success to retrieve row refresh request",
			reqID: uuid.New().String(),
			setupDBMock: func(m sqlmock.Sqlmock, id string, ts time.Time) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tbl_refresh_requests`")).
					WillReturnRows(sqlmock.NewRows([]string{"id", "request_type", "action", "table_name", "request_timestamp", "updated_by", "created_at", "updated_at", "pubsub_topic", "pubsub_message_id", "pubsub_published_at", "pubsub_status", "pubsub_error_message", "retry_count"}).
						AddRow(id, "row", "CREATE", "table-1", ts, "user1", ts, ts, "projects/test-project/topics/test-topic", "test-message-id", ts, "pending", "", 0))
			},
			expectedStatus: http.StatusOK,
			expectedSuccess: &RefreshStatusResponse{
				RequestType:        "row",
				Action:             "CREATE",
				TableName:          "table-1",
				UpdatedBy:          "user1",
				PubSubTopic:        "projects/test-project/topics/test-topic",
				PubSubMessageID:    "test-message-id",
				PubSubStatus:       "pending",
				PubSubErrorMessage: "",
				RetryCount:         0,
			},
		},
		{
			name:  "success to retrieve table refresh request",
			reqID: uuid.New().String(),
			setupDBMock: func(m sqlmock.Sqlmock, id string, ts time.Time) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tbl_refresh_requests`")).
					WillReturnRows(sqlmock.NewRows([]string{"id", "request_type", "action", "table_name", "request_timestamp", "updated_by", "created_at", "updated_at", "pubsub_topic", "pubsub_message_id", "pubsub_published_at", "pubsub_status", "pubsub_error_message", "retry_count"}).
						AddRow(id, "table", "", "table-1", ts, "user1", ts, ts, "projects/test-project/topics/test-topic", "test-message-id", ts, "pending", "", 0))
			},
			expectedStatus: http.StatusOK,
			expectedSuccess: &RefreshStatusResponse{
				RequestType:        "table",
				TableName:          "table-1",
				UpdatedBy:          "user1",
				PubSubTopic:        "projects/test-project/topics/test-topic",
				PubSubMessageID:    "test-message-id",
				PubSubStatus:       "pending",
				PubSubErrorMessage: "",
				RetryCount:         0,
			},
		},
		{
			name:  "fail to retrieve with 404 error",
			reqID: uuid.New().String(),
			setupDBMock: func(m sqlmock.Sqlmock, id string, ts time.Time) {
				m.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tbl_refresh_requests`")).
					WillReturnRows(sqlmock.NewRows([]string{"id", "request_type", "action", "table_name", "request_timestamp", "updated_by", "created_at", "updated_at", "pubsub_topic", "pubsub_message_id", "pubsub_published_at", "pubsub_status", "pubsub_error_message", "retry_count"}))
			},
			expectedStatus: http.StatusNotFound,
			expectedError: &WebErrorResponse{
				Error:   "Resource Not Found",
				Message: "The requested resource does not exist or is not accessible with the provided identifier.",
				Details: []WebErrorDetail{},
			},
		},
		{
			name:           "fail to retrieve with invalid uuid",
			reqID:          "invalid-uuid",
			setupDBMock:    func(m sqlmock.Sqlmock, id string, ts time.Time) {},
			expectedStatus: http.StatusBadRequest,
			expectedError: &WebErrorResponse{
				Error:   "Validation Failed",
				Message: "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				Details: []WebErrorDetail{{Field: "id", Message: "id must be a valid UUID"}},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			timestamp := time.Now().UTC()

			id := tc.reqID
			if id == "" {
				id = uuid.New().String()
			}

			db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
			require.NoError(t, err)
			if tc.setupDBMock != nil {
				tc.setupDBMock(mock, id, timestamp)
			}

			gdb, err := gorm.Open(mysql.New(mysql.Config{
				Conn:                      db,
				SkipInitializeWithVersion: true,
			}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
			require.NoError(t, err)

			srv := &TranslationServer{db: gdb, Validate: validate, ValidateTrans: trans}
			srv.ValidatorSetup()

			mockCtx := &XServerContext.RequestContextData{
				RequestPath:      "/refresh/status/" + id,
				UserEmailAddress: "system",
			}
			ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockCtx)

			req := httptest.NewRequest("GET", "/refresh/status"+id, nil).WithContext(ctx)
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			srv.Rest_Refresh_Status(w, req, httprouter.Params{{Key: "Id", Value: id}})

			assert.Equal(t, tc.expectedStatus, w.Code)

			if tc.expectedStatus == http.StatusOK {
				var got RefreshStatusResponse
				err = json.Unmarshal(w.Body.Bytes(), &got)
				require.NoError(t, err)

				exp := *tc.expectedSuccess
				exp.ID = id
				exp.RequestTimestamp = timestamp
				exp.CreatedAt = timestamp
				exp.UpdatedAt = timestamp
				exp.PubSubPublishedAt = timestamp

				assert.Equal(t, exp.ID, got.ID)
				assert.Equal(t, exp.RequestType, got.RequestType)
				assert.Equal(t, exp.Action, got.Action)
				assert.Equal(t, exp.TableName, got.TableName)
				assert.Equal(t, exp.UpdatedBy, got.UpdatedBy)
				assert.WithinDuration(t, exp.RequestTimestamp, got.RequestTimestamp, time.Millisecond)
				assert.WithinDuration(t, exp.CreatedAt, got.CreatedAt, time.Millisecond)
				assert.WithinDuration(t, exp.UpdatedAt, got.UpdatedAt, time.Millisecond)

				// Assert PubSub fields
				assert.Equal(t, exp.PubSubTopic, got.PubSubTopic)
				assert.Equal(t, exp.PubSubMessageID, got.PubSubMessageID)
				assert.Equal(t, exp.PubSubStatus, got.PubSubStatus)
				assert.Equal(t, exp.PubSubErrorMessage, got.PubSubErrorMessage)
				assert.Equal(t, exp.RetryCount, got.RetryCount)
				assert.WithinDuration(t, exp.PubSubPublishedAt, got.PubSubPublishedAt, time.Millisecond)
			} else {
				var got WebErrorResponse
				err = json.Unmarshal(w.Body.Bytes(), &got)
				require.NoError(t, err)
				assert.Equal(t, *tc.expectedError, got)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
