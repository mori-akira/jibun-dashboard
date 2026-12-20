package cardbook

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/cardbook"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// GetCardbookQuizHistories returns the user's quiz histories, of one cardbook when cardbookId is given,
// in no particular order, as in back/.
func (h *Handler) GetCardbookQuizHistories(ctx context.Context, req gen.GetCardbookQuizHistoriesRequestObject) (gen.GetCardbookQuizHistoriesResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	items, err := h.QuizHistory.FindByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	list := make([]openapi.CardbookQuizHistory, 0, len(items))
	for _, item := range items {
		if id := req.Params.CardbookId; id != nil && item.CardbookID != id.String() {
			continue
		}
		q, err := toQuizHistory(item)
		if err != nil {
			return nil, err
		}
		list = append(list, q)
	}
	return gen.GetCardbookQuizHistories200JSONResponse(list), nil
}

// PostCardbookQuizHistories saves a finished quiz. The server sets the time and counts the answers.
func (h *Handler) PostCardbookQuizHistories(ctx context.Context, req gen.PostCardbookQuizHistoriesRequestObject) (gen.PostCardbookQuizHistoriesResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	b := req.Body
	id := h.NewID()
	item := repository.CardbookQuizHistoryItem{
		QuizHistoryID: id.String(),
		UserID:        userID,
		CardbookID:    b.CardbookId.String(),
		AnsweredAt:    convert.FormatDateTime(h.Now()),
		QuestionCount: b.QuestionCount,
		Direction:     string(b.Direction),
		Answers:       make([]repository.CardbookQuizHistoryAnswer, 0, len(b.Answers)),
	}
	for _, a := range b.Answers {
		item.Answers = append(item.Answers, repository.CardbookQuizHistoryAnswer{CardID: a.CardId.String(), Result: string(a.Result)})
		switch a.Result {
		case openapi.CardbookQuizHistoryAnswerResultCORRECT:
			item.CorrectCount++
		case openapi.CardbookQuizHistoryAnswerResultINCORRECT:
			item.IncorrectCount++
		}
	}
	if err := h.QuizHistory.Put(ctx, item); err != nil {
		return nil, err
	}
	return gen.PostCardbookQuizHistories201JSONResponse(openapi.CardbookQuizHistoryId{QuizHistoryId: &id}), nil
}

func (h *Handler) DeleteCardbookQuizHistoriesById(ctx context.Context, req gen.DeleteCardbookQuizHistoriesByIdRequestObject) (gen.DeleteCardbookQuizHistoriesByIdResponseObject, error) {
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
	return gen.DeleteCardbookQuizHistoriesById204Response{}, nil
}

func toQuizHistory(item repository.CardbookQuizHistoryItem) (openapi.CardbookQuizHistory, error) {
	id, err := uuid.Parse(item.QuizHistoryID)
	if err != nil {
		return openapi.CardbookQuizHistory{}, fmt.Errorf("quizHistoryId: %w", err)
	}
	cardbookID, err := uuid.Parse(item.CardbookID)
	if err != nil {
		return openapi.CardbookQuizHistory{}, fmt.Errorf("cardbookId of quiz history %s: %w", item.QuizHistoryID, err)
	}
	answeredAt, err := convert.ParseDateTime(item.AnsweredAt)
	if err != nil {
		return openapi.CardbookQuizHistory{}, fmt.Errorf("answeredAt of quiz history %s: %w", item.QuizHistoryID, err)
	}
	answers := make([]openapi.CardbookQuizHistoryAnswer, 0, len(item.Answers))
	for _, a := range item.Answers {
		cardID, err := uuid.Parse(a.CardID)
		if err != nil {
			return openapi.CardbookQuizHistory{}, fmt.Errorf("answers of quiz history %s: %w", item.QuizHistoryID, err)
		}
		answers = append(answers, openapi.CardbookQuizHistoryAnswer{CardId: cardID, Result: openapi.CardbookQuizHistoryAnswerResult(a.Result)})
	}
	return openapi.CardbookQuizHistory{
		QuizHistoryId:  &id,
		CardbookId:     cardbookID,
		AnsweredAt:     answeredAt,
		QuestionCount:  item.QuestionCount,
		Direction:      openapi.CardbookQuizHistoryDirection(item.Direction),
		CorrectCount:   item.CorrectCount,
		IncorrectCount: item.IncorrectCount,
		Answers:        answers,
	}, nil
}
