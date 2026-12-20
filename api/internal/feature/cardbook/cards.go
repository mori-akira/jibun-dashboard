package cardbook

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/cardbook"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// GetCardbookCards returns the cards of the user's cardbook, oldest first.
func (h *Handler) GetCardbookCards(ctx context.Context, req gen.GetCardbookCardsRequestObject) (gen.GetCardbookCardsResponseObject, error) {
	cardbook, err := h.findCardbook(ctx, req.CardbookId)
	if err != nil {
		return nil, err
	}
	items, err := h.Cards.FindByCardbookID(ctx, cardbook.CardbookID)
	if err != nil {
		return nil, err
	}
	list := make([]openapi.CardbookCard, 0, len(items))
	for _, item := range items {
		c, err := toCard(item)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	slices.SortStableFunc(list, func(a, b openapi.CardbookCard) int { return a.CreatedDateTime.Compare(*b.CreatedDateTime) })
	return gen.GetCardbookCards200JSONResponse(list), nil
}

func (h *Handler) PostCardbookCards(ctx context.Context, req gen.PostCardbookCardsRequestObject) (gen.PostCardbookCardsResponseObject, error) {
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	cardbook, err := h.findCardbook(ctx, req.CardbookId)
	if err != nil {
		return nil, err
	}
	id := h.NewID()
	now := convert.FormatDateTime(h.Now())
	item := repository.CardbookCardItem{
		CardID: id.String(), CardbookID: cardbook.CardbookID, UserID: cardbook.UserID,
		Front: req.Body.Front, Back: req.Body.Back, CreatedDateTime: now, UpdatedDateTime: now,
	}
	if err := h.Cards.Put(ctx, item); err != nil {
		return nil, err
	}
	return gen.PostCardbookCards201JSONResponse(openapi.CardbookCardId{CardId: &id}), nil
}

// PutCardbookCardsById replaces the card, keeping its creation time.
func (h *Handler) PutCardbookCardsById(ctx context.Context, req gen.PutCardbookCardsByIdRequestObject) (gen.PutCardbookCardsByIdResponseObject, error) {
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	existing, err := h.findCard(ctx, req.CardbookId, req.CardId)
	if err != nil {
		return nil, err
	}
	item := *existing
	item.Front = req.Body.Front
	item.Back = req.Body.Back
	item.UpdatedDateTime = convert.FormatDateTime(h.Now())
	if err := h.Cards.Put(ctx, item); err != nil {
		return nil, err
	}
	return gen.PutCardbookCardsById200JSONResponse(openapi.CardbookCardId{CardId: &req.CardId}), nil
}

// DeleteCardbookCardsById deletes the card and its check result.
func (h *Handler) DeleteCardbookCardsById(ctx context.Context, req gen.DeleteCardbookCardsByIdRequestObject) (gen.DeleteCardbookCardsByIdResponseObject, error) {
	card, err := h.findCard(ctx, req.CardbookId, req.CardId)
	if err != nil {
		return nil, err
	}
	if err := h.deleteCard(ctx, card.UserID, card.CardID); err != nil {
		return nil, err
	}
	return gen.DeleteCardbookCardsById204Response{}, nil
}

// findCard returns the user's card in the cardbook, or a 404.
func (h *Handler) findCard(ctx context.Context, cardbookID, cardID openapi_types.UUID) (*repository.CardbookCardItem, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	item, err := h.Cards.Get(ctx, userID, cardID.String())
	if err != nil {
		return nil, err
	}
	if item == nil || item.CardbookID != cardbookID.String() {
		return nil, apperror.NotFound("Card not found.")
	}
	return item, nil
}

func (h *Handler) deleteCard(ctx context.Context, userID, cardID string) error {
	if err := h.CheckResults.Delete(ctx, userID, cardID); err != nil {
		return err
	}
	return h.Cards.Delete(ctx, userID, cardID)
}

// toCard falls back to createdDateTime for cards saved before updatedDateTime existed, as back/ does.
func toCard(item repository.CardbookCardItem) (openapi.CardbookCard, error) {
	id, err := uuid.Parse(item.CardID)
	if err != nil {
		return openapi.CardbookCard{}, fmt.Errorf("cardId: %w", err)
	}
	cardbookID, err := uuid.Parse(item.CardbookID)
	if err != nil {
		return openapi.CardbookCard{}, fmt.Errorf("cardbookId of card %s: %w", item.CardID, err)
	}
	created, err := convert.ParseDateTime(item.CreatedDateTime)
	if err != nil {
		return openapi.CardbookCard{}, fmt.Errorf("createdDateTime of card %s: %w", item.CardID, err)
	}
	updated := created
	if item.UpdatedDateTime != "" {
		if updated, err = convert.ParseDateTime(item.UpdatedDateTime); err != nil {
			return openapi.CardbookCard{}, fmt.Errorf("updatedDateTime of card %s: %w", item.CardID, err)
		}
	}
	return openapi.CardbookCard{
		CardId: &id, CardbookId: &cardbookID, Front: item.Front, Back: item.Back,
		CreatedDateTime: &created, UpdatedDateTime: &updated,
	}, nil
}
