package XServer

import (
	XServerContext "Translator/XServer/Context"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Test_Rest_TTSEngine_Create(t *testing.T) {
	vendorID := uuid.New().String()
	enLocale := en.New()
	uni := ut.New(enLocale, enLocale)
	validate := validator.New(validator.WithRequiredStructEnabled())
	trans, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(validate, trans)
	tests := []struct {
		name           string
		setupMock      func(sqlmock.Sqlmock)
		requestBody    map[string]interface{}
		expectedCode   int
		expectedResult interface{}
	}{
		{
			name: "Success with valid input",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs(vendorID, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name"}).AddRow(vendorID, "V1"))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `dialect` WHERE id = ? AND `dialect`.`deleted_at` = ? LIMIT ?")).
					WithArgs("EN-US", 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "dialect_name"}).AddRow("EN-US", "English US"))
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `tts_engine")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			requestBody: map[string]interface{}{
				"name":         "New Profile ID",
				"vendor_id":    vendorID,
				"dialect_code": "en-US",
				"vendor_model": "New Vendor Model",
				"gender":       "male",
			},
			expectedCode: http.StatusOK,
			expectedResult: TTSEngineResponse{
				TTSProfileName: "New Profile ID",
				VendorId:       vendorID,
				DialectCode:    "EN-US",
				VendorModel:    "New Vendor Model",
				Gender:         "male",
			},
		},
		{
			name:         "Missing Required Fields",
			setupMock:    func(mock sqlmock.Sqlmock) {},
			requestBody:  map[string]interface{}{},
			expectedCode: http.StatusBadRequest,
			expectedResult: WebErrorResponse{
				Error:   "Validation Failed",
				Message: "The request contains one or more invalid data. Please review the details for specific field validation errors.",
			},
		},
		{
			name: "Duplicate Entry",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? ORDER BY `vendor`.`id` LIMIT 1")).
					WithArgs(vendorID).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name"}).AddRow(vendorID, "V1"))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `dialect` WHERE id = ? ORDER BY `dialect`.`id` LIMIT 1")).
					WithArgs("EN-US").
					WillReturnRows(sqlmock.NewRows([]string{"id", "dialect_name"}).AddRow("EN-US", "English US"))
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `tts_engine")).
					WillReturnError(&mysqlDriver.MySQLError{Number: 1062})
				mock.ExpectRollback()
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			requestBody: map[string]interface{}{
				"name":         "New Profile ID",
				"vendor_id":    vendorID,
				"dialect_code": "en-US",
				"vendor_model": "New Vendor Model",
				"gender":       "male",
			},
			expectedCode: http.StatusBadRequest,
			expectedResult: WebErrorResponse{
				Error:   "Validation Failed",
				Message: "The request contains one or more invalid data. Please review the details for specific field validation errors.",
			},
		},
		{
			name:      "Invalid Field Formats",
			setupMock: func(mock sqlmock.Sqlmock) {},
			requestBody: map[string]interface{}{
				"name":         strings.Repeat("X", 65),
				"vendor_id":    "invalid_vendor_id",
				"dialect_code": strings.Repeat("Y", 11),
				"vendor_model": strings.Repeat("Z", 65),
				"gender":       "invalid_gender",
			},
			expectedCode: http.StatusBadRequest,
			expectedResult: WebErrorResponse{
				Error:   "Validation Failed",
				Message: "The request contains one or more invalid data. Please review the details for specific field validation errors.",
			},
		},
		{
			name: "Database Error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? ORDER BY `vendor`.`id` LIMIT 1")).
					WithArgs(vendorID).
					WillReturnError(fmt.Errorf("database is down"))
				mock.ExpectRollback()
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			requestBody: map[string]interface{}{
				"name":         "New Profile ID",
				"vendor_id":    vendorID,
				"dialect_code": "en-US",
				"vendor_model": "New Vendor Model",
				"gender":       "male",
			},
			expectedCode: http.StatusBadRequest,
			expectedResult: WebErrorResponse{
				Error:   "Validation Failed",
				Message: "The request contains one or more invalid data. Please review the details for specific field validation errors.",
			},
		},
	}

	for _, tt := range tests {
		tt := tt // capture range variable
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
			require.NoError(t, err)

			if tt.setupMock != nil {
				tt.setupMock(mock)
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

			// Convert requestBody to JSON
			bodyBytes, _ := json.Marshal(tt.requestBody)

			mockContextData := &XServerContext.RequestContextData{
				RequestPath:      "/tts-engine",
				UserEmailAddress: "system",
			}
			ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockContextData)
			req := httptest.NewRequest("POST", "/tts-engine", bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			req = req.WithContext(ctx)
			w := httptest.NewRecorder()

			handler.Rest_TTSEngine_Create(w, req, nil)

			assert.Equal(t, tt.expectedCode, w.Code)

			if tt.expectedCode == http.StatusOK {
				var res TTSEngineResponse
				err = json.Unmarshal(w.Body.Bytes(), &res)
				require.NoError(t, err)
				expected := tt.expectedResult.(TTSEngineResponse)
				assert.Equal(t, expected.TTSProfileName, res.TTSProfileName)
				assert.Equal(t, expected.VendorId, res.VendorId)
				assert.Equal(t, expected.DialectCode, res.DialectCode)
				assert.Equal(t, expected.VendorModel, res.VendorModel)
				assert.Equal(t, expected.Gender, res.Gender)
			} else {
				var res WebErrorResponse
				err = json.Unmarshal(w.Body.Bytes(), &res)
				require.NoError(t, err)
				expected := tt.expectedResult.(WebErrorResponse)
				assert.Equal(t, expected.Error, res.Error)
				assert.Equal(t, expected.Message, res.Message)
				if len(expected.Details) > 0 && len(res.Details) >= len(expected.Details) {
					for i := range expected.Details {
						assert.Equal(t, expected.Details[i].Field, res.Details[i].Field)
						assert.Equal(t, expected.Details[i].Message, res.Details[i].Message)
					}
				}
			}
		})
	}
}

