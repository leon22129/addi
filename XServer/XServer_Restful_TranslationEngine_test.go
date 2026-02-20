package XServer

import (
	"Translator/XSERVICE/CONFIG"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	// validator / i18n
	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
)

/* ------------------------------------------------------------------
   helpers
   ------------------------------------------------------------------*/

func setupTestDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}

	gdb, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      db,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		t.Fatalf("gorm.Open: %v", err)
	}
	return gdb, mock
}

func buildServer(t *testing.T, db *gorm.DB) *TranslationServer {
	v := validator.New()
	enLocale := en.New()
	uni := ut.New(enLocale, enLocale)
	trans, _ := uni.GetTranslator("en")
	if err := en_translations.RegisterDefaultTranslations(v, trans); err != nil {
		t.Fatalf("register translations: %v", err)
	}

	srv := &TranslationServer{
		db:            db,
		Validate:      v,
		ValidateTrans: trans,
	}
	srv.ValidatorSetup()
	return srv
}

/* ------------------------------------------------------------------
   expectation builders
   ------------------------------------------------------------------*/

type expectationBuilder func(sqlmock.Sqlmock, XEngineCreateRequest)

type bodyAsserter func(*testing.T, []byte, XEngineCreateRequest)

func expectSuccess(mock sqlmock.Sqlmock, req XEngineCreateRequest) {
	now := time.Now()
	mock.ExpectBegin()

	vendorRegex := `SELECT .* FROM .*vendor.* WHERE .*id.*`
	dialectRegex := `SELECT .* FROM .*dialect.* WHERE .*id.*`

	// vendor exists
	mock.ExpectQuery(vendorRegex).
		WithArgs(req.VendorId, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at"}).AddRow(req.VendorId, now, now, nil))

	// source dialect exists
	mock.ExpectQuery(dialectRegex).
		WithArgs(req.SourceDialect, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at"}).AddRow(req.SourceDialect, now, now, nil))

	// target dialect exists
	mock.ExpectQuery(dialectRegex).
		WithArgs(req.TargetDialect, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at"}).AddRow(req.TargetDialect, now, now, nil))

	mock.ExpectExec(`INSERT INTO `+"`translation_engine`").
		WithArgs(sqlmock.AnyArg(), // id
			req.VendorId,
			req.Product,
			req.ModelName,
			req.SourceDialect,
			req.TargetDialect,
			req.SourceOverride,
			req.TargetOverride,
			req.EngineName,
			sqlmock.AnyArg(), // vendor_account (blank string)
			sqlmock.AnyArg(), // ml_model (blank string)
			sqlmock.AnyArg(), // created_at
			sqlmock.AnyArg(), // updated_at
			sqlmock.AnyArg(), // deleted_at (0)
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectCommit()
}

/* ------------------------------------------------------------------
   body assertion helpers
   ------------------------------------------------------------------*/

func assertSuccessBody(t *testing.T, body []byte, expected XEngineCreateRequest) {
	var resp XEngineResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("unmarshal body: %v", err)
	}

	assert.NotEmpty(t, resp.ID)
	_, err := uuid.Parse(resp.ID)
	assert.NoError(t, err)

	assert.Equal(t, expected.VendorId, resp.VendorId)
	assert.Equal(t, expected.Product, resp.Product)
	assert.Equal(t, expected.ModelName, resp.ModelName)
	assert.Equal(t, expected.SourceDialect, resp.SourceDialect)
	assert.Equal(t, expected.TargetDialect, resp.TargetDialect)
	assert.Equal(t, expected.SourceOverride, resp.SourceOverride)
	assert.Equal(t, expected.TargetOverride, resp.TargetOverride)
	assert.Equal(t, expected.EngineName, resp.EngineName)
}

/* ------------------------------------------------------------------
   tests
   ------------------------------------------------------------------*/

/* ================================================================
   LIST handler tests
   ================================================================*/

func mockListSuccess(mock sqlmock.Sqlmock, rows []CONFIG.XEngine) {
	mock.ExpectQuery(`SELECT count\(.*\) FROM .*translation_engine.*`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(len(rows)))
	mock.ExpectQuery(`SELECT .* FROM .*translation_engine.*`).WillReturnRows(func() *sqlmock.Rows {
		r := sqlmock.NewRows([]string{"id", "vendor_id", "product", "model_name", "source_dialect", "target_dialect", "source_override", "target_override", "engine_name", "created_at", "updated_at"})
		for _, e := range rows {
			r.AddRow(e.ID, e.VendorId, e.Product, e.VendorModel, e.SourceDialect, e.TargetDialect, e.SourceOverride, e.TargetOverride, e.EngineName, time.Now(), time.Now())
		}
		return r
	}())
}

func mockListDBErr(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(`SELECT count\(.*\) FROM .*translation_engine.*`).WillReturnError(assert.AnError)
}

// !Noted - List_test needs improvements!
func TestRest_XEngine_List(t *testing.T) {
	db, mock := setupTestDB(t)
	server := buildServer(t, db)

	sample := []CONFIG.XEngine{{ID: uuid.New().String(), VendorId: uuid.New().String(), Product: "P", VendorModel: "M", SourceDialect: uuid.New().String(), TargetDialect: uuid.New().String(), EngineName: "E"}}

	tests := []struct {
		name string
		prep func()
		want int
	}{
		{"success", func() { mockListSuccess(mock, sample) }, http.StatusOK},
		{"db-error", func() { mockListDBErr(mock) }, http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.prep()
			r := httptest.NewRequest(http.MethodGet, "/v1/translation-engine", nil)
			w := httptest.NewRecorder()
			server.Rest_XEngine_List(w, r, httprouter.Params{})
			assert.Equal(t, tc.want, w.Code)
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("expectations: %v", err)
			}
		})
	}
}
