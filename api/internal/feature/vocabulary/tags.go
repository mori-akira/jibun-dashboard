package vocabulary

import (
	"context"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/vocabulary"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// GetVocabularyTags returns the user's tags that contain vocabularyTag, in ascending order.
func (h *Handler) GetVocabularyTags(ctx context.Context, req gen.GetVocabularyTagsRequestObject) (gen.GetVocabularyTagsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	items, err := h.Tags.FindByUserMatching(ctx, userID, req.Params.VocabularyTag)
	if err != nil {
		return nil, err
	}
	list := make([]openapi.VocabularyTag, 0, len(items))
	for _, item := range items {
		t, err := convert.VocabularyTag(item)
		if err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return gen.GetVocabularyTags200JSONResponse(list), nil
}

func (h *Handler) PostVocabularyTags(ctx context.Context, req gen.PostVocabularyTagsRequestObject) (gen.PostVocabularyTagsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	id := h.NewID()
	item := repository.VocabularyTagItem{VocabularyTagID: id.String(), UserID: userID, VocabularyTag: req.Body.VocabularyTag, Order: req.Body.Order}
	if err := h.Tags.Put(ctx, item); err != nil {
		return nil, err
	}
	return gen.PostVocabularyTags201JSONResponse(openapi.VocabularyTagId{VocabularyTagId: &id}), nil
}

func (h *Handler) GetVocabularyTagsById(ctx context.Context, req gen.GetVocabularyTagsByIdRequestObject) (gen.GetVocabularyTagsByIdResponseObject, error) {
	item, err := h.findTag(ctx, req.VocabularyTagId)
	if err != nil {
		return nil, err
	}
	t, err := convert.VocabularyTag(*item)
	if err != nil {
		return nil, err
	}
	return gen.GetVocabularyTagsById200JSONResponse(t), nil
}

func (h *Handler) PutVocabularyTagsById(ctx context.Context, req gen.PutVocabularyTagsByIdRequestObject) (gen.PutVocabularyTagsByIdResponseObject, error) {
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	existing, err := h.findTag(ctx, req.VocabularyTagId)
	if err != nil {
		return nil, err
	}
	item := repository.VocabularyTagItem{
		VocabularyTagID: existing.VocabularyTagID, UserID: existing.UserID,
		VocabularyTag: req.Body.VocabularyTag, Order: req.Body.Order,
	}
	if err := h.Tags.Put(ctx, item); err != nil {
		return nil, err
	}
	return gen.PutVocabularyTagsById200JSONResponse(openapi.VocabularyTagId{VocabularyTagId: &req.VocabularyTagId}), nil
}

// DeleteVocabularyTagsById deletes the user's tag. Vocabularies keep its ID, which is skipped when read.
func (h *Handler) DeleteVocabularyTagsById(ctx context.Context, req gen.DeleteVocabularyTagsByIdRequestObject) (gen.DeleteVocabularyTagsByIdResponseObject, error) {
	item, err := h.findTag(ctx, req.VocabularyTagId)
	if err != nil {
		return nil, err
	}
	if err := h.Tags.Delete(ctx, item.UserID, item.VocabularyTagID); err != nil {
		return nil, err
	}
	return gen.DeleteVocabularyTagsById204Response{}, nil
}

func (h *Handler) findTag(ctx context.Context, id openapi_types.UUID) (*repository.VocabularyTagItem, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	item, err := h.Tags.GetByID(ctx, id.String())
	if err != nil {
		return nil, err
	}
	return ownedBy(item, func(t *repository.VocabularyTagItem) string { return t.UserID }, userID, "Vocabulary tag not found.")
}
