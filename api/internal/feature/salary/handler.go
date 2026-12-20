// Package salary implements the Salary API: the signed-in user's monthly salaries,
// and the OCR tasks that read a payslip into a salary (run by the salary-ocr batch through SQS).
package salary

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/salary"
	"github.com/mori-akira/jibun-dashboard/api/internal/queue"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

type SalaryStore interface {
	FindByUserBetween(ctx context.Context, userID string, from, to *string) ([]repository.SalaryItem, error)
	GetByID(ctx context.Context, salaryID string) (*repository.SalaryItem, error)
	Put(ctx context.Context, item repository.SalaryItem) error
	Delete(ctx context.Context, userID, targetDate string) error
}

type OcrTaskStore interface {
	GetByID(ctx context.Context, taskID string) (*repository.SalaryOcrTaskItem, error)
	FindByUserAndDate(ctx context.Context, userID, targetDate string) ([]repository.SalaryOcrTaskItem, error)
	Put(ctx context.Context, item repository.SalaryOcrTaskItem) error
}

// OcrQueue receives a message per OCR task for the salary-ocr batch.
type OcrQueue interface {
	SendJSON(ctx context.Context, v any) error
}

type Deps struct {
	Salaries SalaryStore
	OcrTasks OcrTaskStore
	OcrQueue OcrQueue
	NewID    func() uuid.UUID
	Now      func() time.Time
}

// Handler implements the generated StrictServerInterface.
type Handler struct {
	Deps
}

var _ gen.StrictServerInterface = (*Handler)(nil)

func NewHandler(deps Deps) *Handler {
	if deps.NewID == nil {
		deps.NewID = uuid.New
	}
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &Handler{Deps: deps}
}

// Register mounts the Salary routes on mux under basePath (e.g. "/api/v1").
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

// Mount registers the Salary routes with the shared dependencies. It is an app.RegisterFunc.
func Mount(mux *http.ServeMux, deps app.Deps) {
	Register(mux, deps.Config.BasePath, NewHandler(Deps{
		Salaries: repository.NewSalaryRepository(deps.DynamoDB, deps.Config),
		OcrTasks: repository.NewSalaryOcrTaskRepository(deps.DynamoDB, deps.Config),
		OcrQueue: queue.New(deps.AWS, deps.Config.SalaryOcrQueueURL, deps.Config.SQSEndpoint),
	}))
}

// GetSalaries returns the user's salaries, oldest first: those of targetDate when it is given,
// else those between targetDateFrom and targetDateTo.
func (h *Handler) GetSalaries(ctx context.Context, req gen.GetSalariesRequestObject) (gen.GetSalariesResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	from, to := formatDate(p.TargetDateFrom), formatDate(p.TargetDateTo)
	if p.TargetDate != nil {
		from = formatDate(p.TargetDate)
		to = from
	}
	items, err := h.Salaries.FindByUserBetween(ctx, userID, from, to)
	if err != nil {
		return nil, err
	}
	list := make([]openapi.Salary, 0, len(items))
	for _, item := range items {
		s, err := convert.Salary(item)
		if err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return gen.GetSalaries200JSONResponse(list), nil
}

// PostSalaries creates a salary. A user has at most one salary a month.
func (h *Handler) PostSalaries(ctx context.Context, req gen.PostSalariesRequestObject) (gen.PostSalariesResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, apperror.BadRequest("Request body is required.")
	}
	id := h.NewID()
	item := toItem(*req.Body, userID, id.String())
	if err := h.requireMonthAvailable(ctx, userID, item.TargetDate, ""); err != nil {
		return nil, err
	}
	if err := h.Salaries.Put(ctx, item); err != nil {
		return nil, err
	}
	return gen.PostSalaries201JSONResponse(openapi.SalaryId{SalaryId: &id}), nil
}

func (h *Handler) GetSalariesById(ctx context.Context, req gen.GetSalariesByIdRequestObject) (gen.GetSalariesByIdResponseObject, error) {
	item, err := h.findOwn(ctx, req.SalaryId)
	if err != nil {
		return nil, err
	}
	s, err := convert.Salary(*item)
	if err != nil {
		return nil, err
	}
	return gen.GetSalariesById200JSONResponse(s), nil
}

