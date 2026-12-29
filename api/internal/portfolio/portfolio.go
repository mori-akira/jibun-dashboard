// Package portfolio values the securities a user holds, now and at the end of each month, from the stored histories
// of holdings and prices. The financialasset and share features use it.
package portfolio

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

const monthLayout = "2006-01"

// Portfolio values the user's holdings on any date from the snapshots and the price history.
// Dates are yyyy-MM-dd strings, whose order is chronological.
type Portfolio struct {
	snapshots  map[string][]repository.FinancialAssetSnapshotItem // by account, oldest first
	securities map[string]repository.FinancialAssetSecurityItem   // by securityId
	prices     map[string][]repository.FinancialAssetPriceItem    // by securityId, oldest first
}

// position is a holding valued with the latest price on a date.
type position struct {
	snapshot  repository.FinancialAssetSnapshotItem
	holding   repository.FinancialAssetHolding
	security  repository.FinancialAssetSecurityItem
	price     repository.FinancialAssetPriceItem
	cost      int64
	valuation int64
}

// Reader reads the histories of a user.
type Reader interface {
	FindSnapshots(ctx context.Context, userID string) ([]repository.FinancialAssetSnapshotItem, error)
	FindSecurities(ctx context.Context, userID string) ([]repository.FinancialAssetSecurityItem, error)
	FindPrices(ctx context.Context, userID string) ([]repository.FinancialAssetPriceItem, error)
}

// jst decides what today is. It is fixed, so it does not need the time zone database in the Lambda.
var jst = time.FixedZone("JST", 9*60*60)

// Today returns the date in Japan.
func Today(now time.Time) string { return now.In(jst).Format(convert.DateLayout) }

// Read reads the snapshots first: an import running at the same time writes them last,
// so the securities and the prices of every snapshot read are there.
func Read(ctx context.Context, r Reader, userID string) (
	snapshots []repository.FinancialAssetSnapshotItem,
	securities []repository.FinancialAssetSecurityItem,
	prices []repository.FinancialAssetPriceItem,
	err error,
) {
	if snapshots, err = r.FindSnapshots(ctx, userID); err != nil {
		return nil, nil, nil, err
	}
	if securities, err = r.FindSecurities(ctx, userID); err != nil {
		return nil, nil, nil, err
	}
	if prices, err = r.FindPrices(ctx, userID); err != nil {
		return nil, nil, nil, err
	}
	return snapshots, securities, prices, nil
}

// Load reads the histories of the user.
func Load(ctx context.Context, r Reader, userID string) (*Portfolio, error) {
	snapshots, securities, prices, err := Read(ctx, r, userID)
	if err != nil {
		return nil, err
	}
	return newPortfolio(snapshots, securities, prices), nil
}

func newPortfolio(
	snapshots []repository.FinancialAssetSnapshotItem,
	securities []repository.FinancialAssetSecurityItem,
	prices []repository.FinancialAssetPriceItem,
) *Portfolio {
	p := &Portfolio{
		snapshots:  map[string][]repository.FinancialAssetSnapshotItem{},
		securities: map[string]repository.FinancialAssetSecurityItem{},
		prices:     map[string][]repository.FinancialAssetPriceItem{},
	}
	for _, s := range snapshots {
		p.snapshots[s.Account] = append(p.snapshots[s.Account], s)
	}
	for _, list := range p.snapshots {
		slices.SortFunc(list, func(a, b repository.FinancialAssetSnapshotItem) int { return cmp.Compare(a.BaseDate, b.BaseDate) })
	}
	for _, s := range securities {
		p.securities[s.SecurityID] = s
	}
	for _, item := range prices {
		p.prices[item.SecurityID] = append(p.prices[item.SecurityID], item)
	}
	for _, list := range p.prices {
		slices.SortFunc(list, func(a, b repository.FinancialAssetPriceItem) int { return cmp.Compare(a.PriceDate, b.PriceDate) })
	}
	return p
}

// Accounts returns the accounts with a snapshot, sorted.
func (p *Portfolio) Accounts() []string { return slices.Sorted(maps.Keys(p.snapshots)) }

// SnapshotAt returns the latest snapshot of the account on the date.
func (p *Portfolio) SnapshotAt(account, date string) (repository.FinancialAssetSnapshotItem, bool) {
	return latest(p.snapshots[account], date, func(s repository.FinancialAssetSnapshotItem) string { return s.BaseDate })
}

// PriceAt returns the latest price of the security on the date.
func (p *Portfolio) PriceAt(securityID, date string) (repository.FinancialAssetPriceItem, bool) {
	return latest(p.prices[securityID], date, func(i repository.FinancialAssetPriceItem) string { return i.PriceDate })
}

