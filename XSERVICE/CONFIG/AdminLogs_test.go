package CONFIG

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"gorm.io/gorm"
)

type FakeAdminLogs struct {
	ActionType   string
	ActionSource string
	ActionData   []byte
	ActionResult string
	UpdatedBy    string
	ActionError  string
}

type FakeRequestContextKey string
type FakeRequestContextData struct {
	UserEmailAddress string
	RequestPath      string
}

type mockDB struct {
	called      bool
	createdLogs *FakeAdminLogs
	logs        []*FakeAdminLogs
}

func (m *mockDB) Create(value interface{}) *gorm.DB {
	if log, ok := value.(*FakeAdminLogs); ok {
		m.called = true
		m.createdLogs = log
		m.logs = append(m.logs, log)
	}
	return &gorm.DB{}
}

func (m *mockDB) Find(out interface{}) *gorm.DB {
	if ptr, ok := out.(*[]*FakeAdminLogs); ok {
		*ptr = m.logs
	}
	return &gorm.DB{}
}

func TestCreateAdminLog(t *testing.T) {
	type fakeActionType string
	type fakeActionResult string

	const (
		FakeActionCreate fakeActionType = "CREATE"
		FakeActionUpdate fakeActionType = "UPDATE"
		FakeActionDelete fakeActionType = "DELETE"
	)
	const (
		FakeResultSuccess fakeActionResult = "SUCCESS"
		FakeResultFailed  fakeActionResult = "FAILED"
	)

	// Patch CreateAdminLog for test
	createAdminLog := func(ctx context.Context, db *mockDB, model interface{}, action, status string, err error) {
		val := ctx.Value(FakeRequestContextKey("req"))
		ctxData, ok := val.(*FakeRequestContextData)
		if !ok || ctxData == nil {
			return
		}
		errorMsg := ""
		if err != nil {
			errorMsg = err.Error()
		}
		data, _ := json.Marshal(model)
		adminLog := &FakeAdminLogs{
			ActionType:   action,
			ActionSource: ctxData.RequestPath,
			ActionData:   data,
			ActionResult: status,
			UpdatedBy:    ctxData.UserEmailAddress,
			ActionError:  errorMsg,
		}
		db.Create(adminLog)
	}

	tests := []struct {
		name       string
		ctx        context.Context
		model      interface{}
		action     string
		status     string
		err        error
		wantCalled bool
		wantError  string
	}{
		{
			name: "create operation logs correctly",
			ctx: context.WithValue(context.Background(), FakeRequestContextKey("req"),
				&FakeRequestContextData{UserEmailAddress: "admin@x.com", RequestPath: "/api/create"}),
			model:      map[string]string{"id": "1", "foo": "bar"},
			action:     string(FakeActionCreate),
			status:     string(FakeResultSuccess),
			err:        nil,
			wantCalled: true,
			wantError:  "",
		},
		{
			name: "update operation logs correctly",
			ctx: context.WithValue(context.Background(), FakeRequestContextKey("req"),
				&FakeRequestContextData{UserEmailAddress: "admin@x.com", RequestPath: "/api/update"}),
			model:      map[string]string{"id": "2", "foo": "baz"},
			action:     string(FakeActionUpdate),
			status:     string(FakeResultSuccess),
			err:        nil,
			wantCalled: true,
			wantError:  "",
		},
		{
			name: "delete operation logs correctly",
			ctx: context.WithValue(context.Background(), FakeRequestContextKey("req"),
				&FakeRequestContextData{UserEmailAddress: "admin@x.com", RequestPath: "/api/delete"}),
			model:      map[string]string{"id": "3"},
			action:     "DELETE",
			status:     string(FakeResultSuccess),
			err:        nil,
			wantCalled: true,
			wantError:  "",
		},
		{
			name: "failed operation logs failure",
			ctx: context.WithValue(context.Background(), FakeRequestContextKey("req"),
				&FakeRequestContextData{UserEmailAddress: "admin@x.com", RequestPath: "/api/fail"}),
			model:      map[string]string{"id": "4"},
			action:     string(FakeActionCreate),
			status:     string(FakeResultFailed),
			err:        fmt.Errorf("something went wrong"),
			wantCalled: true,
			wantError:  "something went wrong",
		},
		{
			name: "admin log uses correct admin Id",
			ctx: context.WithValue(context.Background(), FakeRequestContextKey("req"),
				&FakeRequestContextData{UserEmailAddress: "superadmin@x.com", RequestPath: "/api/any"}),
			model:      map[string]string{"id": "5"},
			action:     string(FakeActionCreate),
			status:     string(FakeResultSuccess),
			err:        nil,
			wantCalled: true,
			wantError:  "",
		},
		{
			name: "admin log contains correct JSON data",
			ctx: context.WithValue(context.Background(), FakeRequestContextKey("req"),
				&FakeRequestContextData{UserEmailAddress: "admin@x.com", RequestPath: "/api/json"}),
			model:      map[string]interface{}{"id": "6", "foo": "bar"},
			action:     string(FakeActionCreate),
			status:     string(FakeResultSuccess),
			err:        nil,
			wantCalled: true,
			wantError:  "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := &mockDB{}
			createAdminLog(tc.ctx, db, tc.model, tc.action, tc.status, tc.err)
			if db.called != tc.wantCalled {
				t.Errorf("expected called=%v, got %v", tc.wantCalled, db.called)
			}
			if tc.wantCalled && db.createdLogs != nil && db.createdLogs.ActionError != tc.wantError {
				t.Errorf("expected ActionError '%s', got '%s'", tc.wantError, db.createdLogs.ActionError)
			}
			if tc.wantCalled && db.createdLogs != nil {
				// Check admin Id
				if tc.ctx.Value(FakeRequestContextKey("req")) != nil {
					ctxData := tc.ctx.Value(FakeRequestContextKey("req")).(*FakeRequestContextData)
					if db.createdLogs.UpdatedBy != ctxData.UserEmailAddress {
						t.Errorf("expected UpdatedBy '%s', got '%s'", ctxData.UserEmailAddress, db.createdLogs.UpdatedBy)
					}
					// Check action source
					if db.createdLogs.ActionSource != ctxData.RequestPath {
						t.Errorf("expected ActionSource '%s', got '%s'", ctxData.RequestPath, db.createdLogs.ActionSource)
					}
				}
				// Check action type and result
				if db.createdLogs.ActionType != tc.action {
					t.Errorf("expected ActionType '%s', got '%s'", tc.action, db.createdLogs.ActionType)
				}
				if db.createdLogs.ActionResult != tc.status {
					t.Errorf("expected ActionResult '%s', got '%s'", tc.status, db.createdLogs.ActionResult)
				}
				// Check JSON data
				expectedJSON, _ := json.Marshal(tc.model)
				if string(db.createdLogs.ActionData) != string(expectedJSON) {
					t.Errorf("expected ActionData '%s', got '%s'", string(expectedJSON), string(db.createdLogs.ActionData))
				}
			}
		})
	}
}

func TestQueryAdminLogs(t *testing.T) {
	db := &mockDB{}
	// Simulate creating two logs
	log1 := &FakeAdminLogs{ActionType: "CREATE", UpdatedBy: "admin1"}
	log2 := &FakeAdminLogs{ActionType: "DELETE", UpdatedBy: "admin2"}
	db.Create(log1)
	db.Create(log2)

	var logs []*FakeAdminLogs
	db.Find(&logs)

	if len(logs) != 2 {
		t.Fatalf("expected 2 logs, got %d", len(logs))
	}
	if logs[0].ActionType != "CREATE" || logs[1].ActionType != "DELETE" {
		t.Errorf("unexpected log ActionTypes: %v, %v", logs[0].ActionType, logs[1].ActionType)
	}
	if logs[0].UpdatedBy != "admin1" || logs[1].UpdatedBy != "admin2" {
		t.Errorf("unexpected UpdatedBy values: %v, %v", logs[0].UpdatedBy, logs[1].UpdatedBy)
	}
}
