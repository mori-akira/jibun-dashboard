// Package share implements the Share API: public, token-based read access to shared data.
//
// These routes have no JWT authorizer. The token of a shared link decides whose data is returned
// and which data types are visible.
package share

import (
	"context"
	"net/http"
	"sort"
	"time"

	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/config"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/defaults"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/share"
	"github.com/mori-akira/jibun-dashboard/api/internal/portfolio"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// The repositories are declared as interfaces on the consumer side, so tests can pass fakes.

type SharedLinkReader interface {
	GetByToken(ctx context.Context, token string) (*repository.SharedLinkItem, error)
}

type SettingReader interface {
	Get(ctx context.Context, userID string) (*repository.SettingItem, error)
}

type SalaryReader interface {
	FindByUser(ctx context.Context, userID string) ([]repository.SalaryItem, error)
}

// FinancialAssetReader reads the histories that the values are calculated from.
type FinancialAssetReader = portfolio.Reader

type QualificationReader interface {
	FindByUser(ctx context.Context, userID string) ([]repository.QualificationItem, error)
}

type VocabularyReader interface {
	FindByUser(ctx context.Context, userID string) ([]repository.VocabularyItem, error)
}

type VocabularyTagReader interface {
	FindByUser(ctx context.Context, userID string) ([]repository.VocabularyTagItem, error)
	FindByIDs(ctx context.Context, userID string, tagIDs []string) ([]repository.VocabularyTagItem, error)
}

// Deps holds what the handler needs.
type Deps struct {
	SharedLinks     SharedLinkReader
	Settings        SettingReader
	Salaries        SalaryReader
	FinancialAssets FinancialAssetReader
	Qualifications  QualificationReader
	Vocabularies    VocabularyReader
	VocabularyTags  VocabularyTagReader
	// Now returns the current time. Leave it nil to use time.Now.
	Now func() time.Time
}

// Handler implements the generated StrictServerInterface.
type Handler struct {
	Deps
}

// Compile-time check that Handler implements every operation of the Share tag.
var _ gen.StrictServerInterface = (*Handler)(nil)

func NewHandler(deps Deps) *Handler {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &Handler{Deps: deps}
}

// Register mounts the Share routes on mux under basePath (e.g. "/api/v1").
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

func (h *Handler) GetShareInfo(ctx context.Context, req gen.GetShareInfoRequestObject) (gen.GetShareInfoResponseObject, error) {
	link, err := h.validateToken(ctx, req.Token.String())
	if err != nil {
		return nil, err
	}
	return gen.GetShareInfo200JSONResponse(toSharedLinkBase(link)), nil
}

func (h *Handler) GetShareSetting(ctx context.Context, req gen.GetShareSettingRequestObject) (gen.GetShareSettingResponseObject, error) {
	link, err := h.validateToken(ctx, req.Token.String())
	if err != nil {
		return nil, err
	}
	item, err := h.Settings.Get(ctx, link.UserID)
	if err != nil {
		return nil, err
	}
	// A missing setting is not saved here (unlike GetSettings), so the public Share API stays read-only.
	// The response is the same either way.
	return gen.GetShareSetting200JSONResponse(defaults.Setting(item)), nil
}

func (h *Handler) GetShareSalaries(ctx context.Context, req gen.GetShareSalariesRequestObject) (gen.GetShareSalariesResponseObject, error) {
	link, err := h.validateTokenFor(ctx, req.Token.String(), openapi.SharedLinkBaseDataTypesSalary)
	if err != nil {
		return nil, err
	}
	items, err := h.Salaries.FindByUser(ctx, link.UserID)
	if err != nil {
		return nil, err
	}
	res := make([]openapi.Salary, 0, len(items))
	for _, item := range items {
		s, err := convert.Salary(item)
		if err != nil {
			return nil, err
		}
		res = append(res, s)
	}
	return gen.GetShareSalaries200JSONResponse(res), nil
}

// GetShareFinancialAssetHoldings returns the holdings on baseDate (today when omitted), valued with the latest prices then.
func (h *Handler) GetShareFinancialAssetHoldings(ctx context.Context, req gen.GetShareFinancialAssetHoldingsRequestObject) (gen.GetShareFinancialAssetHoldingsResponseObject, error) {
	p, err := h.loadPortfolio(ctx, req.Token.String())
	if err != nil {
		return nil, err
	}
	date := portfolio.Today(h.Now())
	if req.Params.BaseDate != nil {
		date = req.Params.BaseDate.Format(convert.DateLayout)
	}
	list, err := p.Holdings(date)
	if err != nil {
		return nil, err
	}
	return gen.GetShareFinancialAssetHoldings200JSONResponse(list), nil
}

func (h *Handler) GetShareFinancialAssetTransitions(ctx context.Context, req gen.GetShareFinancialAssetTransitionsRequestObject) (gen.GetShareFinancialAssetTransitionsResponseObject, error) {
	p, err := h.loadPortfolio(ctx, req.Token.String())
	if err != nil {
		return nil, err
	}
	list, err := p.Transitions("", "", "", portfolio.Today(h.Now()))
	if err != nil {
		return nil, err
	}
	return gen.GetShareFinancialAssetTransitions200JSONResponse(list), nil
}

// loadPortfolio reads the financial assets of the user who shared the link.
func (h *Handler) loadPortfolio(ctx context.Context, token string) (*portfolio.Portfolio, error) {
	link, err := h.validateTokenFor(ctx, token, openapi.SharedLinkBaseDataTypesFinancialAsset)
	if err != nil {
		return nil, err
	}
	return portfolio.Load(ctx, h.FinancialAssets, link.UserID)
}

func (h *Handler) GetShareQualifications(ctx context.Context, req gen.GetShareQualificationsRequestObject) (gen.GetShareQualificationsResponseObject, error) {
	link, err := h.validateTokenFor(ctx, req.Token.String(), openapi.SharedLinkBaseDataTypesQualification)
	if err != nil {
		return nil, err
	}
	items, err := h.Qualifications.FindByUser(ctx, link.UserID)
	if err != nil {
		return nil, err
	}
	res := make([]openapi.Qualification, 0, len(items))
	for _, item := range items {
		q, err := convert.Qualification(item)
		if err != nil {
			return nil, err
		}
		// The certificate file is private even when qualifications are shared.
		q.CertificationAssetId = nil
		res = append(res, q)
	}
	return gen.GetShareQualifications200JSONResponse(res), nil
}

func (h *Handler) GetShareVocabularies(ctx context.Context, req gen.GetShareVocabulariesRequestObject) (gen.GetShareVocabulariesResponseObject, error) {
	link, err := h.validateTokenFor(ctx, req.Token.String(), openapi.SharedLinkBaseDataTypesVocabulary)
	if err != nil {
		return nil, err
	}
	items, err := h.Vocabularies.FindByUser(ctx, link.UserID)
	if err != nil {
		return nil, err
	}
	tags, err := h.VocabularyTags.FindByIDs(ctx, link.UserID, collectTagIDs(items))
	if err != nil {
		return nil, err
	}
	tagByID := make(map[string]repository.VocabularyTagItem, len(tags))
	for _, t := range tags {
		tagByID[t.VocabularyTagID] = t
	}

	// Most recently updated first. The timestamps share one format, so comparing strings is enough.
	sort.SliceStable(items, func(i, j int) bool { return items[i].UpdatedDateTime > items[j].UpdatedDateTime })

	res := make([]openapi.Vocabulary, 0, len(items))
	for _, item := range items {
		v, err := convert.Vocabulary(item, tagByID)
		if err != nil {
			return nil, err
		}
		res = append(res, v)
	}
	return gen.GetShareVocabularies200JSONResponse(res), nil
}

func (h *Handler) GetShareVocabularyTags(ctx context.Context, req gen.GetShareVocabularyTagsRequestObject) (gen.GetShareVocabularyTagsResponseObject, error) {
	link, err := h.validateTokenFor(ctx, req.Token.String(), openapi.SharedLinkBaseDataTypesVocabulary)
	if err != nil {
		return nil, err
	}
	items, err := h.VocabularyTags.FindByUser(ctx, link.UserID)
	if err != nil {
		return nil, err
	}
	res := make([]openapi.VocabularyTag, 0, len(items))
	for _, item := range items {
		t, err := convert.VocabularyTag(item)
		if err != nil {
			return nil, err
		}
		res = append(res, t)
	}
	return gen.GetShareVocabularyTags200JSONResponse(res), nil
}

// collectTagIDs returns the distinct tag IDs referenced by the vocabularies, in first-seen order.
func collectTagIDs(items []repository.VocabularyItem) []string {
	seen := map[string]bool{}
	var ids []string
	for _, item := range items {
		for _, id := range item.TagIDs {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	return ids
}

// NewFromDynamoDB builds the handler with the DynamoDB repositories.
func NewFromDynamoDB(db repository.DynamoDB, cfg config.Config) *Handler {
	return NewHandler(Deps{
		SharedLinks:     repository.NewSharedLinkRepository(db, cfg),
		Settings:        repository.NewSettingRepository(db, cfg),
		Salaries:        repository.NewSalaryRepository(db, cfg),
		FinancialAssets: repository.NewFinancialAssetRepository(db, cfg),
		Qualifications:  repository.NewQualificationRepository(db, cfg),
		Vocabularies:    repository.NewVocabularyRepository(db, cfg),
		VocabularyTags:  repository.NewVocabularyTagRepository(db, cfg),
	})
}

// Mount registers the Share routes with the shared dependencies. It is an app.RegisterFunc.
func Mount(mux *http.ServeMux, deps app.Deps) {
	Register(mux, deps.Config.BasePath, NewFromDynamoDB(deps.DynamoDB, deps.Config))
}
