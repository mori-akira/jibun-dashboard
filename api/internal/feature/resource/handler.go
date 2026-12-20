// Package resource implements the Resource API: static resources such as i18n messages.
package resource

import (
	"context"
	"net/http"

	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/config"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/resource"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

type I18nReader interface {
	FindByLocale(ctx context.Context, localeCode string) ([]repository.I18nItem, error)
}

type Deps struct {
	I18n I18nReader
}

// Handler implements the generated StrictServerInterface.
type Handler struct {
	Deps
}

var _ gen.StrictServerInterface = (*Handler)(nil)

func NewHandler(deps Deps) *Handler {
	return &Handler{Deps: deps}
}

func NewFromDynamoDB(db repository.DynamoDB, cfg config.Config) *Handler {
	return NewHandler(Deps{I18n: repository.NewI18nRepository(db, cfg)})
}

// Register mounts the Resource routes on mux under basePath (e.g. "/api/v1").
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

// Mount registers the Resource routes with the shared dependencies. It is an app.RegisterFunc.
func Mount(mux *http.ServeMux, deps app.Deps) {
	Register(mux, deps.Config.BasePath, NewFromDynamoDB(deps.DynamoDB, deps.Config))
}

// GetResourcesI18n returns every message of a locale. An unknown locale gets no messages, not 404.
// It needs a signed-in user, as in back/, although the messages are the same for everyone.
func (h *Handler) GetResourcesI18n(ctx context.Context, req gen.GetResourcesI18nRequestObject) (gen.GetResourcesI18nResponseObject, error) {
	if _, err := auth.UserID(ctx); err != nil {
		return nil, err
	}
	items, err := h.I18n.FindByLocale(ctx, req.LocaleCode)
	if err != nil {
		return nil, err
	}
	messages := make(map[string]string, len(items))
	for _, item := range items {
		messages[item.MessageKey] = item.Message
	}
	return gen.GetResourcesI18n200JSONResponse{LocaleCode: &req.LocaleCode, Messages: &messages}, nil
}
