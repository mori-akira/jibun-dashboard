package cardbook

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/cardbook"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// GetCardbooks returns the user's cardbooks, the most recently updated first.
func (h *Handler) GetCardbooks(ctx context.Context, _ gen.GetCardbooksRequestObject) (gen.GetCardbooksResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	items, err := h.Cardbooks.FindByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	list := make([]openapi.Cardbook, 0, len(items))
	for _, item := range items {
		c, err := toCardbook(item)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	convert.SortNewestFirst(list, func(c openapi.Cardbook) time.Time { return *c.UpdatedDateTime })
	return gen.GetCardbooks200JSONResponse(list), nil
}

func (h *Handler) PostCardbooks(ctx context.Context, req gen.PostCardbooksRequestObject) (gen.PostCardbooksResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	id := h.NewID()
	now := convert.FormatDateTime(h.Now())
	item := repository.CardbookItem{CardbookID: id.String(), UserID: userID, Name: req.Body.Name, CreatedDateTime: now, UpdatedDateTime: now}
	if err := h.Cardbooks.Put(ctx, item); err != nil {
		return nil, err
	}
	return gen.PostCardbooks201JSONResponse(openapi.CardbookId{CardbookId: &id}), nil
}

func (h *Handler) GetCardbooksById(ctx context.Context, req gen.GetCardbooksByIdRequestObject) (gen.GetCardbooksByIdResponseObject, error) {
	item, err := h.findCardbook(ctx, req.CardbookId)
	if err != nil {
		return nil, err
	}
	c, err := toCardbook(*item)
	if err != nil {
		return nil, err
	}
	return gen.GetCardbooksById200JSONResponse(c), nil
}

// PutCardbooksById renames the user's cardbook, keeping its creation time.
func (h *Handler) PutCardbooksById(ctx context.Context, req gen.PutCardbooksByIdRequestObject) (gen.PutCardbooksByIdResponseObject, error) {
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	existing, err := h.findCardbook(ctx, req.CardbookId)
	if err != nil {
		return nil, err
	}
	item := *existing
	item.Name = req.Body.Name
	item.UpdatedDateTime = convert.FormatDateTime(h.Now())
	if err := h.Cardbooks.Put(ctx, item); err != nil {
		return nil, err
	}
	return gen.PutCardbooksById200JSONResponse(openapi.CardbookId{CardbookId: &req.CardbookId}), nil
}

// DeleteCardbooksById deletes the user's cardbook with its cards, their check results and its quiz histories.
// The children go first, so that a failure leaves the cardbook and the deletion can be retried, as in back/.
func (h *Handler) DeleteCardbooksById(ctx context.Context, req gen.DeleteCardbooksByIdRequestObject) (gen.DeleteCardbooksByIdResponseObject, error) {
	cardbook, err := h.findCardbook(ctx, req.CardbookId)
	if err != nil {
		return nil, err
	}
	userID := cardbook.UserID
	cards, err := h.Cards.FindByCardbookID(ctx, cardbook.CardbookID)
	if err != nil {
		return nil, err
	}
	for _, card := range cards {
		if card.UserID != userID {
			continue
		}
		if err := h.deleteCard(ctx, userID, card.CardID); err != nil {
			return nil, err
		}
	}
	histories, err := h.QuizHistory.FindByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, q := range histories {
		if q.CardbookID != cardbook.CardbookID {
			continue
		}
		if err := h.QuizHistory.Delete(ctx, userID, q.QuizHistoryID); err != nil {
			return nil, err
		}
	}
	if err := h.Cardbooks.Delete(ctx, userID, cardbook.CardbookID); err != nil {
		return nil, err
	}
	return gen.DeleteCardbooksById204Response{}, nil
}

// findCardbook returns the user's cardbook, or a 404.
func (h *Handler) findCardbook(ctx context.Context, id openapi_types.UUID) (*repository.CardbookItem, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	item, err := h.Cardbooks.Get(ctx, userID, id.String())
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, apperror.NotFound("Cardbook not found.")
	}
	return item, nil
}

func toCardbook(item repository.CardbookItem) (openapi.Cardbook, error) {
	id, err := uuid.Parse(item.CardbookID)
	if err != nil {
		return openapi.Cardbook{}, fmt.Errorf("cardbookId: %w", err)
	}
	created, err := convert.ParseDateTime(item.CreatedDateTime)
	if err != nil {
		return openapi.Cardbook{}, fmt.Errorf("createdDateTime of cardbook %s: %w", item.CardbookID, err)
	}
	updated, err := convert.ParseDateTime(item.UpdatedDateTime)
	if err != nil {
		return openapi.Cardbook{}, fmt.Errorf("updatedDateTime of cardbook %s: %w", item.CardbookID, err)
	}
	return openapi.Cardbook{CardbookId: &id, Name: item.Name, CreatedDateTime: &created, UpdatedDateTime: &updated}, nil
}
