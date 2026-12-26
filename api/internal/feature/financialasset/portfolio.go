package financialasset

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

const monthLayout = "2006-01"

// portfolio values the user's holdings on any date from the snapshots and the price history.
// Dates are yyyy-MM-dd strings, whose order is chronological.
type portfolio struct {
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

func newPortfolio(
	snapshots []repository.FinancialAssetSnapshotItem,
	securities []repository.FinancialAssetSecurityItem,
	prices []repository.FinancialAssetPriceItem,
) *portfolio {
	p := &portfolio{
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

// at returns the positions on the date: for each account, the holdings of its latest snapshot.
// They are ordered by account, then as imported.
func (p *portfolio) at(date string) ([]position, error) {
	var out []position
	for _, account := range slices.Sorted(maps.Keys(p.snapshots)) {
		snapshot, ok := latest(p.snapshots[account], date, func(s repository.FinancialAssetSnapshotItem) string { return s.BaseDate })
		if !ok {
			continue
		}
		for _, h := range snapshot.Holdings {
			security, ok := p.securities[h.SecurityID]
			if !ok {
				return nil, fmt.Errorf("security %s of snapshot %s is missing", h.SecurityID, snapshot.SnapshotKey)
			}
			price, ok := latest(p.prices[h.SecurityID], date, func(i repository.FinancialAssetPriceItem) string { return i.PriceDate })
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

// transitions values the holdings at the end of every month, and on today for the current month.
// It starts at the first month with a snapshot (that holds securityID, when given), or at from when that is later.
// from, to (yyyy-MM) and securityID are optional.
func (p *portfolio) transitions(from, to, securityID, today string) ([]monthly, error) {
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
func (p *portfolio) firstMonth(securityID string) string {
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