// PutSalariesById replaces the user's salary. targetDate is the sort key, so moving the salary
// to another date writes a new item and deletes the old one.
func (h *Handler) PutSalariesById(ctx context.Context, req gen.PutSalariesByIdRequestObject) (gen.PutSalariesByIdResponseObject, error) {
	if req.Body == nil {
		return nil, apperror.BadRequest("Request body is required.")
	}
	current, err := h.findOwn(ctx, req.SalaryId)
	if err != nil {
		return nil, err
	}
	item := toItem(*req.Body, current.UserID, current.SalaryID)
	if err := h.requireMonthAvailable(ctx, item.UserID, item.TargetDate, item.SalaryID); err != nil {
		return nil, err
	}
	if err := h.Salaries.Put(ctx, item); err != nil {
		return nil, err
	}
	if current.TargetDate != item.TargetDate {
		if err := h.Salaries.Delete(ctx, current.UserID, current.TargetDate); err != nil {
			return nil, err
		}
	}
	return gen.PutSalariesById200JSONResponse(openapi.SalaryId{SalaryId: &req.SalaryId}), nil
}

func (h *Handler) DeleteSalariesById(ctx context.Context, req gen.DeleteSalariesByIdRequestObject) (gen.DeleteSalariesByIdResponseObject, error) {
	current, err := h.findOwn(ctx, req.SalaryId)
	if err != nil {
		return nil, err
	}
	if err := h.Salaries.Delete(ctx, current.UserID, current.TargetDate); err != nil {
		return nil, err
	}
	return gen.DeleteSalariesById204Response{}, nil
}

// GetSalaryOcrTasks returns the user's OCR tasks for the date, the most recently updated last.
func (h *Handler) GetSalaryOcrTasks(ctx context.Context, req gen.GetSalaryOcrTasksRequestObject) (gen.GetSalaryOcrTasksResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	items, err := h.OcrTasks.FindByUserAndDate(ctx, userID, req.Params.TargetDate.Format(convert.DateLayout))
	if err != nil {
		return nil, err
	}
	list := make([]openapi.SalaryOcrTask, 0, len(items))
	for _, item := range items {
		t, err := toOcrTask(item)
		if err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return gen.GetSalaryOcrTasks200JSONResponse(list), nil
}

func (h *Handler) GetSalaryOcrTasksById(ctx context.Context, req gen.GetSalaryOcrTasksByIdRequestObject) (gen.GetSalaryOcrTasksByIdResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	item, err := h.OcrTasks.GetByID(ctx, req.OcrTaskId.String())
	if err != nil {
		return nil, err
	}
	if item == nil || item.UserID != userID {
		return nil, apperror.NotFound("OCR task not found.")
	}
	t, err := toOcrTask(*item)
	if err != nil {
		return nil, err
	}
	return gen.GetSalaryOcrTasksById200JSONResponse(t), nil
}

// PostSalaryOcrTasks starts reading the uploaded payslip (fileId) into the salary of targetDate.
// It saves a PENDING task and sends it to the salary-ocr batch, which updates the task.
func (h *Handler) PostSalaryOcrTasks(ctx context.Context, req gen.PostSalaryOcrTasksRequestObject) (gen.PostSalaryOcrTasksResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, apperror.BadRequest("Request body is required.")
	}
	targetDate := req.Body.TargetDate.Format(convert.DateLayout)
	existing, err := h.OcrTasks.FindByUserAndDate(ctx, userID, targetDate)
	if err != nil {
		return nil, err
	}
	for _, t := range existing {
		if t.Status == string(openapi.SalaryOcrTaskStatusPENDING) || t.Status == string(openapi.SalaryOcrTaskStatusRUNNING) {
			return nil, apperror.Conflict(fmt.Sprintf("OCR task is already in progress for userId=%s, targetDate=%s", userID, targetDate))
		}
	}
	if err := h.requireMonthAvailable(ctx, userID, targetDate, ""); err != nil {
		return nil, err
	}
	id := h.NewID()
	now := convert.FormatDateTime(h.Now())
	task := repository.SalaryOcrTaskItem{
		TaskID:     id.String(),
		UserID:     userID,
		TargetDate: targetDate,
		Status:     string(openapi.SalaryOcrTaskStatusPENDING),
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := h.OcrTasks.Put(ctx, task); err != nil {
		return nil, err
	}
	message := map[string]string{
		"ocrTaskId":  task.TaskID,
		"userId":     userID,
		"targetDate": targetDate,
		"fileId":     req.Body.FileId.String(),
	}
	if err := h.OcrQueue.SendJSON(ctx, message); err != nil {
		return nil, err
	}
	return gen.PostSalaryOcrTasks202JSONResponse(openapi.SalaryOcrTaskId{OcrTaskId: &id}), nil
}

// findOwn returns the salary, or a 404 when it does not exist or belongs to another user.
func (h *Handler) findOwn(ctx context.Context, id openapi_types.UUID) (*repository.SalaryItem, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	item, err := h.Salaries.GetByID(ctx, id.String())
	if err != nil {
		return nil, err
	}
	if item == nil || item.UserID != userID {
		return nil, apperror.NotFound("Salary not found.")
	}
	return item, nil
}

// requireMonthAvailable rejects a salary for a month that already has another one (other than excludeID).
func (h *Handler) requireMonthAvailable(ctx context.Context, userID, targetDate, excludeID string) error {
	d, err := time.Parse(convert.DateLayout, targetDate)
	if err != nil {
		return fmt.Errorf("parse targetDate: %w", err)
	}
	first := time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
	from, to := first.Format(convert.DateLayout), first.AddDate(0, 1, -1).Format(convert.DateLayout)
	items, err := h.Salaries.FindByUserBetween(ctx, userID, &from, &to)
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.SalaryID != excludeID {
			return apperror.BadRequest(fmt.Sprintf("Salary for %s already exists.", first.Format("2006-01")))
		}
	}
	return nil
}

