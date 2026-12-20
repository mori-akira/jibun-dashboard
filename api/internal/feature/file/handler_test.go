package file

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mori-akira/jibun-dashboard/api/internal/storage"
	"github.com/mori-akira/jibun-dashboard/api/internal/testutil"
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
	return testutil.Server(t, func(mux *http.ServeMux) {
		Register(mux, "/api/v1", NewHandler(Deps{Storage: fakePresigner{}, NewID: func() uuid.UUID { return uuid.MustParse(newID) }}))
	})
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
			rec := testutil.Do(newServer(t), http.MethodPost, "/api/v1/files/upload-url", "user-1", tt.body)
			testutil.AssertJSON(t, rec, http.StatusCreated, tt.want)
		})
	}

	t.Run("expiry out of range", func(t *testing.T) {
		rec := testutil.Do(newServer(t), http.MethodPost, "/api/v1/files/upload-url", "user-1", `{"expiresIn":0}`)
		testutil.AssertStatus(t, rec, http.StatusBadRequest)
	})

	t.Run("without a user", func(t *testing.T) {
		rec := testutil.Do(newServer(t), http.MethodPost, "/api/v1/files/upload-url", "", "")
		testutil.AssertStatus(t, rec, http.StatusUnauthorized)
	})
}

func TestGetUserAssetsDownloadUrl(t *testing.T) {
	t.Run("issues a URL for the user's asset", func(t *testing.T) {
		rec := testutil.Do(newServer(t), http.MethodGet, "/api/v1/files/user-assets/download-url?assetType=qualification-certifications&assetId="+fileID, "user-1", "")
		testutil.AssertJSON(t, rec, http.StatusOK, `{"downloadUrl":"https://assets/qualification-certifications/user-1/`+fileID+`","expireDateTime":"2026-01-02T03:04:05Z"}`)
	})

	t.Run("unknown asset type", func(t *testing.T) {
		rec := testutil.Do(newServer(t), http.MethodGet, "/api/v1/files/user-assets/download-url?assetType=other&assetId="+fileID, "user-1", "")
		testutil.AssertStatus(t, rec, http.StatusBadRequest)
	})
}