// Holdings returns the holdings on the date, valued with the latest prices then.
func (p *Portfolio) Holdings(date string) ([]openapi.FinancialAssetHolding, error) {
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
	return list, nil
}

// at returns the positions on the date: for each account, the holdings of its latest snapshot.
// They are ordered by account, then as imported.
func (p *Portfolio) at(date string) ([]position, error) {
	var out []position
	for _, account := range p.Accounts() {
		snapshot, ok := p.SnapshotAt(account, date)
		if !ok {
			continue
		}
		for _, h := range snapshot.Holdings {
			security, ok := p.securities[h.SecurityID]
			if !ok {
				return nil, fmt.Errorf("security %s of snapshot %s is missing", h.SecurityID, snapshot.SnapshotKey)
			}
			price, ok := p.PriceAt(h.SecurityID, date)
			if !ok {
				return nil, fmt.Errorf("price of security %s on %s is missing", h.SecurityID, date)
			}
			out = append(out, position{
				snapshot: snapshot, holding: h, security: security, price: price,
				cost:      amount(h.Quantity, h.UnitCost, security.PriceUnit),
				valuation: amount(h.Quantity, price.Price, security.PriceUnit),
			})
		}
	}
	return out, nil
}

// breakdownKey is a combination that the front can group by.
type breakdownKey struct{ assetType, account, depositType string }

type totals struct{ cost, valuation int64 }

type monthly struct {
	month      string // yyyy-MM
	total      totals
	keys       []breakdownKey // sorted
	breakdowns map[breakdownKey]totals
}

// Transitions values the holdings at the end of every month, and on today for the current month.
// It starts at the first month with a snapshot (that holds securityID, when given), or at from when that is later.
// from, to (yyyy-MM) and securityID are optional.
func (p *Portfolio) Transitions(from, to, securityID, today string) ([]openapi.FinancialAssetTransition, error) {
	months, err := p.transitions(from, to, securityID, today)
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
	return list, nil
}

func (p *Portfolio) transitions(from, to, securityID, today string) ([]monthly, error) {
	start := max(p.firstMonth(securityID), from)
	end := today[:len(monthLayout)]
	if to != "" {
		end = min(end, to)
	}
	out := []monthly{}
	if p.firstMonth(securityID) == "" || start > end {
		return out, nil
	}
	first, err := time.Parse(monthLayout, start)
	if err != nil {
		return nil, fmt.Errorf("parse month: %w", err)
	}
	for d := first; d.Format(monthLayout) <= end; d = d.AddDate(0, 1, 0) {
		positions, err := p.at(min(d.AddDate(0, 1, -1).Format(convert.DateLayout), today))
		if err != nil {
			return nil, err
		}
		m := monthly{month: d.Format(monthLayout), breakdowns: map[breakdownKey]totals{}}
		for _, pos := range positions {
			if securityID != "" && pos.holding.SecurityID != securityID {
				continue
			}
			key := breakdownKey{pos.security.AssetType, pos.snapshot.Account, pos.holding.DepositType}
			b := m.breakdowns[key]
			m.breakdowns[key] = totals{b.cost + pos.cost, b.valuation + pos.valuation}
			m.total = totals{m.total.cost + pos.cost, m.total.valuation + pos.valuation}
		}
		m.keys = slices.SortedFunc(maps.Keys(m.breakdowns), func(a, b breakdownKey) int {
			return cmp.Or(strings.Compare(a.assetType, b.assetType), strings.Compare(a.account, b.account), strings.Compare(a.depositType, b.depositType))
		})
		out = append(out, m)
	}
	return out, nil
}

// firstMonth returns the month of the oldest snapshot (that holds securityID, when given), or "" when there is none.
func (p *Portfolio) firstMonth(securityID string) string {
	first := ""
	for _, list := range p.snapshots {
		for _, s := range list {
			if securityID != "" && !slices.ContainsFunc(s.Holdings, func(h repository.FinancialAssetHolding) bool { return h.SecurityID == securityID }) {
				continue
			}
			if month := s.BaseDate[:len(monthLayout)]; first == "" || month < first {
				first = month
			}
		}
	}
	return first
}

// latest returns the last item dated on or before date. items are sorted by date.
func latest[T any](items []T, date string, dateOf func(T) string) (T, bool) {
	i, _ := slices.BinarySearchFunc(items, date, func(item T, d string) int {
		if dateOf(item) <= d {
			return -1
		}
		return 1
	})
	if i == 0 {
		var zero T
		return zero, false
	}
	return items[i-1], true
}

// amount returns quantity * unitPrice / priceUnit in yen, rounded down as the brokers do.
// The small addition keeps a float error from taking one yen off an exact amount.
func amount(quantity, unitPrice float64, priceUnit int) int64 {
	return int64(math.Floor(quantity*unitPrice/float64(priceUnit) + 1e-6))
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
