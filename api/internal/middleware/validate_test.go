package middleware

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const validSetting = `{
	"salary": {"financialYearStartMonth": 4, "transitionItemCount": 5, "compareDataColors": ["#EEBB44", "#EE88EE", "#44DDDD"]},
	"financialAsset": {"stockColor": "#2A78D6", "etfColor": "#EB6834", "fundColor": "#1BAF7A"},
	"qualification": {"rankAColor": "#2B7FFF", "rankBColor": "#18CB56", "rankCColor": "#FF6900", "rankDColor": "#F0B100"}
}`

type detail struct {
	ErrorCode    string   `json:"errorCode"`
	ErrorMessage string   `json:"errorMessage"`
	ErrorItem    []string `json:"errorItem"`
}

func TestValidateRequest(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	h, err := ValidateRequest("/api/v1", next)
	if err != nil {
		t.Fatal(err)
	}
	pattern := `must match "#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})"`
	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
		want       []detail
	}{
		{"valid body", http.MethodPut, "/api/v1/settings", validSetting, http.StatusTeapot, nil},
		{"maximum", http.MethodPut, "/api/v1/settings", replace(`"financialYearStartMonth": 4`, `"financialYearStartMonth": 13`),
			400, []detail{{"VALIDATION_ERROR", "must be less than or equal to 12", []string{"salary.financialYearStartMonth"}}}},
		{"minimum", http.MethodPut, "/api/v1/settings", replace(`"transitionItemCount": 5`, `"transitionItemCount": 0`),
			400, []detail{{"VALIDATION_ERROR", "must be greater than or equal to 1", []string{"salary.transitionItemCount"}}}},
		{"array size", http.MethodPut, "/api/v1/settings", replace(`, "#44DDDD"`, ``),
			400, []detail{{"VALIDATION_ERROR", "size must be between 3 and 3", []string{"salary.compareDataColors"}}}},
		{"pattern in an array", http.MethodPut, "/api/v1/settings", replace(`"#EEBB44"`, `"red"`),
			400, []detail{{"VALIDATION_ERROR", pattern, []string{"salary.compareDataColors[0]"}}}},
		{"two violations", http.MethodPut, "/api/v1/settings",
			strings.NewReplacer(`"financialYearStartMonth": 4`, `"financialYearStartMonth": 13`, `"rankAColor": "#2B7FFF"`, `"rankAColor": "blue"`).Replace(validSetting),
			// sorted by field
			400, []detail{
				{"VALIDATION_ERROR", pattern, []string{"qualification.rankAColor"}},
				{"VALIDATION_ERROR", "must be less than or equal to 12", []string{"salary.financialYearStartMonth"}},
			}},
		{"missing property", http.MethodPut, "/api/v1/settings", `{"salary": {"financialYearStartMonth": 4, "transitionItemCount": 5, "compareDataColors": ["#EEBB44", "#EE88EE", "#44DDDD"]}}`,
			400, []detail{{"INVALID_REQUEST_BODY", "Request body is invalid or unreadable.", nil}}},
		{"wrong type", http.MethodPut, "/api/v1/settings", replace(`"financialYearStartMonth": 4`, `"financialYearStartMonth": "4"`),
			400, []detail{{"INVALID_REQUEST_BODY", "Request body is invalid or unreadable.", nil}}},
		{"empty body goes on to the handler", http.MethodPut, "/api/v1/settings", "", http.StatusTeapot, nil},
		{"broken json", http.MethodPut, "/api/v1/settings", `{"salary":`,
			400, []detail{{"INVALID_REQUEST_BODY", "Request body is invalid or unreadable.", nil}}},
		{"email format", http.MethodPut, "/api/v1/users", `{"userName":"a","emailAddress":"not-an-email"}`,
			400, []detail{{"VALIDATION_ERROR", "must be a well-formed email address", []string{"emailAddress"}}}},
		{"string size", http.MethodPut, "/api/v1/users", `{"userName":"","emailAddress":"a@example.com"}`,
			400, []detail{{"VALIDATION_ERROR", "size must be between 1 and 64", []string{"userName"}}}},
		{"pattern with backslashes is printed as it is", http.MethodPut, "/api/v1/users/password", `{"oldPassword":"password1","newPassword":"パスワード12345"}`,
			400, []detail{{"VALIDATION_ERROR", `must match "^[a-zA-Z0-9!\"#\$%&'\(\)=~\|@{}\[\]\+\*,\./\\<>?_]+$"`, []string{"newPassword"}}}},
		{"constraint inside allOf", http.MethodPost, "/api/v1/vocabularies", `{"name":""}`,
			400, []detail{{"VALIDATION_ERROR", "size must be between 1 and 128", []string{"name"}}}},
		{"binding failure inside allOf", http.MethodPost, "/api/v1/vocabularies", `{"name":1}`,
			400, []detail{{"INVALID_REQUEST_BODY", "Request body is invalid or unreadable.", nil}}},
		{"path parameter pattern", http.MethodGet, "/api/v1/resources/i18n/EN", "",
			400, []detail{{"VALIDATION_ERROR", `must match "^[a-z]{2}$"`, []string{"getResourcesI18n.localeCode"}}}},
		{"valid path parameter", http.MethodGet, "/api/v1/resources/i18n/en", "", http.StatusTeapot, nil},
		{"invalid date query", http.MethodGet, "/api/v1/salaries?targetDateFrom=2025-13-01", "",
			400, []detail{{"TYPE_MISMATCH", "Parameter 'targetDateFrom' is invalid.", []string{"targetDateFrom"}}}},
		{"empty optional query is missing", http.MethodGet, "/api/v1/salaries?targetDateFrom=&targetDateTo=", "", http.StatusTeapot, nil},
		{"empty value in an array query", http.MethodGet, "/api/v1/qualifications?status=&status=dream", "", http.StatusTeapot, nil},
		{"empty required query is missing", http.MethodGet, "/api/v1/salaries/ocr-tasks?targetDate=", "",
			400, []detail{{"MISSING_PARAMETER", "Required request parameter 'targetDate' is missing.", []string{"targetDate"}}}},
		{"route not in the spec", http.MethodGet, "/api/v1/unknown", "", http.StatusTeapot, nil},
		{"method not in the spec", http.MethodDelete, "/api/v1/settings", "", http.StatusTeapot, nil},
		{"outside the base path", http.MethodGet, "/other", "", http.StatusTeapot, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			if tt.body != "" {
				r.Header.Set("Content-Type", "application/json")
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, r)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tt.wantStatus, rec.Body)
			}
			if tt.want == nil {
				return
			}
			var got struct{ Errors []detail }
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if !equalDetails(got.Errors, tt.want) {
				t.Errorf("errors = %+v\nwant     %+v", got.Errors, tt.want)
			}
		})
	}
}

func TestValidateRequestKeepsBody(t *testing.T) {
	var body string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
	})
	h, err := ValidateRequest("/api/v1", next)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPut, "/api/v1/settings", strings.NewReader(validSetting))
	r.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(httptest.NewRecorder(), r)
	if body != validSetting {
		t.Errorf("the handler got body %q", body)
	}
}

func replace(old, new string) string { return strings.Replace(validSetting, old, new, 1) }

func equalDetails(got, want []detail) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i].ErrorCode != want[i].ErrorCode || got[i].ErrorMessage != want[i].ErrorMessage ||
			strings.Join(got[i].ErrorItem, ",") != strings.Join(want[i].ErrorItem, ",") {
			return false
		}
	}
	return true
}

func TestValidateRequestDropsEmptyQuery(t *testing.T) {
	var query string
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { query = r.URL.RawQuery })
	h, err := ValidateRequest("/api/v1", next)
	if err != nil {
		t.Fatal(err)
	}
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/v1/salaries?targetDateFrom=&targetDateTo=2025-03-31", nil))
	if query != "targetDateTo=2025-03-31" {
		t.Errorf("the handler got query %q", query)
	}
}
