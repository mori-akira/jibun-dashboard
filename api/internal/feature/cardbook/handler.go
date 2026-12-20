// Package cardbook implements the Cardbook API: the signed-in user's cardbooks, their cards,
// quiz histories, and the results of the cardbook-check batch.
package cardbook

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/cardbook"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

type CardbookStore interface {
	Get(ctx context.Context, userID, cardbookID string) (*repository.CardbookItem, error)
	FindByUser(ctx context.Context, userID string) ([]repository.CardbookItem, error)
	Put(ctx context.Context, item repository.CardbookItem) error
	Delete(ctx context.Context, userID, cardbookID string) error
}

type CardStore interface {
	Get(ctx context.Context, userID, cardID string) (*repository.CardbookCardItem, error)
	FindByCardbookID(ctx context.Context, cardbookID string) ([]repository.CardbookCardItem, error)
	Put(ctx context.Context, item repository.CardbookCardItem) error
	Delete(ctx context.Context, userID, cardID string) error
}

type QuizHistoryStore interface {
	Get(ctx context.Context, userID, quizHistoryID string) (*repository.CardbookQuizHistoryItem, error)
	FindByUser(ctx context.Context, userID string) ([]repository.CardbookQuizHistoryItem, error)
	Put(ctx context.Context, item repository.CardbookQuizHistoryItem) error
	Delete(ctx context.Context, userID, quizHistoryID string) error
}

type CheckResultStore interface {
	FindByUser(ctx context.Context, userID string) ([]repository.CardbookCheckResultItem, error)
	GetByID(ctx context.Context, checkResultID string) (*repository.CardbookCheckResultItem, error)
	SetStatus(ctx context.Context, userID, cardID, status string) error
	Delete(ctx context.Context, userID, cardID string) error
}

type Deps struct {
	Cardbooks    CardbookStore
	Cards        CardStore
	QuizHistory  QuizHistoryStore
	CheckResults CheckResultStore
	NewID        func() uuid.UUID
	Now          func() time.Time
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
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &Handler{Deps: deps}
}

// Register mounts the Cardbook routes on mux under basePath (e.g. "/api/v1").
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

// Mount registers the Cardbook routes with the shared dependencies. It is an app.RegisterFunc.
func Mount(mux *http.ServeMux, deps app.Deps) {
	db, cfg := deps.DynamoDB, deps.Config
	Register(mux, cfg.BasePath, NewHandler(Deps{
		Cardbooks:    repository.NewCardbookRepository(db, cfg),
		Cards:        repository.NewCardbookCardRepository(db, cfg),
		QuizHistory:  repository.NewCardbookQuizHistoryRepository(db, cfg),
		CheckResults: repository.NewCardbookCheckResultRepository(db, cfg),
	}))
}
