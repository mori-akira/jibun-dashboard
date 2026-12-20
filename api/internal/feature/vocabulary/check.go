package vocabulary

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/vocabulary"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// GetVocabularyCheckResults returns the user's check results that found issues and match the query,
// the most recently checked first.
func (h *Handler) GetVocabularyCheckResults(ctx context.Context, req gen.GetVocabularyCheckResultsRequestObject) (gen.GetVocabularyCheckResultsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	filter := convert.CheckResultFilter{
		CheckedAtFrom: convert.FormatOptionalDate(p.CheckedAtFrom),
		CheckedAtTo:   convert.FormatOptionalDate(p.CheckedAtTo),
		Severities:    convert.EnumStrings(p.Severities),
		Statuses:      convert.EnumStrings(p.Statuses),
	}
	items, err := h.CheckResults.FindByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	list := []openapi.VocabularyCheckResult{}
	for _, item := range items {
		if !filter.Match(item.CheckedAt, item.Severity, item.Status) {
			continue
		}
		r, err := toCheckResult(item)
		if err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	convert.SortNewestFirst(list, func(r openapi.VocabularyCheckResult) time.Time { return *r.CheckedAt })
	return gen.GetVocabularyCheckResults200JSONResponse(list), nil
}

// PutVocabularyCheckResultStatusById changes the status of the user's check result.
func (h *Handler) PutVocabularyCheckResultStatusById(ctx context.Context, req gen.PutVocabularyCheckResultStatusByIdRequestObject) (gen.PutVocabularyCheckResultStatusByIdResponseObject, error) {
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	item, err := h.CheckResults.GetByID(ctx, req.CheckResultId.String())
	if err != nil {
		return nil, err
	}
	if _, err := ownedBy(item, func(r *repository.VocabularyCheckResultItem) string { return r.UserID }, userID, "Check result not found."); err != nil {
		return nil, err
	}
	if err := h.CheckResults.SetStatus(ctx, userID, item.VocabularyID, string(req.Body.Status)); err != nil {
		return nil, err
	}
	return gen.PutVocabularyCheckResultStatusById204Response{}, nil
}

func toCheckResult(item repository.VocabularyCheckResultItem) (openapi.VocabularyCheckResult, error) {
	id, err := uuid.Parse(item.VocabularyCheckResultID)
	if err != nil {
		return openapi.VocabularyCheckResult{}, fmt.Errorf("vocabularyCheckResultId: %w", err)
	}
	vocabularyID, err := uuid.Parse(item.VocabularyID)
	if err != nil {
		return openapi.VocabularyCheckResult{}, fmt.Errorf("vocabularyId of check result %s: %w", item.VocabularyCheckResultID, err)
	}
	updatedAt, err := convert.ParseDateTime(item.VocabularyUpdatedAt)
	if err != nil {
		return openapi.VocabularyCheckResult{}, fmt.Errorf("vocabularyUpdatedAt of check result %s: %w", item.VocabularyCheckResultID, err)
	}
	checkedAt, err := convert.ParseDateTime(item.CheckedAt)
	if err != nil {
		return openapi.VocabularyCheckResult{}, fmt.Errorf("checkedAt of check result %s: %w", item.VocabularyCheckResultID, err)
	}
	return openapi.VocabularyCheckResult{
		VocabularyCheckResultId: &id,
		VocabularyId:            vocabularyID,
		VocabularyName:          item.VocabularyName,
		Severity:                openapi.VocabularyCheckResultSeverity(*item.Severity),
		Status:                  openapi.CheckResultStatusValue(item.Status),
		Report:                  item.Report,
		VocabularyUpdatedAt:     updatedAt,
		CheckedAt:               &checkedAt,
	}, nil
}
