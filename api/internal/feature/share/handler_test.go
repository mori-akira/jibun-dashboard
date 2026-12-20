package share

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mori-akira/jibun-dashboard/api/internal/middleware"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

const (
	token   = "11111111-1111-1111-1111-111111111111"
	userID  = "user-1"
	tagA    = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	tagB    = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	vocabID = "cccccccc-cccc-cccc-cccc-cccccccccccc"
)

// fakeRepo implements every reader interface with in-memory data.
type fakeRepo struct {
	links          map[string]repository.SharedLinkItem
	setting        *repository.SettingItem
	salaries       []repository.SalaryItem
	qualifications []repository.QualificationItem
	vocabularies   []repository.VocabularyItem
	tags           []repository.VocabularyTagItem
	err            error
}

func (f *fakeRepo) GetByToken(_ context.Context, token string) (*repository.SharedLinkItem, error) {
	if f.err != nil {
		return nil, f.err
	}
	if l, ok := f.links[token]; ok {
		return &l, nil
	}
	return nil, nil
}

func (f *fakeRepo) Get(context.Context, string) (*repository.SettingItem, error) {
	return f.setting, nil
}

type salaries struct{ *fakeRepo }

func (f salaries) FindByUser(context.Context, string) ([]repository.SalaryItem, error) {
	return f.fakeRepo.salaries, nil
}

type qualifications struct{ *fakeRepo }

func (f qualifications) FindByUser(context.Context, string) ([]repository.QualificationItem, error) {
	return f.fakeRepo.qualifications, nil
}

type vocabularies struct{ *fakeRepo }

func (f vocabularies) FindByUser(context.Context, string) ([]repository.VocabularyItem, error) {
	return f.fakeRepo.vocabularies, nil
}

type tags struct{ *fakeRepo }

func (f tags) FindByUser(context.Context, string) ([]repository.VocabularyTagItem, error) {
	return f.fakeRepo.tags, nil
}

func (f tags) FindByIDs(_ context.Context, _ string, ids []string) ([]repository.VocabularyTagItem, error) {
	var res []repository.VocabularyTagItem
	for _, t := range f.fakeRepo.tags {
		for _, id := range ids {
			if t.VocabularyTagID == id {
				res = append(res, t)
			}
		}
	}
	return res, nil
}

// newServer serves the Share routes with "now" fixed at 2026-12-20 10:00 JST.
func newServer(f *fakeRepo) http.Handler {
	h := NewHandler(Deps{
		SharedLinks:    f,
		Settings:       f,
		Salaries:       salaries{f},
		Qualifications: qualifications{f},
		Vocabularies:   vocabularies{f},
		VocabularyTags: tags{f},
		Now:            func() time.Time { return time.Date(2026, 12, 20, 1, 0, 0, 0, time.UTC) },
	})
	mux := http.NewServeMux()
	Register(mux, "/api/v1", h)
	return middleware.Wrap(mux)
}

func get(t *testing.T, h http.Handler, path string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec.Code, rec.Body.String()
}

func linkWith(expiresAt string, dataTypes ...string) map[string]repository.SharedLinkItem {
	return map[string]repository.SharedLinkItem{
		token: {Token: token, UserID: userID, DataTypes: dataTypes, ExpiresAt: expiresAt},
	}
}

