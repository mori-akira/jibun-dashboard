package resource

import (
	"context"
	"net/http"
	"testing"

	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
	"github.com/mori-akira/jibun-dashboard/api/internal/testutil"
)

type fakeI18n map[string][]repository.I18nItem

func (f fakeI18n) FindByLocale(_ context.Context, localeCode string) ([]repository.I18nItem, error) {
	return f[localeCode], nil
}

func newServer(t *testing.T) http.Handler {
	t.Helper()
	return testutil.Server(t, func(mux *http.ServeMux) {
		Register(mux, "/api/v1", NewHandler(Deps{I18n: fakeI18n{
			"en": {{LocaleCode: "en", MessageKey: "a", Message: "A"}, {LocaleCode: "en", MessageKey: "b", Message: "B"}},
		}}))
	})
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
			rec := testutil.Do(newServer(t), http.MethodGet, tt.path, tt.user, "")
			testutil.AssertJSON(t, rec, tt.status, tt.want)
		})
	}
}
