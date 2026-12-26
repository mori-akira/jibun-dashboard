package financialasset

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/financialasset"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// priceTaskTimeout is when a task that has not finished counts as failed, so that a lost one does not block new ones.
// The batch takes seconds and its Lambda stops after a minute.
const priceTaskTimeout = 5 * time.Minute

// PostFinancialAssetPriceTasks asks the financial-asset-price-update batch to fetch the latest prices of the user's
// securities. While a task is in progress, it returns that task instead of starting another.
func (h *Handler) PostFinancialAssetPriceTasks(ctx context.Context, _ gen.PostFinancialAssetPriceTasksRequestObject) (gen.PostFinancialAssetPriceTasksResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	latest, err := h.PriceTasks.GetLatest(ctx, userID)
	if err != nil {
		return nil, err
	}
	if latest != nil {
		task, err := h.toPriceTask(*latest)
		if err != nil {
			return nil, err
		}
		if inProgress(task.Status) {
			return gen.PostFinancialAssetPriceTasks202JSONResponse(openapi.FinancialAssetPriceTaskId{TaskId: task.TaskId}), nil
		}
	}
	id := h.NewID()
	now := convert.FormatDateTime(h.Now())
	item := repository.FinancialAssetPriceTaskItem{
		TaskID:    id.String(),
		UserID:    userID,
		Status:    string(openapi.FinancialAssetPriceTaskStatusPENDING),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := h.PriceTasks.Put(ctx, item); err != nil {
		return nil, err
	}
	if err := h.PriceQueue.SendJSON(ctx, map[string]string{"taskId": item.TaskID, "userId": userID}); err != nil {
		// Nothing will run the task, so let the user retry at once.
		item.Status = string(openapi.FinancialAssetPriceTaskStatusFAILED)
		return nil, errors.Join(err, h.PriceTasks.Put(ctx, item))
	}
	return gen.PostFinancialAssetPriceTasks202JSONResponse(openapi.FinancialAssetPriceTaskId{TaskId: &id}), nil
}

func (h *Handler) GetFinancialAssetPriceTasksById(ctx context.Context, req gen.GetFinancialAssetPriceTasksByIdRequestObject) (gen.GetFinancialAssetPriceTasksByIdResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	item, err := h.PriceTasks.GetByID(ctx, req.TaskId.String())
	if err != nil {
		return nil, err
	}
	if item == nil || item.UserID != userID {
		return nil, apperror.NotFound("Price task not found.")
	}
	task, err := h.toPriceTask(*item)
	if err != nil {
		return nil, err
	}
	return gen.GetFinancialAssetPriceTasksById200JSONResponse(task), nil
}

func inProgress(s openapi.FinancialAssetPriceTaskStatus) bool {
	return s == openapi.FinancialAssetPriceTaskStatusPENDING || s == openapi.FinancialAssetPriceTaskStatusRUNNING
}

// toPriceTask reports a task that ran out of time as FAILED.
func (h *Handler) toPriceTask(item repository.FinancialAssetPriceTaskItem) (openapi.FinancialAssetPriceTask, error) {
	id, err := uuid.Parse(item.TaskID)
	if err != nil {
		return openapi.FinancialAssetPriceTask{}, fmt.Errorf("taskId: %w", err)
	}
	created, err := convert.ParseDateTime(item.CreatedAt)
	if err != nil {
		return openapi.FinancialAssetPriceTask{}, fmt.Errorf("createdAt of price task %s: %w", item.TaskID, err)
	}
	updated, err := convert.ParseDateTime(item.UpdatedAt)
	if err != nil {
		return openapi.FinancialAssetPriceTask{}, fmt.Errorf("updatedAt of price task %s: %w", item.TaskID, err)
	}
	status := openapi.FinancialAssetPriceTaskStatus(item.Status)
	if inProgress(status) && h.Now().Sub(created) >= priceTaskTimeout {
		status = openapi.FinancialAssetPriceTaskStatusFAILED
	}
	return openapi.FinancialAssetPriceTask{TaskId: &id, Status: status, CreatedAt: created, UpdatedAt: updated}, nil
}
