// Package financialasset implements the FinancialAsset API: the securities the signed-in user holds, registered
// from the CSV files of the brokers (read by the front), and their value now and at the end of each month.
//
// Holdings and prices are stored as histories, and every amount is calculated from them on request.
package financialasset

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/financialasset"
	"github.com/mori-akira/jibun-dashboard/api/internal/queue"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

// jst decides what today is. It is fixed, so it does not need the time zone database in the Lambda.
var jst = time.FixedZone("JST", 9*60*60)

type Store interface {
	FindSnapshots(ctx context.Context, userID string) ([]repository.FinancialAssetSnapshotItem, error)
	FindSecurities(ctx context.Context, userID string) ([]repository.FinancialAssetSecurityItem, error)
	FindPrices(ctx context.Context, userID string) ([]repository.FinancialAssetPriceItem, error)
	GetSecurity(ctx context.Context, userID, securityID string) (*repository.FinancialAssetSecurityItem, error)
	SetSecurityAssetType(ctx context.Context, userID, securityID, assetType, updatedAt string) error
	SaveImport(ctx context.Context, in repository.FinancialAssetImport) error
	SaveHoldings(ctx context.Context, snapshots []repository.FinancialAssetSnapshotItem, price *repository.FinancialAssetPriceItem) error
	DeleteSnapshot(ctx context.Context, userID, snapshotKey string, stalePrices []repository.FinancialAssetPriceItem) error
}

type PriceTaskStore interface {
	GetByID(ctx context.Context, taskID string) (*repository.FinancialAssetPriceTaskItem, error)
	GetLatest(ctx context.Context, userID string) (*repository.FinancialAssetPriceTaskItem, error)
	Put(ctx context.Context, item repository.FinancialAssetPriceTaskItem) error
}

// PriceQueue receives a message per price task for the financial-asset-price-update batch.
type PriceQueue interface {
	SendJSON(ctx context.Context, v any) error
}

