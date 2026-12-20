// Package vocabulary implements the Vocabulary API: the signed-in user's vocabularies, their tags,
// quiz histories, and the results of the vocabulary-check batch.
package vocabulary

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/vocabulary"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

type VocabularyStore interface {
	FindByUserMatching(ctx context.Context, userID string, name, description *string) ([]repository.VocabularyItem, error)
	GetByID(ctx context.Context, vocabularyID string) (*repository.VocabularyItem, error)
	Put(ctx context.Context, item repository.VocabularyItem) error
	Delete(ctx context.Context, userID, vocabularyID string) error
}

type TagStore interface {
	FindByUserMatching(ctx context.Context, userID string, tag *string) ([]repository.VocabularyTagItem, error)
	FindByIDs(ctx context.Context, userID string, tagIDs []string) ([]repository.VocabularyTagItem, error)
	GetByID(ctx context.Context, tagID string) (*repository.VocabularyTagItem, error)
	Put(ctx context.Context, item repository.VocabularyTagItem) error
	Delete(ctx context.Context, userID, tagID string) error
}

type QuizHistoryStore interface {
	Get(ctx context.Context, userID, quizHistoryID string) (*repository.VocabularyQuizHistoryItem, error)
	FindByUser(ctx context.Context, userID string) ([]repository.VocabularyQuizHistoryItem, error)
	Put(ctx context.Context, item repository.VocabularyQuizHistoryItem) error
	Delete(ctx context.Context, userID, quizHistoryID string) error
}

type CheckResultStore interface {
	FindByUser(ctx context.Context, userID string) ([]repository.VocabularyCheckResultItem, error)
	GetByID(ctx context.Context, checkResultID string) (*repository.VocabularyCheckResultItem, error)
	SetStatus(ctx context.Context, userID, vocabularyID, status string) error
}

type Deps struct {
	Vocabularies VocabularyStore
	Tags         TagStore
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

// Register mounts the Vocabulary routes on mux under basePath (e.g. "/api/v1").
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

// Mount registers the Vocabulary routes with the shared dependencies. It is an app.RegisterFunc.
func Mount(mux *http.ServeMux, deps app.Deps) {
	db, cfg := deps.DynamoDB, deps.Config
	Register(mux, cfg.BasePath, NewHandler(Deps{
		Vocabularies: repository.NewVocabularyRepository(db, cfg),
		Tags:         repository.NewVocabularyTagRepository(db, cfg),
		QuizHistory:  repository.NewVocabularyQuizHistoryRepository(db, cfg),
		CheckResults: repository.NewVocabularyCheckResultRepository(db, cfg),
	}))
}

// ownedBy returns item when it exists and belongs to the user, else a 404 with message.
func ownedBy[T any](item *T, owner func(*T) string, userID, message string) (*T, error) {
	if item == nil || owner(item) != userID {
		return nil, apperror.NotFound(message)
	}
	return item, nil
}
