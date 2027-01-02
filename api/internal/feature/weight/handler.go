// Package weight implements the Weight API: the signed-in user's body weight, at most one record a day,
// and the weight the user aims for.
package weight

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/weight"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

type WeightStore interface {
	FindByUser(ctx context.Context, userID string) ([]repository.WeightItem, error)
	Get(ctx context.Context, userID, targetDate string) (*repository.WeightItem, error)
	Put(ctx context.Context, item repository.WeightItem) error
	Delete(ctx context.Context, userID, targetDate string) error
}

type GoalStore interface {
	Get(ctx context.Context, userID string) (*repository.WeightGoalItem, error)
	Put(ctx context.Context, item repository.WeightGoalItem) error
	Delete(ctx context.Context, userID string) error
}

type Deps struct {
	Weights WeightStore
	Goals   GoalStore
	Now     func() time.Time
}

// Handler implements the generated StrictServerInterface.
type Handler struct {
	Deps
}

var _ gen.StrictServerInterface = (*Handler)(nil)

func NewHandler(deps Deps) *Handler {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &Handler{Deps: deps}
}

// Register mounts the Weight routes on mux under basePath (e.g. "/api/v1").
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

// Mount registers the Weight routes with the shared dependencies. It is an app.RegisterFunc.
func Mount(mux *http.ServeMux, deps app.Deps) {
	Register(mux, deps.Config.BasePath, NewHandler(Deps{
		Weights: repository.NewWeightRepository(deps.DynamoDB, deps.Config),
		Goals:   repository.NewWeightGoalRepository(deps.DynamoDB, deps.Config),
	}))
}

// GetWeights returns every weight of the user, oldest first.
func (h *Handler) GetWeights(ctx context.Context, _ gen.GetWeightsRequestObject) (gen.GetWeightsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	items, err := h.Weights.FindByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	list := make([]openapi.Weight, 0, len(items))
	for _, item := range items {
		date, err := convert.ParseDate(item.TargetDate)
		if err != nil {
			return nil, fmt.Errorf("targetDate of weight: %w", err)
		}
		list = append(list, openapi.Weight{TargetDate: date, Weight: item.Weight})
	}
	return gen.GetWeights200JSONResponse(list), nil
}

// PutWeights records the weight of targetDate, replacing the one already there.
func (h *Handler) PutWeights(ctx context.Context, req gen.PutWeightsRequestObject) (gen.PutWeightsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	targetDate := req.TargetDate.Format(convert.DateLayout)
	if targetDate > convert.Today(h.Now()) {
		return nil, apperror.BadRequest("Target date must not be in the future.")
	}
	item := repository.WeightItem{UserID: userID, TargetDate: targetDate, Weight: req.Body.Weight}
	if err := h.Weights.Put(ctx, item); err != nil {
		return nil, err
	}
	return gen.PutWeights200JSONResponse(openapi.WeightId{TargetDate: req.TargetDate}), nil
}

// DeleteWeights deletes the weight of targetDate, or returns a 404 when there is none.
func (h *Handler) DeleteWeights(ctx context.Context, req gen.DeleteWeightsRequestObject) (gen.DeleteWeightsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	targetDate := req.TargetDate.Format(convert.DateLayout)
	item, err := h.Weights.Get(ctx, userID, targetDate)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, apperror.NotFound("Weight not found.")
	}
	if err := h.Weights.Delete(ctx, userID, targetDate); err != nil {
		return nil, err
	}
	return gen.DeleteWeights204Response{}, nil
}

// GetWeightGoals returns the goal of the user, or an empty object when there is none.
func (h *Handler) GetWeightGoals(ctx context.Context, _ gen.GetWeightGoalsRequestObject) (gen.GetWeightGoalsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	item, err := h.Goals.Get(ctx, userID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return gen.GetWeightGoals200JSONResponse{}, nil
	}
	return gen.GetWeightGoals200JSONResponse{Weight: &item.Weight}, nil
}

// PutWeightGoals sets the goal of the user, replacing the current one.
func (h *Handler) PutWeightGoals(ctx context.Context, req gen.PutWeightGoalsRequestObject) (gen.PutWeightGoalsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	if err := h.Goals.Put(ctx, repository.WeightGoalItem{UserID: userID, Weight: req.Body.Weight}); err != nil {
		return nil, err
	}
	return gen.PutWeightGoals204Response{}, nil
}

// DeleteWeightGoals removes the goal of the user. It succeeds even when there is none.
func (h *Handler) DeleteWeightGoals(ctx context.Context, _ gen.DeleteWeightGoalsRequestObject) (gen.DeleteWeightGoalsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.Goals.Delete(ctx, userID); err != nil {
		return nil, err
	}
	return gen.DeleteWeightGoals204Response{}, nil
}
