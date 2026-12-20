package file

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/middleware"
	"github.com/mori-akira/jibun-dashboard/api/internal/storage"
)

const (
	newID  = "22222222-2222-2222-2222-222222222222"
	fileID = "33333333-3333-3333-3333-333333333333"
)

var expiresAt = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

// fakePresigner returns the arguments in the URL, so the tests can check them.
type fakePresigner struct{}

func (fakePresigner) PresignUpload(_ context.Context, userID, fileID string, expiresIn time.Duration) (storage.PresignedURL, error) {
	return storage.PresignedURL{URL: "https://uploads/" + userID + "/" + fileID + "?expires=" + expiresIn.String(), ExpiresAt: expiresAt}, nil
}

func (fakePresigner) PresignAssetDownload(_ context.Context, t storage.AssetType, userID, assetID string) (storage.PresignedURL, error) {
	return storage.PresignedURL{URL: "https://assets/" + string(t) + "/" + userID + "/" + assetID, ExpiresAt: expiresAt}, nil
}

func newServer(t *testing.T) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	Register(mux, "/api/v1", NewHandler(Deps{Storage: fakePresigner{}, NewID: func() uuid.UUID { return uuid.MustParse(newID) }}))
	validated, err := middleware.ValidateRequest("/api/v1", mux)
	if err != nil {
		t.Fatal(err)
	}
	return auth.Middleware(func(r *http.Request) (auth.Claims, bool) {
		sub := r.Header.Get("X-User")
		return auth.Claims{Subject: sub}, sub != ""
	}, validated)
}

func do(h http.Handler, method, path, user, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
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

func TestPostUploadUrl(t *testing.T) {
	tests := []struct {
		name, body, want string
	}{
		{"without a body, a new file ID and the default expiry", "",
			`{"fileId":"` + newID + `","uploadUrl":"https://uploads/user-1/` + newID + `?expires=0s","expireDateTime":"2026-01-02T03:04:05Z"}`},
		{"with a file ID and an expiry", `{"fileId":"` + fileID + `","expiresIn":60}`,
			`{"fileId":"` + fileID + `","uploadUrl":"https://uploads/user-1/` + fileID + `?expires=1m0s","expireDateTime":"2026-01-02T03:04:05Z"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(newServer(t), http.MethodPost, "/api/v1/files/upload-url", "user-1", tt.body)
			assertResponse(t, rec, http.StatusCreated, tt.want)
		})
	}

	t.Run("expiry out of range", func(t *testing.T) {
		rec := do(newServer(t), http.MethodPost, "/api/v1/files/upload-url", "user-1", `{"expiresIn":0}`)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d; body %s", rec.Code, rec.Body)
		}
	})

	t.Run("without a user", func(t *testing.T) {
		rec := do(newServer(t), http.MethodPost, "/api/v1/files/upload-url", "", "")
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d", rec.Code)
		}
	})
}

func TestGetUserAssetsDownloadUrl(t *testing.T) {
	t.Run("issues a URL for the user's asset", func(t *testing.T) {
		rec := do(newServer(t), http.MethodGet, "/api/v1/files/user-assets/download-url?assetType=qualification-certifications&assetId="+fileID, "user-1", "")
		assertResponse(t, rec, http.StatusOK, `{"downloadUrl":"https://assets/qualification-certifications/user-1/`+fileID+`","expireDateTime":"2026-01-02T03:04:05Z"}`)
	})

	t.Run("unknown asset type", func(t *testing.T) {
		rec := do(newServer(t), http.MethodGet, "/api/v1/files/user-assets/download-url?assetType=other&assetId="+fileID, "user-1", "")
		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d; body %s", rec.Code, rec.Body)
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
