package resource

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/middleware"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

type fakeI18n map[string][]repository.I18nItem

func (f fakeI18n) FindByLocale(_ context.Context, localeCode string) ([]repository.I18nItem, error) {
	return f[localeCode], nil
}

func get(t *testing.T, path, user string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	Register(mux, "/api/v1", NewHandler(Deps{I18n: fakeI18n{
		"en": {{LocaleCode: "en", MessageKey: "a", Message: "A"}, {LocaleCode: "en", MessageKey: "b", Message: "B"}},
	}}))
	validated, err := middleware.ValidateRequest("/api/v1", mux)
	if err != nil {
		t.Fatal(err)
	}
	h := auth.Middleware(func(*http.Request) (auth.Claims, bool) { return auth.Claims{Subject: user}, user != "" }, validated)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestGetResourcesI18n(t *testing.T) {
	tests := []struct {
		name, path, user string
		status           int
		want             string
	}{
		{"messages of a locale", "/api/v1/resources/i18n/en", "user-1", 200, `{"localeCode":"en","messages":{"a":"A","b":"B"}}`},
		{"unknown locale", "/api/v1/resources/i18n/fr", "user-1", 200, `{"localeCode":"fr","messages":{}}`},
		{"invalid locale", "/api/v1/resources/i18n/EN", "user-1", 400, `{"errors":[{"errorCode":"VALIDATION_ERROR","errorItem":["getResourcesI18n.localeCode"],"errorLevel":"WARN","errorMessage":"must match \"^[a-z]{2}$\""}]}`},
		{"without a user", "/api/v1/resources/i18n/en", "", 401, `{"errors":[{"errorCode":"INVALID_ARGUMENT","errorLevel":"WARN","errorMessage":"Unauthorized."}]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := get(t, tt.path, tt.user)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tt.status, rec.Body)
			}
			var g, w any
			_ = json.Unmarshal(rec.Body.Bytes(), &g)
			_ = json.Unmarshal([]byte(tt.want), &w)
			if !reflect.DeepEqual(g, w) {
				t.Errorf("body = %s\nwant   %s", rec.Body, tt.want)
			}
		})
	}
}
