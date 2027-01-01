// Package setting implements the Setting API: the signed-in user's display settings.
package setting

import (
	"context"
	"net/http"
	"slices"

	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/config"
	"github.com/mori-akira/jibun-dashboard/api/internal/defaults"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/setting"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

type SettingStore interface {
	Get(ctx context.Context, userID string) (*repository.SettingItem, error)
	Put(ctx context.Context, item repository.SettingItem) error
	PutIfAbsent(ctx context.Context, item repository.SettingItem) (bool, error)
}

type Deps struct {
	Settings SettingStore
}

// Handler implements the generated StrictServerInterface.
type Handler struct {
	Deps
}

var _ gen.StrictServerInterface = (*Handler)(nil)

func NewHandler(deps Deps) *Handler {
	return &Handler{Deps: deps}
}

func NewFromDynamoDB(db repository.DynamoDB, cfg config.Config) *Handler {
	return NewHandler(Deps{Settings: repository.NewSettingRepository(db, cfg)})
}

// Register mounts the Setting routes on mux under basePath (e.g. "/api/v1").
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

// Mount registers the Setting routes with the shared dependencies. It is an app.RegisterFunc.
func Mount(mux *http.ServeMux, deps app.Deps) {
	Register(mux, deps.Config.BasePath, NewFromDynamoDB(deps.DynamoDB, deps.Config))
}

// GetSettings returns the user's setting. A user without one gets the default setting,
// which is saved.
func (h *Handler) GetSettings(ctx context.Context, _ gen.GetSettingsRequestObject) (gen.GetSettingsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	item, err := h.Settings.Get(ctx, userID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		def := defaults.SettingItem(userID)
		saved, err := h.Settings.PutIfAbsent(ctx, def)
		if err != nil {
			return nil, err
		}
		item = &def
		if !saved {
			// Another request saved a setting in the meantime: return that one.
			if item, err = h.Settings.Get(ctx, userID); err != nil {
				return nil, err
			}
		}
	}
	s := defaults.Setting(item)
	s.UserId = &userID
	s.Weight = toWeight(item)
	return gen.GetSettings200JSONResponse(s), nil
}

// toWeight returns the weight setting, without reminders when the user has not set any.
func toWeight(item *repository.SettingItem) *struct {
	ReminderTimes []string `json:"reminderTimes"`
} {
	times := []string{}
	if item != nil && item.Weight != nil && item.Weight.ReminderTimes != nil {
		times = item.Weight.ReminderTimes
	}
	return &struct {
		ReminderTimes []string `json:"reminderTimes"`
	}{times}
}

// PutSettings replaces the user's setting. The userId in the body is ignored.
func (h *Handler) PutSettings(ctx context.Context, req gen.PutSettingsRequestObject) (gen.PutSettingsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, apperror.BadRequest("Request body is required.")
	}
	b := req.Body
	item := repository.SettingItem{
		UserID: userID,
		Salary: &repository.SalarySetting{
			FinancialYearStartMonth: &b.Salary.FinancialYearStartMonth,
			TransitionItemCount:     &b.Salary.TransitionItemCount,
			CompareDataColors:       b.Salary.CompareDataColors,
		},
		FinancialAsset: &repository.FinancialAssetSetting{
			StockColor: &b.FinancialAsset.StockColor,
			EtfColor:   &b.FinancialAsset.EtfColor,
			FundColor:  &b.FinancialAsset.FundColor,
		},
		Qualification: &repository.QualificationSetting{
			RankAColor: &b.Qualification.RankAColor,
			RankBColor: &b.Qualification.RankBColor,
			RankCColor: &b.Qualification.RankCColor,
			RankDColor: &b.Qualification.RankDColor,
		},
	}
	if b.Weight != nil {
		times := slices.Sorted(slices.Values(b.Weight.ReminderTimes))
		if len(slices.Compact(slices.Clone(times))) != len(times) {
			return nil, apperror.BadRequest("Reminder times must not be duplicated.")
		}
		item.Weight = &repository.WeightSetting{ReminderTimes: times}
	}
	if err := h.Settings.Put(ctx, item); err != nil {
		return nil, err
	}
	return gen.PutSettings204Response{}, nil
}