func Test_Rest_TTSEngine_Update(t *testing.T) {
	id := uuid.New().String()
	vendorID := uuid.New().String()

	enLocale := en.New()
	uni := ut.New(enLocale, enLocale)
	validate := validator.New(validator.WithRequiredStructEnabled())
	trans, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(validate, trans)

	tests := []struct {
		name           string
		setupMock      func(sqlmock.Sqlmock)
		requestBody    map[string]interface{}
		expectedCode   int
		expectedResult interface{}
	}{
		{
			name: "Success with full update",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Mock GetRecordById call
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tts_engine` WHERE id = ? AND `tts_engine`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "tts_profile_name", "vendor_id", "dialect_code", "vendor_model", "gender"}).
						AddRow(id, "Old_Profile_ID", "old-vendor-id", "xx-XX", "Old_Vendor_Model", "male"))

				// Mock UpdateRecord transaction
				mock.ExpectBegin()
				// Vendor validation hook during update
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs(vendorID, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name"}).AddRow(vendorID, "V1"))
				// Dialect validation hook during update
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `dialect` WHERE id = ? AND `dialect`.`deleted_at` = ? LIMIT ?")).
					WithArgs("EN-US", 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "dialect_name"}).AddRow("EN-US", "English US"))
				mock.ExpectExec(regexp.QuoteMeta("UPDATE `tts_engine` SET")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()

				// Mock admin log transaction
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			requestBody: map[string]interface{}{
				"name":         "New Profile ID",
				"vendor_id":    vendorID,
				"dialect_code": "EN-US",
				"vendor_model": "New Vendor Model",
				"gender":       "male",
			},
			expectedCode: http.StatusOK,
			expectedResult: TTSEngineResponse{
				ID:             id,
				TTSProfileName: "New Profile ID",
				VendorId:       vendorID,
				DialectCode:    "EN-US",
				VendorModel:    "New Vendor Model",
				Gender:         "male",
			},
		},
		{
			name:      "Fail with invalid formats",
			setupMock: func(mock sqlmock.Sqlmock) {},
			requestBody: map[string]interface{}{
				"name":         strings.Repeat("X", 65),
				"vendor_id":    "invalid_uuid",
				"dialect_code": strings.Repeat("Y", 11),
				"vendor_model": strings.Repeat("Z", 65),
				"gender":       "invalid_gender",
			},
			expectedCode: http.StatusBadRequest,
			expectedResult: WebErrorResponse{
				Error:   "Validation Failed",
				Message: "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				Details: []WebErrorDetail{
					{Field: "name", Message: "name must have a maximum length of 64 characters"},
					{Field: "vendor_id", Message: "vendor_id must be a valid UUID"},
					{Field: "dialect_code", Message: "Invalid dialect code format. Please use the BCP 47 format (e.g., en-US, es-MX)."},
					{Field: "vendor_model", Message: "vendor_model must have a maximum length of 64 characters"},
					{Field: "gender", Message: "gender must be one of [male MALE female FEMALE neutral NEUTRAL]"},
				},
			},
		},
		{
			name: "Fail with non-existing vendor",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tts_engine` WHERE id = ? AND `tts_engine`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "tts_profile_name", "vendor_id", "dialect_code", "vendor_model", "gender"}).
						AddRow(id, "Old_Profile_ID", uuid.New().String(), "xx-XX", "Old_Vendor_Model", "male"))
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs(vendorID, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name"}))
				mock.ExpectRollback()
			},
			requestBody: map[string]interface{}{
				"vendor_id": vendorID,
			},
			expectedCode: http.StatusBadRequest,
			expectedResult: WebErrorResponse{
				Error:   "Validation Failed",
				Message: "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				Details: []WebErrorDetail{
					{Field: "vendor_id", Message: fmt.Sprintf("vendor with id '%s' does not exist", vendorID)},
				},
			},
		},
		{
			name: "Fail with non-existing record",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tts_engine` WHERE id = ? AND `tts_engine`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "tts_profile_name", "vendor_id", "dialect_code", "vendor_model", "gender"}))
			},
			requestBody: map[string]interface{}{
				"name": "New Profile ID",
			},
			expectedCode: http.StatusNotFound,
			expectedResult: WebErrorResponse{
				Error:   "Resource Not Found",
				Message: "The requested resource does not exist or is not accessible with the provided identifier.",
			},
		},
		{
			name: "Fail with empty field",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tts_engine` WHERE id = ? AND `tts_engine`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "tts_profile_name", "vendor_id", "dialect_code", "vendor_model", "gender"}).
						AddRow(id, "Old_Profile_ID", vendorID, "xx-XX", "Old_Vendor_Model", "male"))
				mock.ExpectBegin()
				mock.ExpectRollback()
			},
			requestBody: map[string]interface{}{
				"name": "",
			},
			expectedCode: http.StatusBadRequest,
			expectedResult: WebErrorResponse{
				Error:   "Validation Failed",
				Message: "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				Details: []WebErrorDetail{
					{Field: "name", Message: "name must have a minimum length of 1 characters"},
				},
			},
		},
		{
			name: "Fail with database error",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tts_engine` WHERE id = ? AND `tts_engine`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnError(fmt.Errorf("database is down"))
			},
			requestBody: map[string]interface{}{
				"name": "New Profile ID",
			},
			expectedCode: http.StatusInternalServerError,
			expectedResult: WebErrorResponse{
				Error:   "Internal Server Error",
				Message: "An unexpected error occurred while processing your request: Failed to update tts-engine record",
			},
		},
		{
			name: "Fail with duplicate entry",
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tts_engine` WHERE id = ? AND `tts_engine`.`deleted_at` = ? LIMIT ?")).
					WithArgs(id, 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "tts_profile_name", "vendor_id", "dialect_code", "vendor_model", "gender"}).
						AddRow(id, "Old_Profile_ID", vendorID, "xx-XX", "Old_Vendor_Model", "male"))
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `vendor` WHERE id = ? AND `vendor`.`deleted_at` = ? LIMIT ?")).
					WithArgs(sqlmock.AnyArg(), 0, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "vendor_name"}).AddRow(uuid.New().String(), "V1"))
				mock.ExpectExec(regexp.QuoteMeta("UPDATE `tts_engine` SET ")).
					WillReturnError(&mysqlDriver.MySQLError{Number: 1062})
				mock.ExpectRollback()
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs")).WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			requestBody: map[string]interface{}{
				"name":         "New Profile ID",
				"vendor_id":    uuid.New().String(),
				"dialect_code": "en-US",
				"vendor_model": "New Vendor Model",
				"gender":       "male",
			},
			expectedCode: http.StatusBadRequest,
			expectedResult: WebErrorResponse{
				Error:   "Validation Failed",
				Message: "The request contains one or more invalid data. Please review the details for specific field validation errors.",
			},
		},
	}

	for _, tt := range tests {
		tt := tt // capture range variable
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
			require.NoError(t, err)

			if tt.setupMock != nil {
				tt.setupMock(mock)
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

			// Convert requestBody to JSON
			bodyBytes, _ := json.Marshal(tt.requestBody)

			mockContextData := &XServerContext.RequestContextData{
				RequestPath:      "/tts-engine",
				UserEmailAddress: "system",
			}
			ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockContextData)

			req := httptest.NewRequest("PUT", "/tts-engine/"+id, bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			req = req.WithContext(ctx)
			w := httptest.NewRecorder()

			handler.Rest_TTSEngine_Update(w, req, httprouter.Params{{Key: "Id", Value: id}})

			assert.Equal(t, tt.expectedCode, w.Code)

			if tt.expectedCode == http.StatusOK {
				var res TTSEngineResponse
				err = json.Unmarshal(w.Body.Bytes(), &res)
				require.NoError(t, err)
				expected := tt.expectedResult.(TTSEngineResponse)
				assert.Equal(t, expected.ID, res.ID)
				assert.Equal(t, expected.TTSProfileName, res.TTSProfileName)
				assert.Equal(t, expected.VendorId, res.VendorId)
				assert.Equal(t, expected.DialectCode, res.DialectCode)
				assert.Equal(t, expected.VendorModel, res.VendorModel)
				assert.Equal(t, expected.Gender, res.Gender)
			} else {
				var res WebErrorResponse
				err = json.Unmarshal(w.Body.Bytes(), &res)
				require.NoError(t, err)
				expected := tt.expectedResult.(WebErrorResponse)
				assert.Equal(t, expected.Error, res.Error)
				assert.Equal(t, expected.Message, res.Message)
				if len(expected.Details) > 0 && len(res.Details) >= len(expected.Details) {
					for i := range expected.Details {
						assert.Equal(t, expected.Details[i].Field, res.Details[i].Field)
						assert.Equal(t, expected.Details[i].Message, res.Details[i].Message)
					}
				}
			}
		})
	}

	for _, tt := range tests {
		tt := tt // capture range variable
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
			require.NoError(t, err)

			if tt.setupMock != nil {
				tt.setupMock(mock)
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

			// Convert requestBody to JSON
			bodyBytes, _ := json.Marshal(tt.requestBody)

			mockContextData := &XServerContext.RequestContextData{
				RequestPath:      "/tts-engine",
				UserEmailAddress: "system",
			}
			ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockContextData)

			req := httptest.NewRequest("PUT", "/tts-engine/"+id, bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			req = req.WithContext(ctx)
			w := httptest.NewRecorder()

			handler.Rest_TTSEngine_Update(w, req, httprouter.Params{{Key: "Id", Value: id}})

			assert.Equal(t, tt.expectedCode, w.Code)

			if tt.expectedCode == http.StatusOK {
				var res TTSEngineResponse
				err = json.Unmarshal(w.Body.Bytes(), &res)
				require.NoError(t, err)
				expected := tt.expectedResult.(TTSEngineResponse)
				assert.Equal(t, expected.ID, res.ID)
				assert.Equal(t, expected.TTSProfileName, res.TTSProfileName)
				assert.Equal(t, expected.VendorId, res.VendorId)
				assert.Equal(t, expected.DialectCode, res.DialectCode)
				assert.Equal(t, expected.VendorModel, res.VendorModel)
				assert.Equal(t, expected.Gender, res.Gender)
			} else {
				var res WebErrorResponse
				err = json.Unmarshal(w.Body.Bytes(), &res)
				require.NoError(t, err)
				expected := tt.expectedResult.(WebErrorResponse)
				assert.Equal(t, expected.Error, res.Error)
				assert.Equal(t, expected.Message, res.Message)
				if len(expected.Details) > 0 && len(res.Details) >= len(expected.Details) {
					for i := range expected.Details {
						assert.Equal(t, expected.Details[i].Field, res.Details[i].Field)
						assert.Equal(t, expected.Details[i].Message, res.Details[i].Message)
					}
				}
			}
		})
	}
}

