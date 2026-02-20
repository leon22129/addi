package XServer

import (
	XServerContext "Translator/XServer/Context"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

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

// successful creation
func TestRest_MessageProcessingLog_Create(t *testing.T) {
	en := en.New()
	uni := ut.New(en, en)
	validate := validator.New(validator.WithRequiredStructEnabled())
	trans, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(validate, trans)

	requestBody := MessageProcessingLogCreateRequest{
		MessageID:        "unique-id-123",
		MessageType:      "refresh_request",
		SystemName:       "system-A",
		ProcessingStatus: "received",
		RetryCount:       1,
		MaxRetries:       3,
	}

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `tbl_message_processing_log`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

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

	body, _ := json.Marshal(requestBody)
	mockContextData := &XServerContext.RequestContextData{
		RequestPath:      "/message_processing_log",
		UserEmailAddress: "system",
	}

	ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockContextData)
	req := httptest.NewRequest("POST", "/message_processing_log", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.Rest_MessageProcessingLog_Create(w, req, nil)
	assert.Equal(t, http.StatusCreated, w.Code)

}

// fail to create
func TestRest_MessageProcessingLog_Create_MissingRequiredFields(t *testing.T) {
	en := en.New()
	uni := ut.New(en, en)
	validate := validator.New(validator.WithRequiredStructEnabled())
	trans, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(validate, trans)

	requestBody := MessageProcessingLogCreateRequest{}

	db, _, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)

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

	body, _ := json.Marshal(requestBody)
	mockContextData := &XServerContext.RequestContextData{
		RequestPath:      "/message_processing_log",
		UserEmailAddress: "system",
	}

	ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockContextData)
	req := httptest.NewRequest("POST", "/message_processing_log", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.Rest_MessageProcessingLog_Create(w, req, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	fmt.Println(">>>>", w.Body.String())

	var got WebErrorResponse
	err = json.Unmarshal(w.Body.Bytes(), &got)
	require.NoError(t, err)
	assert.Equal(t, "Validation Failed", got.Error)
}

func TestRest_MessageProcessingLog_Get(t *testing.T) {
	id := uuid.New().String()

	en := en.New()
	uni := ut.New(en, en)
	validate := validator.New(validator.WithRequiredStructEnabled())
	trans, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(validate, trans)

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tbl_message_processing_log`")).
		WillReturnRows(sqlmock.NewRows([]string{"id", "message_id", "message_type", "system_name", "processing_status", "retry_count", "max_retries"}).
			AddRow(id, "message_id_1", "refresh_request", "system_name_1", "completed", 1, 3))
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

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

	mockContextData := &XServerContext.RequestContextData{
		RequestPath:      "/message_processing_log/" + id,
		UserEmailAddress: "system",
	}

	ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockContextData)
	req := httptest.NewRequest("GET", "/message_processing_log/"+id, nil)
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.Rest_MessageProcessingLog_Get(w, req, httprouter.Params{{Key: "Id", Value: id}})
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRest_MessageProcessingLog_Get_NotFound(t *testing.T) {
	id := uuid.New().String()

	en := en.New()
	uni := ut.New(en, en)
	validate := validator.New(validator.WithRequiredStructEnabled())
	trans, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(validate, trans)

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tbl_message_processing_log`")).
		WillReturnRows(sqlmock.NewRows([]string{"id", "message_id", "message_type", "system_name", "processing_status", "retry_count", "max_retries"}))
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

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

	mockContextData := &XServerContext.RequestContextData{
		RequestPath:      "/message_processing_log/" + id,
		UserEmailAddress: "system",
	}

	ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockContextData)
	req := httptest.NewRequest("GET", "/message_processing_log/"+id, nil)
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.Rest_MessageProcessingLog_Get(w, req, httprouter.Params{{Key: "Id", Value: id}})
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestRest_MessageProcessingLog_Delete(t *testing.T) {
	id := uuid.New().String()

	en := en.New()
	uni := ut.New(en, en)
	validate := validator.New(validator.WithRequiredStructEnabled())
	trans, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(validate, trans)

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tbl_message_processing_log`")).
		WillReturnRows(sqlmock.NewRows([]string{"id", "message_id", "message_type", "system_name", "processing_status", "retry_count", "max_retries"}).
			AddRow(id, "message_id_1", "refresh_request", "system_name_1", "completed", 1, 3))
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `tbl_message_processing_log`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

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

	mockContextData := &XServerContext.RequestContextData{
		RequestPath:      "/message_processing_log/" + id,
		UserEmailAddress: "system",
	}

	ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockContextData)
	req := httptest.NewRequest("DELETE", "/message_processing_log/"+id, nil)
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.Rest_MessageProcessingLog_Delete(w, req, httprouter.Params{{Key: "Id", Value: id}})
	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestRest_MessageProcessingLog_Update(t *testing.T) {
	id := uuid.New().String()

	en := en.New()
	uni := ut.New(en, en)
	validate := validator.New(validator.WithRequiredStructEnabled())
	trans, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(validate, trans)

	requestBody := MessageProcessingLogCreateRequest{
		MessageID:        "unique-id-123",
		MessageType:      "refresh_request",
		SystemName:       "system-A",
		ProcessingStatus: "completed",
		RetryCount:       1,
		MaxRetries:       3,
	}

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tbl_message_processing_log`")).
		WillReturnRows(sqlmock.NewRows([]string{"id", "message_id", "message_type", "system_name", "processing_status", "retry_count", "max_retries"}).
			AddRow(id, "message_id_1", "refresh_request", "system_name_1", "processing", 1, 3))
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `tbl_message_processing_log`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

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

	body, _ := json.Marshal(requestBody)
	mockContextData := &XServerContext.RequestContextData{
		RequestPath:      "/message_processing_log" + id,
		UserEmailAddress: "system",
	}

	ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockContextData)
	req := httptest.NewRequest("PUT", "/message_processing_log"+id, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.Rest_MessageProcessingLog_Update(w, req, httprouter.Params{{Key: "Id", Value: id}})
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRest_MessageProcessingLog_Update_InvalidStatusTransition(t *testing.T) {
	id := uuid.New().String()

	en := en.New()
	uni := ut.New(en, en)
	validate := validator.New(validator.WithRequiredStructEnabled())
	trans, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(validate, trans)

	requestBody := MessageProcessingLogCreateRequest{
		ProcessingStatus: "completed",
	}

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tbl_message_processing_log`")).
		WillReturnRows(sqlmock.NewRows([]string{"id", "message_id", "message_type", "system_name", "processing_status", "retry_count", "max_retries"}).
			AddRow(id, "message_id_1", "refresh_request", "system_name_1", "completed", 1, 3))
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `tbl_message_processing_log`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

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

	body, _ := json.Marshal(requestBody)
	mockContextData := &XServerContext.RequestContextData{
		RequestPath:      "/message_processing_log" + id,
		UserEmailAddress: "system",
	}

	ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockContextData)
	req := httptest.NewRequest("PUT", "/message_processing_log"+id, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.Rest_MessageProcessingLog_Update(w, req, httprouter.Params{{Key: "Id", Value: id}})
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRest_MessageProcessingLog_List(t *testing.T) {
	query := "?search.message_id.equals=message123"

	en := en.New()
	uni := ut.New(en, en)
	validate := validator.New(validator.WithRequiredStructEnabled())
	trans, _ := uni.GetTranslator("en")
	en_translations.RegisterDefaultTranslations(validate, trans)

	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `tbl_message_processing_log`")).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `tbl_message_processing_log`")).
		WillReturnRows(sqlmock.NewRows([]string{"message_id", "message_type", "system_name", "processing_status", "retry_count", "max_retries"}).
			AddRow("message_id_1", "refresh_request", "system_name_1", "processing", 1, 3))
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `tbl_message_processing_log`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `admin_logs`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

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

	mockContextData := &XServerContext.RequestContextData{
		RequestPath:      "/message_processing_log" + query,
		UserEmailAddress: "system",
	}

	ctx := context.WithValue(context.Background(), XServerContext.RequestContextKey, mockContextData)
	req := httptest.NewRequest("PUT", "/message_processing_log"+query, nil)
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.Rest_MessageProcessingLog_List(w, req, nil)
	assert.Equal(t, http.StatusOK, w.Code)
}
