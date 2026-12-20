// Package file implements the File API: presigned URLs to upload a file from the browser
// and to download a user asset.
package file

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/file"
	"github.com/mori-akira/jibun-dashboard/api/internal/storage"
)

type Presigner interface {
	PresignUpload(ctx context.Context, userID, fileID string, expiresIn time.Duration) (storage.PresignedURL, error)
	PresignAssetDownload(ctx context.Context, assetType storage.AssetType, userID, assetID string) (storage.PresignedURL, error)
}

type Deps struct {
	Storage Presigner
	NewID   func() uuid.UUID
}

// Handler implements the generated StrictServerInterface.
type Handler struct {
	Deps
}

var _ gen.StrictServerInterface = (*Handler)(nil)

func NewHandler(deps Deps) *Handler {
	if deps.NewID == nil {
		deps.NewID = uuid.New
	}
	return &Handler{Deps: deps}
}

// Register mounts the File routes on mux under basePath (e.g. "/api/v1").
func Register(mux *http.ServeMux, basePath string, h *Handler) {
	strict := gen.NewStrictHandlerWithOptions(h, nil, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  apperror.WriteRequestError,
		ResponseErrorHandlerFunc: apperror.WriteResponseError,
	})
	gen.HandlerWithOptions(strict, gen.StdHTTPServerOptions{
		BaseURL:          basePath,
		BaseRouter:       mux,
		ErrorHandlerFunc: apperror.WriteParamError,
	})
}

// Mount registers the File routes with the shared dependencies. It is an app.RegisterFunc.
func Mount(mux *http.ServeMux, deps app.Deps) {
	Register(mux, deps.Config.BasePath, NewHandler(Deps{Storage: storage.New(deps.AWS, deps.Config)}))
}

// notImplemented answers the operations that only the front's local mock serves.
type notImplemented struct{}

func (notImplemented) VisitUploadFilesMockResponse(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusNotImplemented)
	return nil
}

// UploadFilesMock is served by the front's mock server in local development, not by the API.
// It answers 501, as back/ does.
func (h *Handler) UploadFilesMock(context.Context, gen.UploadFilesMockRequestObject) (gen.UploadFilesMockResponseObject, error) {
	return notImplemented{}, nil
}

// PostUploadUrl issues a URL to upload a file into the uploads bucket.
// Without a fileId in the body, the file gets a new ID.
func (h *Handler) PostUploadUrl(ctx context.Context, req gen.PostUploadUrlRequestObject) (gen.PostUploadUrlResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	fileID := h.NewID()
	var expiresIn time.Duration
	if b := req.Body; b != nil {
		if b.FileId != nil {
			fileID = *b.FileId
		}
		if b.ExpiresIn != nil {
			expiresIn = time.Duration(*b.ExpiresIn) * time.Second
		}
	}
	url, err := h.Storage.PresignUpload(ctx, userID, fileID.String(), expiresIn)
	if err != nil {
		return nil, err
	}
	return gen.PostUploadUrl201JSONResponse(openapi.UploadUrl{
		FileId:         fileID,
		UploadUrl:      url.URL,
		ExpireDateTime: &url.ExpiresAt,
	}), nil
}

// GetUserAssetsDownloadUrl issues a URL to download one of the user's assets.
func (h *Handler) GetUserAssetsDownloadUrl(ctx context.Context, req gen.GetUserAssetsDownloadUrlRequestObject) (gen.GetUserAssetsDownloadUrlResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	url, err := h.Storage.PresignAssetDownload(ctx, storage.AssetType(req.Params.AssetType), userID, req.Params.AssetId.String())
	if err != nil {
		return nil, err
	}
	return gen.GetUserAssetsDownloadUrl200JSONResponse(openapi.DownloadUrl{
		DownloadUrl:    url.URL,
		ExpireDateTime: &url.ExpiresAt,
	}), nil
}
