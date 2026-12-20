package setting

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/middleware"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

type fakeStore struct {
	items map[string]repository.SettingItem
	// racedItem, when set, is "saved by another request" just before PutIfAbsent runs.
	racedItem *repository.SettingItem
	err       error
}

func (f *fakeStore) Get(_ context.Context, userID string) (*repository.SettingItem, error) {
	if f.err != nil {
		return nil, f.err
	}
	if item, ok := f.items[userID]; ok {
		return &item, nil
	}
	return nil, nil
}

func (f *fakeStore) Put(_ context.Context, item repository.SettingItem) error {
	f.items[item.UserID] = item
	return f.err
}

func (f *fakeStore) PutIfAbsent(_ context.Context, item repository.SettingItem) (bool, error) {
	if f.racedItem != nil {
		f.items[item.UserID] = *f.racedItem
	}
	if _, ok := f.items[item.UserID]; ok {
		return false, nil
	}
	f.items[item.UserID] = item
	return true, nil
}

// newServer builds the same stack as app.Handler, reading the user from the X-User header.
func newServer(t *testing.T, store *fakeStore) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	Register(mux, "/api/v1", NewHandler(Deps{Settings: store}))
	validated, err := middleware.ValidateRequest("/api/v1", mux)
	if err != nil {
		t.Fatal(err)
	}
	return auth.Middleware(func(r *http.Request) (auth.Claims, bool) {
		sub := r.Header.Get("X-User")
		return auth.Claims{Subject: sub}, sub != ""
	}, validated)
}

func do(h http.Handler, method, user, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "/api/v1/settings", strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if user != "" {
		r.Header.Set("X-User", user)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

const defaultJSON = `{"userId":"user-1","salary":{"financialYearStartMonth":4,"transitionItemCount":5,"compareDataColors":["#EEBB44","#EE88EE","#44DDDD"]},"qualification":{"rankAColor":"#2B7FFF","rankBColor":"#18CB56","rankCColor":"#FF6900","rankDColor":"#F0B100"}}`

func TestGetSettings(t *testing.T) {
	t.Run("saves and returns the default for a new user", func(t *testing.T) {
		store := &fakeStore{items: map[string]repository.SettingItem{}}
		rec := do(newServer(t, store), http.MethodGet, "user-1", "")
		assertResponse(t, rec, http.StatusOK, defaultJSON)
		if _, ok := store.items["user-1"]; !ok {
			t.Error("the default setting was not saved")
		}
	})

	t.Run("fills in missing values of a stored setting", func(t *testing.T) {
		store := &fakeStore{items: map[string]repository.SettingItem{
			"user-1": {UserID: "user-1", Salary: &repository.SalarySetting{FinancialYearStartMonth: ptr(1)}},
		}}
		rec := do(newServer(t, store), http.MethodGet, "user-1", "")
		assertResponse(t, rec, http.StatusOK, strings.Replace(defaultJSON, `"financialYearStartMonth":4`, `"financialYearStartMonth":1`, 1))
	})

	t.Run("returns the setting saved by a concurrent request", func(t *testing.T) {
		store := &fakeStore{
			items:     map[string]repository.SettingItem{},
			racedItem: &repository.SettingItem{UserID: "user-1", Salary: &repository.SalarySetting{TransitionItemCount: ptr(9)}},
		}
		rec := do(newServer(t, store), http.MethodGet, "user-1", "")
		assertResponse(t, rec, http.StatusOK, strings.Replace(defaultJSON, `"transitionItemCount":5`, `"transitionItemCount":9`, 1))
	})

	t.Run("without a user", func(t *testing.T) {
		rec := do(newServer(t, &fakeStore{items: map[string]repository.SettingItem{}}), http.MethodGet, "", "")
		assertResponse(t, rec, http.StatusUnauthorized, `{"errors":[{"errorCode":"INVALID_ARGUMENT","errorLevel":"WARN","errorMessage":"Unauthorized."}]}`)
	})

	t.Run("repository failure", func(t *testing.T) {
		rec := do(newServer(t, &fakeStore{err: errors.New("boom")}), http.MethodGet, "user-1", "")
		assertResponse(t, rec, http.StatusInternalServerError, `{"errors":[{"errorCode":"UNEXPECTED_ERROR","errorLevel":"ERROR","errorMessage":"Unexpected error occurred."}]}`)
	})
}

func TestPutSettings(t *testing.T) {
	body := `{"userId":"someone-else","salary":{"financialYearStartMonth":1,"transitionItemCount":3,"compareDataColors":["#111","#222","#333"]},"qualification":{"rankAColor":"#AAA","rankBColor":"#BBB","rankCColor":"#CCC","rankDColor":"#DDD"}}`

	t.Run("replaces the user's setting", func(t *testing.T) {
		store := &fakeStore{items: map[string]repository.SettingItem{}}
		rec := do(newServer(t, store), http.MethodPut, "user-1", body)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d; body %s", rec.Code, rec.Body)
		}
		want := repository.SettingItem{
			UserID: "user-1", // not the userId of the body
			Salary: &repository.SalarySetting{
				FinancialYearStartMonth: ptr(1), TransitionItemCount: ptr(3), CompareDataColors: []string{"#111", "#222", "#333"},
			},
			Qualification: &repository.QualificationSetting{
				RankAColor: ptr("#AAA"), RankBColor: ptr("#BBB"), RankCColor: ptr("#CCC"), RankDColor: ptr("#DDD"),
			},
		}
		if got := store.items["user-1"]; !reflect.DeepEqual(got, want) {
			t.Errorf("saved %+v\nwant  %+v", got, want)
		}
		if _, ok := store.items["someone-else"]; ok {
			t.Error("saved the setting of the userId in the body")
		}
	})

	t.Run("empty body", func(t *testing.T) {
		rec := do(newServer(t, &fakeStore{items: map[string]repository.SettingItem{}}), http.MethodPut, "user-1", "")
		assertResponse(t, rec, http.StatusBadRequest, `{"errors":[{"errorCode":"INVALID_ARGUMENT","errorLevel":"WARN","errorMessage":"Request body is required."}]}`)
	})

	t.Run("constraint violation is rejected before the handler", func(t *testing.T) {
		store := &fakeStore{items: map[string]repository.SettingItem{}}
		rec := do(newServer(t, store), http.MethodPut, "user-1", strings.Replace(body, `"financialYearStartMonth":1`, `"financialYearStartMonth":13`, 1))
		assertResponse(t, rec, http.StatusBadRequest, `{"errors":[{"errorCode":"VALIDATION_ERROR","errorItem":["salary.financialYearStartMonth"],"errorLevel":"WARN","errorMessage":"must be less than or equal to 12"}]}`)
		if len(store.items) != 0 {
			t.Error("saved an invalid setting")
		}
	})

	t.Run("without a user", func(t *testing.T) {
		rec := do(newServer(t, &fakeStore{items: map[string]repository.SettingItem{}}), http.MethodPut, "", body)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d", rec.Code)
		}
	})
}

func assertResponse(t *testing.T, rec *httptest.ResponseRecorder, status int, want string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, status, rec.Body)
	}
	var g, w any
	if err := json.Unmarshal(rec.Body.Bytes(), &g); err != nil {
		t.Fatalf("invalid JSON %s: %v", rec.Body, err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("body = %s\nwant   %s", rec.Body, want)
	}
}

func ptr[T any](v T) *T { return &v }
