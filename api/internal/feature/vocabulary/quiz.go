package vocabulary

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/vocabulary"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// GetVocabularyQuizHistories returns every quiz history of the user, in no particular order, as in back/.
func (h *Handler) GetVocabularyQuizHistories(ctx context.Context, _ gen.GetVocabularyQuizHistoriesRequestObject) (gen.GetVocabularyQuizHistoriesResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	items, err := h.QuizHistory.FindByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	list := make([]openapi.VocabularyQuizHistory, 0, len(items))
	for _, item := range items {
		q, err := toQuizHistory(item)
		if err != nil {
			return nil, err
		}
		list = append(list, q)
	}
	return gen.GetVocabularyQuizHistories200JSONResponse(list), nil
}

// PostVocabularyQuizHistories saves a finished quiz. The server sets the time and counts the answers.
func (h *Handler) PostVocabularyQuizHistories(ctx context.Context, req gen.PostVocabularyQuizHistoriesRequestObject) (gen.PostVocabularyQuizHistoriesResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	b := req.Body
	id := h.NewID()
	item := repository.VocabularyQuizHistoryItem{
		QuizHistoryID: id.String(),
		UserID:        userID,
		AnsweredAt:    convert.FormatDateTime(h.Now()),
		TagIDs:        convert.UUIDStrings(b.TagIds),
		QuestionCount: b.QuestionCount,
		Direction:     string(b.Direction),
		Answers:       make([]repository.VocabularyQuizHistoryAnswer, 0, len(b.Answers)),
	}
	for _, a := range b.Answers {
		item.Answers = append(item.Answers, repository.VocabularyQuizHistoryAnswer{VocabularyID: a.VocabularyId.String(), Result: string(a.Result)})
		switch a.Result {
		case openapi.VocabularyQuizHistoryAnswerResultCORRECT:
			item.CorrectCount++
		case openapi.VocabularyQuizHistoryAnswerResultINCORRECT:
			item.IncorrectCount++
		}
	}
	if err := h.QuizHistory.Put(ctx, item); err != nil {
		return nil, err
	}
	return gen.PostVocabularyQuizHistories201JSONResponse(openapi.VocabularyQuizHistoryId{QuizHistoryId: &id}), nil
}

func (h *Handler) DeleteVocabularyQuizHistoriesById(ctx context.Context, req gen.DeleteVocabularyQuizHistoriesByIdRequestObject) (gen.DeleteVocabularyQuizHistoriesByIdResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	id := req.QuizHistoryId.String()
	item, err := h.QuizHistory.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, apperror.NotFound("Quiz history not found.")
	}
	if err := h.QuizHistory.Delete(ctx, userID, id); err != nil {
		return nil, err
	}
	return gen.DeleteVocabularyQuizHistoriesById204Response{}, nil
}

func toQuizHistory(item repository.VocabularyQuizHistoryItem) (openapi.VocabularyQuizHistory, error) {
	id, err := uuid.Parse(item.QuizHistoryID)
	if err != nil {
		return openapi.VocabularyQuizHistory{}, fmt.Errorf("quizHistoryId: %w", err)
	}
	answeredAt, err := convert.ParseDateTime(item.AnsweredAt)
	if err != nil {
		return openapi.VocabularyQuizHistory{}, fmt.Errorf("answeredAt of quiz history %s: %w", item.QuizHistoryID, err)
	}
	tagIDs := make([]uuid.UUID, 0, len(item.TagIDs))
	for _, t := range item.TagIDs {
		tagID, err := uuid.Parse(t)
		if err != nil {
			return openapi.VocabularyQuizHistory{}, fmt.Errorf("tagIds of quiz history %s: %w", item.QuizHistoryID, err)
		}
		tagIDs = append(tagIDs, tagID)
	}
	answers := make([]openapi.VocabularyQuizHistoryAnswer, 0, len(item.Answers))
	for _, a := range item.Answers {
		vocabularyID, err := uuid.Parse(a.VocabularyID)
		if err != nil {
			return openapi.VocabularyQuizHistory{}, fmt.Errorf("answers of quiz history %s: %w", item.QuizHistoryID, err)
		}
		answers = append(answers, openapi.VocabularyQuizHistoryAnswer{VocabularyId: vocabularyID, Result: openapi.VocabularyQuizHistoryAnswerResult(a.Result)})
	}
	return openapi.VocabularyQuizHistory{
		QuizHistoryId:  &id,
		AnsweredAt:     answeredAt,
		TagIds:         &tagIDs,
		QuestionCount:  item.QuestionCount,
		Direction:      openapi.VocabularyQuizHistoryDirection(item.Direction),
		CorrectCount:   item.CorrectCount,
		IncorrectCount: item.IncorrectCount,
		Answers:        answers,
	}, nil
}
