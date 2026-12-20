package cardbook

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/cardbook"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// GetCardbookCheckResults returns the user's check results that found issues and match the query,
// the most recently checked first.
func (h *Handler) GetCardbookCheckResults(ctx context.Context, req gen.GetCardbookCheckResultsRequestObject) (gen.GetCardbookCheckResultsResponseObject, error) {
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
	list := []openapi.CardbookCheckResult{}
	for _, item := range items {
		if p.CardbookId != nil && item.CardbookID != p.CardbookId.String() {
			continue
		}
		if !filter.Match(item.CheckedAt, item.Severity, item.Status) {
			continue
		}
		r, err := toCheckResult(item)
		if err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	convert.SortNewestFirst(list, func(r openapi.CardbookCheckResult) time.Time { return *r.CheckedAt })
	return gen.GetCardbookCheckResults200JSONResponse(list), nil
}

// PutCardbookCheckResultStatusById changes the status of the user's check result.
func (h *Handler) PutCardbookCheckResultStatusById(ctx context.Context, req gen.PutCardbookCheckResultStatusByIdRequestObject) (gen.PutCardbookCheckResultStatusByIdResponseObject, error) {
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
	if item == nil || item.UserID != userID {
		return nil, apperror.NotFound("Check result not found.")
	}
	if err := h.CheckResults.SetStatus(ctx, userID, item.CardID, string(req.Body.Status)); err != nil {
		return nil, err
	}
	return gen.PutCardbookCheckResultStatusById204Response{}, nil
}

func toCheckResult(item repository.CardbookCheckResultItem) (openapi.CardbookCheckResult, error) {
	id, err := uuid.Parse(item.CardbookCheckResultID)
	if err != nil {
		return openapi.CardbookCheckResult{}, fmt.Errorf("cardbookCheckResultId: %w", err)
	}
	cardbookID, err := uuid.Parse(item.CardbookID)
	if err != nil {
		return openapi.CardbookCheckResult{}, fmt.Errorf("cardbookId of check result %s: %w", item.CardbookCheckResultID, err)
	}
	cardID, err := uuid.Parse(item.CardID)
	if err != nil {
		return openapi.CardbookCheckResult{}, fmt.Errorf("cardId of check result %s: %w", item.CardbookCheckResultID, err)
	}
	updatedAt, err := convert.ParseDateTime(item.CardUpdatedAt)
	if err != nil {
		return openapi.CardbookCheckResult{}, fmt.Errorf("cardUpdatedAt of check result %s: %w", item.CardbookCheckResultID, err)
	}
	checkedAt, err := convert.ParseDateTime(item.CheckedAt)
	if err != nil {
		return openapi.CardbookCheckResult{}, fmt.Errorf("checkedAt of check result %s: %w", item.CardbookCheckResultID, err)
	}
	return openapi.CardbookCheckResult{
		CardbookCheckResultId: &id,
		CardbookId:            cardbookID,
		CardId:                cardID,
		Front:                 item.Front,
		Severity:              openapi.CardbookCheckResultSeverity(*item.Severity),
		Status:                openapi.CheckResultStatusValue(item.Status),
		Report:                item.Report,
		CardUpdatedAt:         updatedAt,
		CheckedAt:             &checkedAt,
	}, nil
}