func toItem(b openapi.SalaryBase, userID, salaryID string) repository.SalaryItem {
	o, s := b.Overview, b.Structure
	payslip := make([]repository.PayslipCategory, 0, len(b.PayslipData))
	for _, c := range b.PayslipData {
		entries := make([]repository.PayslipEntry, 0, len(c.Data))
		for _, e := range c.Data {
			entries = append(entries, repository.PayslipEntry{Key: e.Key, Data: e.Data})
		}
		payslip = append(payslip, repository.PayslipCategory{Key: c.Key, Data: entries})
	}
	return repository.SalaryItem{
		SalaryID:   salaryID,
		UserID:     userID,
		TargetDate: b.TargetDate.Format(convert.DateLayout),
		Overview: repository.SalaryOverview{
			GrossIncome:   o.GrossIncome,
			NetIncome:     o.NetIncome,
			OperatingTime: o.OperatingTime,
			Overtime:      o.Overtime,
			Bonus:         o.Bonus,
			BonusTakeHome: o.BonusTakeHome,
		},
		Structure: repository.SalaryStructure{
			BasicSalary:       s.BasicSalary,
			OvertimePay:       s.OvertimePay,
			HousingAllowance:  s.HousingAllowance,
			PositionAllowance: s.PositionAllowance,
			Other:             s.Other,
		},
		PayslipData: payslip,
	}
}

func toOcrTask(item repository.SalaryOcrTaskItem) (openapi.SalaryOcrTask, error) {
	id, err := uuid.Parse(item.TaskID)
	if err != nil {
		return openapi.SalaryOcrTask{}, fmt.Errorf("taskId: %w", err)
	}
	targetDate, err := convert.ParseDate(item.TargetDate)
	if err != nil {
		return openapi.SalaryOcrTask{}, fmt.Errorf("targetDate of OCR task %s: %w", item.TaskID, err)
	}
	created, err := convert.ParseDateTime(item.CreatedAt)
	if err != nil {
		return openapi.SalaryOcrTask{}, fmt.Errorf("createdAt of OCR task %s: %w", item.TaskID, err)
	}
	updated, err := convert.ParseDateTime(item.UpdatedAt)
	if err != nil {
		return openapi.SalaryOcrTask{}, fmt.Errorf("updatedAt of OCR task %s: %w", item.TaskID, err)
	}
	return openapi.SalaryOcrTask{
		OcrTaskId:  &id,
		Status:     openapi.SalaryOcrTaskStatus(item.Status),
		TargetDate: targetDate,
		CreatedAt:  created,
		UpdatedAt:  updated,
	}, nil
}

func formatDate(d *openapi_types.Date) *string {
	if d == nil {
		return nil
	}
	s := d.Format(convert.DateLayout)
	return &s
}