func TestTokenValidation(t *testing.T) {
	tests := []struct {
		name       string
		repo       *fakeRepo
		path       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "valid link returns its data types and expiry",
			repo:       &fakeRepo{links: linkWith("2026-12-31", "salary", "vocabulary")},
			path:       "/api/v1/share/" + token,
			wantStatus: http.StatusOK,
			wantBody:   `{"dataTypes":["salary","vocabulary"],"expiresAt":"2026-12-31"}`,
		},
		{
			name:       "link is still valid on its expiry date in JST",
			repo:       &fakeRepo{links: linkWith("2026-12-20", "salary")},
			path:       "/api/v1/share/" + token,
			wantStatus: http.StatusOK,
			wantBody:   `{"dataTypes":["salary"],"expiresAt":"2026-12-20"}`,
		},
		{
			name:       "expired link is gone",
			repo:       &fakeRepo{links: linkWith("2026-12-19", "salary")},
			path:       "/api/v1/share/" + token,
			wantStatus: http.StatusGone,
			wantBody:   `{"errors":[{"errorCode":"INVALID_ARGUMENT","errorLevel":"WARN","errorMessage":"Token has expired."}]}`,
		},
		{
			name:       "unknown token is not found",
			repo:       &fakeRepo{},
			path:       "/api/v1/share/" + token,
			wantStatus: http.StatusNotFound,
			wantBody:   `{"errors":[{"errorCode":"INVALID_ARGUMENT","errorLevel":"WARN","errorMessage":"Token not found."}]}`,
		},
		{
			name:       "token that is not a UUID is a bad request",
			repo:       &fakeRepo{},
			path:       "/api/v1/share/not-a-uuid",
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"errors":[{"errorCode":"TYPE_MISMATCH","errorItem":["token"],"errorLevel":"WARN","errorMessage":"Parameter 'token' is invalid."}]}`,
		},
		{
			name:       "data type outside the link is forbidden",
			repo:       &fakeRepo{links: linkWith("2026-12-31", "vocabulary")},
			path:       "/api/v1/share/" + token + "/salaries",
			wantStatus: http.StatusForbidden,
			wantBody:   `{"errors":[{"errorCode":"INVALID_ARGUMENT","errorLevel":"WARN","errorMessage":"Data type 'salary' is not included in this share link."}]}`,
		},
		{
			name:       "repository failure is an unexpected error",
			repo:       &fakeRepo{err: errors.New("dynamodb down")},
			path:       "/api/v1/share/" + token,
			wantStatus: http.StatusInternalServerError,
			wantBody:   `{"errors":[{"errorCode":"UNEXPECTED_ERROR","errorLevel":"ERROR","errorMessage":"Unexpected error occurred."}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := get(t, newServer(tt.repo), tt.path)
			if status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}
			assertJSON(t, body, tt.wantBody)
		})
	}
}

func TestGetShareSetting(t *testing.T) {
	t.Run("user without a setting gets the defaults", func(t *testing.T) {
		_, body := get(t, newServer(&fakeRepo{links: linkWith("2026-12-31")}), "/api/v1/share/"+token+"/setting")
		assertJSON(t, body, `{
			"salary": {"financialYearStartMonth": 4, "transitionItemCount": 5, "compareDataColors": ["#EEBB44", "#EE88EE", "#44DDDD"]},
			"qualification": {"rankAColor": "#2B7FFF", "rankBColor": "#18CB56", "rankCColor": "#FF6900", "rankDColor": "#F0B100"}
		}`)
	})
	t.Run("missing attributes fall back to the defaults", func(t *testing.T) {
		repo := &fakeRepo{
			links: linkWith("2026-12-31"),
			setting: &repository.SettingItem{
				UserID:        userID,
				Salary:        &repository.SalarySetting{FinancialYearStartMonth: ptr(1)},
				Qualification: &repository.QualificationSetting{RankAColor: ptr("#000000")},
			},
		}
		_, body := get(t, newServer(repo), "/api/v1/share/"+token+"/setting")
		assertJSON(t, body, `{
			"salary": {"financialYearStartMonth": 1, "transitionItemCount": 5, "compareDataColors": ["#EEBB44", "#EE88EE", "#44DDDD"]},
			"qualification": {"rankAColor": "#000000", "rankBColor": "#18CB56", "rankCColor": "#FF6900", "rankDColor": "#F0B100"}
		}`)
	})
}

func TestGetShareSalaries(t *testing.T) {
	t.Run("no salaries is an empty array, not null", func(t *testing.T) {
		_, body := get(t, newServer(&fakeRepo{links: linkWith("2026-12-31", "salary")}), "/api/v1/share/"+token+"/salaries")
		assertJSON(t, body, `[]`)
	})
	t.Run("salary is converted", func(t *testing.T) {
		repo := &fakeRepo{
			links: linkWith("2026-12-31", "salary"),
			salaries: []repository.SalaryItem{{
				SalaryID:    "dddddddd-dddd-dddd-dddd-dddddddddddd",
				UserID:      userID,
				TargetDate:  "2026-11-25",
				Overview:    repository.SalaryOverview{GrossIncome: 300000, NetIncome: 240000, OperatingTime: 160.5},
				Structure:   repository.SalaryStructure{BasicSalary: 280000},
				PayslipData: []repository.PayslipCategory{{Key: "支給", Data: []repository.PayslipEntry{{Key: "基本給", Data: 280000}}}},
			}},
		}
		_, body := get(t, newServer(repo), "/api/v1/share/"+token+"/salaries")
		assertJSON(t, body, `[{
			"salaryId": "dddddddd-dddd-dddd-dddd-dddddddddddd",
			"targetDate": "2026-11-25",
			"overview": {"grossIncome": 300000, "netIncome": 240000, "operatingTime": 160.5, "overtime": 0, "bonus": 0, "bonusTakeHome": 0},
			"structure": {"basicSalary": 280000, "overtimePay": 0, "housingAllowance": 0, "positionAllowance": 0, "other": 0},
			"payslipData": [{"key": "支給", "data": [{"key": "基本給", "data": 280000}]}]
		}]`)
	})
}

