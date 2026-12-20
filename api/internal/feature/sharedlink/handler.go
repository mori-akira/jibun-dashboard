// Package sharedlink implements the SharedLink API: the links that share the signed-in user's data
// without signing in. The share feature serves the shared data.
package sharedlink

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/config"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/sharedlink"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

type SharedLinkStore interface {
	GetByToken(ctx context.Context, token string) (*repository.SharedLinkItem, error)
	FindByUserID(ctx context.Context, userID string) ([]repository.SharedLinkItem, error)
	Put(ctx context.Context, item repository.SharedLinkItem) error
	Delete(ctx context.Context, token string) error
}

type Deps struct {
	SharedLinks SharedLinkStore
	// BaseURL is the origin of the front. A link's URL is "<BaseURL>/share/<token>".
	BaseURL  string
	NewToken func() string
}

// Handler implements the generated StrictServerInterface.
type Handler struct {
	Deps
}

var _ gen.StrictServerInterface = (*Handler)(nil)

func NewHandler(deps Deps) *Handler {
	if deps.NewToken == nil {
		deps.NewToken = uuid.NewString
	}
	return &Handler{Deps: deps}
}

func NewFromDynamoDB(db repository.DynamoDB, cfg config.Config) *Handler {
	return NewHandler(Deps{SharedLinks: repository.NewSharedLinkRepository(db, cfg), BaseURL: cfg.ShareBaseURL})
}

// Register mounts the SharedLink routes on mux under basePath (e.g. "/api/v1").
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

// Mount registers the SharedLink routes with the shared dependencies. It is an app.RegisterFunc.
func Mount(mux *http.ServeMux, deps app.Deps) {
	Register(mux, deps.Config.BasePath, NewFromDynamoDB(deps.DynamoDB, deps.Config))
}

// GetSharedLinks returns every link of the user, expired ones included.
func (h *Handler) GetSharedLinks(ctx context.Context, _ gen.GetSharedLinksRequestObject) (gen.GetSharedLinksResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	items, err := h.SharedLinks.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	links := make([]openapi.SharedLink, 0, len(items))
	for _, item := range items {
		link, err := h.toSharedLink(item)
		if err != nil {
			return nil, err
		}
		links = append(links, link)
	}
	return gen.GetSharedLinks200JSONResponse(links), nil
}

// PostSharedLinks creates a link with a new random token.
func (h *Handler) PostSharedLinks(ctx context.Context, req gen.PostSharedLinksRequestObject) (gen.PostSharedLinksResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, apperror.BadRequest("Request body is required.")
	}
	dataTypes := make([]string, 0, len(req.Body.DataTypes))
	for _, t := range req.Body.DataTypes {
		dataTypes = append(dataTypes, string(t))
	}
	item := repository.SharedLinkItem{
		Token:     h.NewToken(),
		UserID:    userID,
		DataTypes: dataTypes,
		ExpiresAt: req.Body.ExpiresAt.Format(convert.DateLayout),
	}
	if err := h.SharedLinks.Put(ctx, item); err != nil {
		return nil, err
	}
	link, err := h.toSharedLink(item)
	if err != nil {
		return nil, err
	}
	return gen.PostSharedLinks201JSONResponse(link), nil
}

// DeleteSharedLinksById deletes the user's link. A missing token is not an error, as in back/.
func (h *Handler) DeleteSharedLinksById(ctx context.Context, req gen.DeleteSharedLinksByIdRequestObject) (gen.DeleteSharedLinksByIdResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	token := req.Token.String()
	item, err := h.SharedLinks.GetByToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return gen.DeleteSharedLinksById204Response{}, nil
	}
	if item.UserID != userID {
		return nil, apperror.Forbidden("Token does not belong to user.")
	}
	if err := h.SharedLinks.Delete(ctx, token); err != nil {
		return nil, err
	}
	return gen.DeleteSharedLinksById204Response{}, nil
}

func (h *Handler) toSharedLink(item repository.SharedLinkItem) (openapi.SharedLink, error) {
	token, err := uuid.Parse(item.Token)
	if err != nil {
		return openapi.SharedLink{}, fmt.Errorf("token of shared link: %w", err)
	}
	expiresAt, err := time.Parse(convert.DateLayout, item.ExpiresAt)
	if err != nil {
		return openapi.SharedLink{}, fmt.Errorf("expiresAt of shared link %s: %w", item.Token, err)
	}
	dataTypes := make([]openapi.SharedLinkDataTypes, 0, len(item.DataTypes))
	for _, t := range item.DataTypes {
		dataTypes = append(dataTypes, openapi.SharedLinkDataTypes(t))
	}
	shareURL := h.BaseURL + "/share/" + item.Token
	return openapi.SharedLink{
		Token:     &token,
		DataTypes: dataTypes,
		ExpiresAt: openapi_types.Date{Time: expiresAt},
		ShareUrl:  &shareURL,
	}, nil
}