func Test_Rest_TTSEngine_Delete(t *testing.T) {
	en := en.New()
	uni := ut.New(en, en)
	validate := validator.New(validator.WithRequiredStructEnabled())
	trans, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(validate, trans)

	tests := []struct {
		name           string
		id             string
		mockSetup      func(sqlmock.Sqlmock)
		expectedStatus int
		expectedBody   *WebErrorResponse
	}{
		{
			name: "Success - Delete TTS Engine",
			id:   uuid.New().String(),
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tts_engine`")).
					WillReturnRows(sqlmock.NewRows([]string{"id", "tts_profile_name"}).AddRow("1", "P1"))
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `language_map`")).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectExec(regexp.QuoteMeta("UPDATE `tts_engine` SET `deleted_at`=?")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusNoContent,
			expectedBody:   nil,
		},
		{
			name:           "Failed - Invalid UUID",
			id:             "invalid_id",
			mockSetup:      func(mock sqlmock.Sqlmock) {},
			expectedStatus: http.StatusBadRequest,
			expectedBody: &WebErrorResponse{
				Error:   "Validation Failed",
				Message: "The request contains one or more invalid data. Please review the details for specific field validation errors.",
				Details: []WebErrorDetail{{Field: "id", Message: "id must be a valid UUID"}},
			},
		},
		{
			name: "Failed - Non-existing record",
			id:   uuid.New().String(),
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tts_engine`")).
					WillReturnRows(sqlmock.NewRows([]string{"id", "tts_profile_name"}))
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusNotFound,
			expectedBody: &WebErrorResponse{
				Error:   "Resource Not Found",
				Message: "The requested resource does not exist or is not accessible with the provided identifier.",
			},
		},
		{
			name: "Failed - Referenced by other records",
			id:   uuid.New().String(),
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tts_engine`")).
					WillReturnRows(sqlmock.NewRows([]string{"id", "tts_profile_name"}).AddRow("1", "P1"))
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `language_map`")).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
				mock.ExpectRollback()
				mock.ExpectBegin()
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs`")).
					WillReturnResult(sqlmock.NewResult(1, 1))
				mock.ExpectCommit()
			},
			expectedStatus: http.StatusConflict,
			expectedBody: &WebErrorResponse{
				Error:   "Conflict Error",
				Message: "foreign key violation: TTSProfile 'P1' is referenced by 1 LanguageMap(s)",
			},
		},
		{
			name: "Failed - DB Failure",
			id:   uuid.New().String(),
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tts_engine`")).
					WillReturnError(errors.New("database failure"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody: &WebErrorResponse{
				Error:   "Internal Server Error",
				Message: "An unexpected error occurred while processing your request: Failed to delete TTS engine record",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
			require.NoError(t, err)
			if tt.mockSetup != nil {
				tt.mockSetup(mock)
			}

			dialector := mysql.New(mysql.Config{Conn: db, SkipInitializeWithVersion: true})
			gdb, err := gorm.Open(dialector, &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
			require.NoError(t, err)

			handler := &TranslationServer{db: gdb, Validate: validate, ValidateTrans: trans}
			handler.ValidatorSetup()

			mockContextData := &XServerContext.RequestContextData{RequestPath: "/tts-engine", UserEmailAddress: "system"}
			ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockContextData)
			req := httptest.NewRequest("DELETE", "/tts-engine/"+tt.id, nil).WithContext(ctx)
			w := httptest.NewRecorder()

			handler.Rest_TTSEngine_Delete(w, req, httprouter.Params{{Key: "Id", Value: tt.id}})
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedBody != nil {
				var got WebErrorResponse
				err := json.Unmarshal(w.Body.Bytes(), &got)
				require.NoError(t, err)
				assert.Equal(t, tt.expectedBody.Error, got.Error)
				assert.Equal(t, tt.expectedBody.Message, got.Message)
				for i := range tt.expectedBody.Details {
					assert.Equal(t, tt.expectedBody.Details[i], got.Details[i])
				}
			}
		})
	}
}

func Test_Rest_TTSEngine_List(t *testing.T) {
	tests := []struct {
		name           string
		query          string
		mockSetup      func(mock sqlmock.Sqlmock)
		expectedStatus int
		expectedResult *WebListResponse
		expectedError  *WebErrorResponse
	}{
		{
			name:  "No filters",
			query: "",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `tts_engine`")).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tts_engine`")).
					WillReturnRows(sqlmock.NewRows([]string{"id", "tts_profile_name", "vendor_id", "dialect_code", "vendor_model", "gender"}).
						AddRow("uuid-1", "profile123", "vendor-uuid-1", "en-US", "neural-voice-v1", "female").
						AddRow("uuid-2", "profile456", "vendor-uuid-2", "fr-FR", "neural-voice-v2", "male"))
			},
			expectedStatus: 200,
			expectedResult: &WebListResponse{
				Total: 2, Limit: 10, Page: 1,
				Data: []TTSEngineResponse{
					{ID: "uuid-1", TTSProfileName: "profile123", VendorId: "vendor-uuid-1", DialectCode: "en-US", VendorModel: "neural-voice-v1", Gender: "female"},
					{ID: "uuid-2", TTSProfileName: "profile456", VendorId: "vendor-uuid-2", DialectCode: "fr-FR", VendorModel: "neural-voice-v2", Gender: "male"},
				},
			},
		},
		{
			name:  "With filters, order, pagination",
			query: "?search.tts_profile_name.equals=profile123&search.dialect_code.contains=en&gender.equals=female&orderby.updated_at.asc=true&limit=1&page=2",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `tts_engine`")).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tts_engine` WHERE tts_profile_name = ? AND dialect_code LIKE ? AND `tts_engine`.`deleted_at` = ? ORDER BY updated_at ASC LIMIT ? OFFSET ?")).
					WithArgs("profile123", `%en%`, 0, 1, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "tts_profile_name", "vendor_id", "dialect_code", "vendor_model", "gender"}).
						AddRow("uuid-1", "profile123", "vendor-uuid-1", "en-US", "neural-voice-v1", "female"))
			},
			expectedStatus: 200,
			expectedResult: &WebListResponse{
				Total: 1, Limit: 1, Page: 2,
				Data: []TTSEngineResponse{
					{ID: "uuid-1", TTSProfileName: "profile123", VendorId: "vendor-uuid-1", DialectCode: "en-US", VendorModel: "neural-voice-v1", Gender: "female"},
				},
			},
		},
		{
			name:           "Invalid search parameter",
			query:          "?search.profile.equals=profile123",
			mockSetup:      func(mock sqlmock.Sqlmock) {},
			expectedStatus: 400,
			expectedError: &WebErrorResponse{
				Error:   "Malformed Request",
				Message: "Unable to process your request due to malformed data: column not allowed: search on field 'profile' is not permitted",
			},
		},
		{
			name:  "Empty result set",
			query: "",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `tts_engine`")).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tts_engine`")).
					WillReturnRows(sqlmock.NewRows([]string{"id", "tts_profile_name", "vendor_id", "dialect_code", "vendor_model", "gender"}))
			},
			expectedStatus: 200,
			expectedResult: &WebListResponse{
				Total: 0, Limit: 10, Page: 1,
				Data: []TTSEngineResponse{},
			},
		},
		{
			name:  "Database failure",
			query: "",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `tts_engine`")).
					WillReturnError(fmt.Errorf("database is down"))
			},
			expectedStatus: 500,
			expectedError: &WebErrorResponse{
				Error:   "Internal Server Error",
				Message: "An unexpected error occurred while processing your request: Failed to list TTS engine records",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
			require.NoError(t, err)

			dialector := mysql.New(mysql.Config{
				Conn:                      db,
				SkipInitializeWithVersion: true,
			})
			gdb, err := gorm.Open(dialector, &gorm.Config{
				Logger: logger.Default.LogMode(logger.Silent),
			})
			require.NoError(t, err)

			handler := &TranslationServer{db: gdb}

			if tt.mockSetup != nil {
				tt.mockSetup(mock)
			}

			req := httptest.NewRequest("GET", "/tts-engine/"+tt.query, nil)
			w := httptest.NewRecorder()
			handler.Rest_TTSEngine_List(w, req, nil)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedResult != nil {
				var res WebListResponse
				err = json.Unmarshal(w.Body.Bytes(), &res)
				require.NoError(t, err)
				assert.Equal(t, tt.expectedResult.Total, res.Total)
				assert.Equal(t, tt.expectedResult.Limit, res.Limit)
				assert.Equal(t, tt.expectedResult.Page, res.Page)

				var actualTTSEngines, expectedTTSEngines []TTSEngineResponse
				dataBytes, err := json.Marshal(res.Data)
				require.NoError(t, err)
				err = json.Unmarshal(dataBytes, &actualTTSEngines)
				require.NoError(t, err)

				dataBytes, err = json.Marshal(tt.expectedResult.Data)
				require.NoError(t, err)
				err = json.Unmarshal(dataBytes, &expectedTTSEngines)
				require.NoError(t, err)

				for i := range len(actualTTSEngines) {
					assert.Equal(t, expectedTTSEngines[i].ID, actualTTSEngines[i].ID)
					assert.Equal(t, expectedTTSEngines[i].TTSProfileName, actualTTSEngines[i].TTSProfileName)
					assert.Equal(t, expectedTTSEngines[i].VendorId, actualTTSEngines[i].VendorId)
					assert.Equal(t, expectedTTSEngines[i].DialectCode, actualTTSEngines[i].DialectCode)
					assert.Equal(t, expectedTTSEngines[i].VendorModel, actualTTSEngines[i].VendorModel)
					assert.Equal(t, expectedTTSEngines[i].Gender, actualTTSEngines[i].Gender)
				}
			}

			if tt.expectedError != nil {
				var errRes WebErrorResponse
				err = json.Unmarshal(w.Body.Bytes(), &errRes)
				require.NoError(t, err)
				assert.Equal(t, tt.expectedError.Error, errRes.Error)
				assert.Equal(t, tt.expectedError.Message, errRes.Message)
			}
		})
	}
}
