package vocabulary

import (
	"context"
	"slices"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/vocabulary"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// GetVocabularies returns the user's vocabularies that match the query, the most recently updated first.
// With tagIds, a vocabulary matches when it has any of them.
func (h *Handler) GetVocabularies(ctx context.Context, req gen.GetVocabulariesRequestObject) (gen.GetVocabulariesResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	items, err := h.Vocabularies.FindByUserMatching(ctx, userID, p.VocabularyName, p.Description)
	if err != nil {
		return nil, err
	}
	if p.TagIds != nil && len(*p.TagIds) > 0 {
		wanted := convert.UUIDStrings(p.TagIds)
		items = slices.DeleteFunc(items, func(item repository.VocabularyItem) bool {
			return !slices.ContainsFunc(item.TagIDs, func(id string) bool { return slices.Contains(wanted, id) })
		})
	}
	var tagIDs []string
	for _, item := range items {
		tagIDs = append(tagIDs, item.TagIDs...)
	}
	slices.Sort(tagIDs)
	tagByID, err := h.tagsByID(ctx, userID, slices.Compact(tagIDs))
	if err != nil {
		return nil, err
	}
	list := make([]openapi.Vocabulary, 0, len(items))
	for _, item := range items {
		v, err := convert.Vocabulary(item, tagByID)
		if err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	convert.SortNewestFirst(list, func(v openapi.Vocabulary) time.Time { return *v.UpdatedDateTime })
	return gen.GetVocabularies200JSONResponse(list), nil
}

func (h *Handler) PostVocabularies(ctx context.Context, req gen.PostVocabulariesRequestObject) (gen.PostVocabulariesResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	id := h.NewID()
	now := convert.FormatDateTime(h.Now())
	b := req.Body
	item := repository.VocabularyItem{
		VocabularyID:    id.String(),
		UserID:          userID,
		Name:            b.Name,
		Description:     b.Description,
		TagIDs:          convert.UUIDStrings(b.TagIds),
		CreatedDateTime: now,
		UpdatedDateTime: now,
	}
	if err := h.Vocabularies.Put(ctx, item); err != nil {
		return nil, err
	}
	return gen.PostVocabularies201JSONResponse(openapi.VocabularyId{VocabularyId: &id}), nil
}

func (h *Handler) GetVocabulariesById(ctx context.Context, req gen.GetVocabulariesByIdRequestObject) (gen.GetVocabulariesByIdResponseObject, error) {
	item, err := h.findVocabulary(ctx, req.VocabularyId)
	if err != nil {
		return nil, err
	}
	tagByID, err := h.tagsByID(ctx, item.UserID, item.TagIDs)
	if err != nil {
		return nil, err
	}
	v, err := convert.Vocabulary(*item, tagByID)
	if err != nil {
		return nil, err
	}
	return gen.GetVocabulariesById200JSONResponse(v), nil
}

// PutVocabulariesById replaces the user's vocabulary, keeping its creation time.
func (h *Handler) PutVocabulariesById(ctx context.Context, req gen.PutVocabulariesByIdRequestObject) (gen.PutVocabulariesByIdResponseObject, error) {
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	existing, err := h.findVocabulary(ctx, req.VocabularyId)
	if err != nil {
		return nil, err
	}
	b := req.Body
	item := repository.VocabularyItem{
		VocabularyID:    existing.VocabularyID,
		UserID:          existing.UserID,
		Name:            b.Name,
		Description:     b.Description,
		TagIDs:          convert.UUIDStrings(b.TagIds),
		CreatedDateTime: existing.CreatedDateTime,
		UpdatedDateTime: convert.FormatDateTime(h.Now()),
	}
	if err := h.Vocabularies.Put(ctx, item); err != nil {
		return nil, err
	}
	return gen.PutVocabulariesById200JSONResponse(openapi.VocabularyId{VocabularyId: &req.VocabularyId}), nil
}

func (h *Handler) DeleteVocabulariesById(ctx context.Context, req gen.DeleteVocabulariesByIdRequestObject) (gen.DeleteVocabulariesByIdResponseObject, error) {
	item, err := h.findVocabulary(ctx, req.VocabularyId)
	if err != nil {
		return nil, err
	}
	if err := h.Vocabularies.Delete(ctx, item.UserID, item.VocabularyID); err != nil {
		return nil, err
	}
	return gen.DeleteVocabulariesById204Response{}, nil
}

func (h *Handler) findVocabulary(ctx context.Context, id openapi_types.UUID) (*repository.VocabularyItem, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	item, err := h.Vocabularies.GetByID(ctx, id.String())
	if err != nil {
		return nil, err
	}
	return ownedBy(item, func(v *repository.VocabularyItem) string { return v.UserID }, userID, "Vocabulary not found.")
}

// tagsByID reads the user's tags with the IDs. IDs of deleted tags are missing from the result.
func (h *Handler) tagsByID(ctx context.Context, userID string, tagIDs []string) (map[string]repository.VocabularyTagItem, error) {
	byID := map[string]repository.VocabularyTagItem{}
	if len(tagIDs) == 0 {
		return byID, nil
	}
	tags, err := h.Tags.FindByIDs(ctx, userID, tagIDs)
	if err != nil {
		return nil, err
	}
	for _, t := range tags {
		byID[t.VocabularyTagID] = t
	}
	return byID, nil
}