type Deps struct {
	Store      Store
	PriceTasks PriceTaskStore
	PriceQueue PriceQueue
	NewID      func() uuid.UUID
	Now        func() time.Time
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

// Register mounts the FinancialAsset routes on mux under basePath (e.g. "/api/v1").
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

// Mount registers the FinancialAsset routes with the shared dependencies. It is an app.RegisterFunc.
func Mount(mux *http.ServeMux, deps app.Deps) {
	Register(mux, deps.Config.BasePath, NewHandler(Deps{
		Store:      repository.NewFinancialAssetRepository(deps.DynamoDB, deps.Config),
		PriceTasks: repository.NewFinancialAssetPriceTaskRepository(deps.DynamoDB, deps.Config),
		PriceQueue: queue.New(deps.AWS, deps.Config.FinancialAssetPriceQueueURL, deps.Config.SQSEndpoint),
	}))
}

// GetFinancialAssetHoldings returns the holdings on baseDate (today when omitted), valued with the latest prices then.
func (h *Handler) GetFinancialAssetHoldings(ctx context.Context, req gen.GetFinancialAssetHoldingsRequestObject) (gen.GetFinancialAssetHoldingsResponseObject, error) {
	p, err := h.loadPortfolio(ctx)
	if err != nil {
		return nil, err
	}
	date := h.today()
	if req.Params.BaseDate != nil {
		date = req.Params.BaseDate.Format(convert.DateLayout)
	}
	positions, err := p.at(date)
	if err != nil {
		return nil, err
	}
	list := make([]openapi.FinancialAssetHolding, 0, len(positions))
	for _, pos := range positions {
		holding, err := toHolding(pos)
		if err != nil {
			return nil, err
		}
		list = append(list, holding)
	}
	return gen.GetFinancialAssetHoldings200JSONResponse(list), nil
}

// PutFinancialAssetHoldingsById corrects the holdings of a security in the current snapshots, and records the
// price as today's when it changed: the past keeps the prices it had.
func (h *Handler) PutFinancialAssetHoldingsById(ctx context.Context, req gen.PutFinancialAssetHoldingsByIdRequestObject) (gen.PutFinancialAssetHoldingsByIdResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	p, err := h.loadPortfolio(ctx)
	if err != nil {
		return nil, err
	}
	securityID, today := req.SecurityId.String(), h.today()
	snapshots, err := p.correctHoldings(securityID, today, req.Body.Details)
	if err != nil {
		return nil, err
	}
	price := p.correctPrice(userID, securityID, today, convert.FormatDateTime(h.Now()), req.Body.Price)
	if err := h.Store.SaveHoldings(ctx, snapshots, price); err != nil {
		return nil, err
	}
	return gen.PutFinancialAssetHoldingsById200JSONResponse(openapi.FinancialAssetSecurityId{SecurityId: &req.SecurityId}), nil
}

func (h *Handler) GetFinancialAssetTransitions(ctx context.Context, req gen.GetFinancialAssetTransitionsRequestObject) (gen.GetFinancialAssetTransitionsResponseObject, error) {
	p, err := h.loadPortfolio(ctx)
	if err != nil {
		return nil, err
	}
	var from, to, securityID string
	if v := req.Params.TargetMonthFrom; v != nil {
		from = *v
	}
	if v := req.Params.TargetMonthTo; v != nil {
		to = *v
	}
	if v := req.Params.SecurityId; v != nil {
		securityID = v.String()
	}
	months, err := p.transitions(from, to, securityID, h.today())
	if err != nil {
		return nil, err
	}
	list := make([]openapi.FinancialAssetTransition, 0, len(months))
	for _, m := range months {
		breakdowns := make([]openapi.FinancialAssetTransitionBreakdown, 0, len(m.keys))
		for _, k := range m.keys {
			breakdowns = append(breakdowns, openapi.FinancialAssetTransitionBreakdown{
				AssetType:       openapi.FinancialAssetType(k.assetType),
				Account:         openapi.FinancialAssetAccount(k.account),
				DepositType:     openapi.FinancialAssetDepositType(k.depositType),
				CostAmount:      m.breakdowns[k].cost,
				ValuationAmount: m.breakdowns[k].valuation,
			})
		}
		list = append(list, openapi.FinancialAssetTransition{
			TargetMonth:     m.month,
			CostAmount:      m.total.cost,
			ValuationAmount: m.total.valuation,
			Breakdowns:      breakdowns,
		})
	}
	return gen.GetFinancialAssetTransitions200JSONResponse(list), nil
}

// GetFinancialAssetSnapshots returns the import history, newest baseDate first.
func (h *Handler) GetFinancialAssetSnapshots(ctx context.Context, _ gen.GetFinancialAssetSnapshotsRequestObject) (gen.GetFinancialAssetSnapshotsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	items, err := h.Store.FindSnapshots(ctx, userID)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(items, func(a, b repository.FinancialAssetSnapshotItem) int {
		return cmp.Or(cmp.Compare(b.BaseDate, a.BaseDate), cmp.Compare(a.Account, b.Account))
	})
	list := make([]openapi.FinancialAssetSnapshot, 0, len(items))
	for _, item := range items {
		s, err := toSnapshot(item)
		if err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return gen.GetFinancialAssetSnapshots200JSONResponse(list), nil
}

// PutFinancialAssetSnapshots registers what the account held on baseDate, replacing the snapshot of the same
// account and date. It also adds the securities seen for the first time and the prices of the CSV.
func (h *Handler) PutFinancialAssetSnapshots(ctx context.Context, req gen.PutFinancialAssetSnapshotsRequestObject) (gen.PutFinancialAssetSnapshotsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	baseDate := req.BaseDate.Format(convert.DateLayout)
	if baseDate > h.today() {
		return nil, apperror.BadRequest("Base date must not be in the future.")
	}
	snapshots, securities, prices, err := h.load(ctx, userID)
	if err != nil {
		return nil, err
	}
	in, err := buildImport(userID, string(req.Account), baseDate, convert.FormatDateTime(h.Now()), req.Body.Holdings, snapshots, securities, prices)
	if err != nil {
		return nil, err
	}
	if err := h.Store.SaveImport(ctx, in); err != nil {
		return nil, err
	}
	return gen.PutFinancialAssetSnapshots200JSONResponse(openapi.FinancialAssetSnapshotId{Account: req.Account, BaseDate: req.BaseDate}), nil
}

// DeleteFinancialAssetSnapshots deletes a snapshot and the CSV prices that came only with it.
func (h *Handler) DeleteFinancialAssetSnapshots(ctx context.Context, req gen.DeleteFinancialAssetSnapshotsRequestObject) (gen.DeleteFinancialAssetSnapshotsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	snapshots, err := h.Store.FindSnapshots(ctx, userID)
	if err != nil {
		return nil, err
	}
	key := repository.FinancialAssetSnapshotKey(string(req.Account), req.BaseDate.Format(convert.DateLayout))
	i := slices.IndexFunc(snapshots, func(s repository.FinancialAssetSnapshotItem) bool { return s.SnapshotKey == key })
	if i < 0 {
		return nil, apperror.NotFound("Snapshot not found.")
	}
	prices, err := h.Store.FindPrices(ctx, userID)
	if err != nil {
		return nil, err
	}
	removed := snapshots[i]
	if err := h.Store.DeleteSnapshot(ctx, userID, key, stalePrices(removed, slices.Delete(snapshots, i, i+1), prices)); err != nil {
		return nil, err
	}
	return gen.DeleteFinancialAssetSnapshots204Response{}, nil
}

// PutFinancialAssetSecuritiesById corrects the asset type. A fund cannot become a stock or an ETF, or the reverse:
// its quantity and prices are in another unit, so the amounts would be 10,000 times off.
func (h *Handler) PutFinancialAssetSecuritiesById(ctx context.Context, req gen.PutFinancialAssetSecuritiesByIdRequestObject) (gen.PutFinancialAssetSecuritiesByIdResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	security, err := h.Store.GetSecurity(ctx, userID, req.SecurityId.String())
	if err != nil {
		return nil, err
	}
	if security == nil {
		return nil, apperror.NotFound("Security not found.")
	}
	assetType := string(req.Body.AssetType)
	if priceUnit(assetType) != security.PriceUnit {
		return nil, apperror.BadRequest(fmt.Sprintf("Asset type cannot be changed from %s to %s.", security.AssetType, assetType))
	}
	if err := h.Store.SetSecurityAssetType(ctx, userID, security.SecurityID, assetType, convert.FormatDateTime(h.Now())); err != nil {
		return nil, err
	}
	return gen.PutFinancialAssetSecuritiesById200JSONResponse(openapi.FinancialAssetSecurityId{SecurityId: &req.SecurityId}), nil
}

func (h *Handler) today() string { return h.Now().In(jst).Format(convert.DateLayout) }

func (h *Handler) loadPortfolio(ctx context.Context) (*portfolio, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	snapshots, securities, prices, err := h.load(ctx, userID)
	if err != nil {
		return nil, err
	}
	return newPortfolio(snapshots, securities, prices), nil
}

// load reads the snapshots first: an import running at the same time writes them last,
// so the securities and the prices of every snapshot read are there.
func (h *Handler) load(ctx context.Context, userID string) (
	snapshots []repository.FinancialAssetSnapshotItem,
	securities []repository.FinancialAssetSecurityItem,
	prices []repository.FinancialAssetPriceItem,
	err error,
) {
	if snapshots, err = h.Store.FindSnapshots(ctx, userID); err != nil {
		return nil, nil, nil, err
	}
	if securities, err = h.Store.FindSecurities(ctx, userID); err != nil {
		return nil, nil, nil, err
	}
	if prices, err = h.Store.FindPrices(ctx, userID); err != nil {
		return nil, nil, nil, err
	}
	return snapshots, securities, prices, nil
}

func toHolding(pos position) (openapi.FinancialAssetHolding, error) {
	id, err := uuid.Parse(pos.security.SecurityID)
	if err != nil {
		return openapi.FinancialAssetHolding{}, fmt.Errorf("securityId: %w", err)
	}
	baseDate, err := convert.ParseDate(pos.snapshot.BaseDate)
	if err != nil {
		return openapi.FinancialAssetHolding{}, fmt.Errorf("baseDate of snapshot %s: %w", pos.snapshot.SnapshotKey, err)
	}
	priceDate, err := convert.ParseDate(pos.price.PriceDate)
	if err != nil {
		return openapi.FinancialAssetHolding{}, fmt.Errorf("priceDate of price %s: %w", pos.price.PriceKey, err)
	}
	return openapi.FinancialAssetHolding{
		SecurityId:      id,
		Code:            pos.security.Code,
		Name:            pos.security.Name,
		AssetType:       openapi.FinancialAssetType(pos.security.AssetType),
		Account:         openapi.FinancialAssetAccount(pos.snapshot.Account),
		BaseDate:        baseDate,
		DepositType:     openapi.FinancialAssetDepositType(pos.holding.DepositType),
		Quantity:        pos.holding.Quantity,
		UnitCost:        pos.holding.UnitCost,
		PriceUnit:       pos.security.PriceUnit,
		Price:           pos.price.Price,
		PriceDate:       priceDate,
		PriceSource:     openapi.FinancialAssetPriceSource(pos.price.Source),
		CostAmount:      pos.cost,
		ValuationAmount: pos.valuation,
		ProfitLoss:      pos.valuation - pos.cost,
	}, nil
}

func toSnapshot(item repository.FinancialAssetSnapshotItem) (openapi.FinancialAssetSnapshot, error) {
	baseDate, err := convert.ParseDate(item.BaseDate)
	if err != nil {
		return openapi.FinancialAssetSnapshot{}, fmt.Errorf("baseDate of snapshot %s: %w", item.SnapshotKey, err)
	}
	created, err := convert.ParseDateTime(item.CreatedAt)
	if err != nil {
		return openapi.FinancialAssetSnapshot{}, fmt.Errorf("createdAt of snapshot %s: %w", item.SnapshotKey, err)
	}
	updated, err := convert.ParseDateTime(item.UpdatedAt)
	if err != nil {
		return openapi.FinancialAssetSnapshot{}, fmt.Errorf("updatedAt of snapshot %s: %w", item.SnapshotKey, err)
	}
	return openapi.FinancialAssetSnapshot{
		Account:      openapi.FinancialAssetAccount(item.Account),
		BaseDate:     baseDate,
		HoldingCount: len(item.Holdings),
		CreatedAt:    created,
		UpdatedAt:    updated,
	}, nil
}