func TestGetShareQualifications(t *testing.T) {
	repo := &fakeRepo{
		links: linkWith("2026-12-31", "qualification"),
		qualifications: []repository.QualificationItem{{
			QualificationID:      "eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee",
			UserID:               userID,
			Order:                1,
			QualificationName:    "基本情報技術者",
			Status:               "acquired",
			Rank:                 "D",
			Organization:         "IPA",
			AcquiredDate:         ptr("2020-04-01"),
			OfficialURL:          "https://www.ipa.go.jp/",
			CertificationAssetID: ptr("ffffffff-ffff-ffff-ffff-ffffffffffff"),
		}},
	}
	_, body := get(t, newServer(repo), "/api/v1/share/"+token+"/qualifications")
	// certificationAssetId is hidden from the shared view.
	assertJSON(t, body, `[{
		"qualificationId": "eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee",
		"order": 1,
		"qualificationName": "基本情報技術者",
		"status": "acquired",
		"rank": "D",
		"organization": "IPA",
		"acquiredDate": "2020-04-01",
		"officialUrl": "https://www.ipa.go.jp/"
	}]`)
}

func TestGetShareVocabularies(t *testing.T) {
	repo := &fakeRepo{
		links: linkWith("2026-12-31", "vocabulary"),
		vocabularies: []repository.VocabularyItem{
			{
				VocabularyID:    "99999999-9999-9999-9999-999999999999",
				Name:            "older",
				CreatedDateTime: "2026-01-01T09:00+09:00",
				UpdatedDateTime: "2026-01-01T09:00+09:00",
			},
			{
				VocabularyID:    vocabID,
				Name:            "newer",
				Description:     ptr("desc"),
				TagIDs:          []string{tagB, "deleted-tag", tagA},
				CreatedDateTime: "2026-01-01T09:00:00.123+09:00",
				UpdatedDateTime: "2026-02-01T09:00:00.123+09:00",
			},
		},
		tags: []repository.VocabularyTagItem{
			{VocabularyTagID: tagA, VocabularyTag: "A", Order: 1},
			{VocabularyTagID: tagB, VocabularyTag: "B", Order: 2},
		},
	}
	_, body := get(t, newServer(repo), "/api/v1/share/"+token+"/vocabularies")
	// Newest first, tags in the order of tagIds, unknown tag IDs skipped.
	assertJSON(t, body, `[
		{
			"vocabularyId": "`+vocabID+`",
			"name": "newer",
			"description": "desc",
			"tags": [
				{"vocabularyTagId": "`+tagB+`", "vocabularyTag": "B", "order": 2},
				{"vocabularyTagId": "`+tagA+`", "vocabularyTag": "A", "order": 1}
			],
			"createdDateTime": "2026-01-01T09:00:00.123+09:00",
			"updatedDateTime": "2026-02-01T09:00:00.123+09:00"
		},
		{
			"vocabularyId": "99999999-9999-9999-9999-999999999999",
			"name": "older",
			"tags": [],
			"createdDateTime": "2026-01-01T09:00:00+09:00",
			"updatedDateTime": "2026-01-01T09:00:00+09:00"
		}
	]`)
}

func TestGetShareVocabularyTags(t *testing.T) {
	repo := &fakeRepo{
		links: linkWith("2026-12-31", "vocabulary"),
		tags:  []repository.VocabularyTagItem{{VocabularyTagID: tagA, VocabularyTag: "A", Order: 1}},
	}
	_, body := get(t, newServer(repo), "/api/v1/share/"+token+"/vocabulary-tags")
	assertJSON(t, body, `[{"vocabularyTagId": "`+tagA+`", "vocabularyTag": "A", "order": 1}]`)
}

// assertJSON compares two JSON documents, ignoring formatting and key order.
func assertJSON(t *testing.T, got, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("response is not JSON: %v\n%s", err, got)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("expected value is not JSON: %v", err)
	}
	gb, _ := json.Marshal(g)
	wb, _ := json.Marshal(w)
	if string(gb) != string(wb) {
		t.Errorf("body mismatch\n got: %s\nwant: %s", gb, wb)
	}
}

func ptr[T any](v T) *T { return &v }
