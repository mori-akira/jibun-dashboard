package financialasset

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
	"github.com/mori-akira/jibun-dashboard/api/internal/testutil"
)

const base = "/api/v1/financial-assets"

// fakeStore keeps the items by user and sort key, like the tables.
type fakeStore struct {
	snapshots  map[[2]string]repository.FinancialAssetSnapshotItem
	securities map[[2]string]repository.FinancialAssetSecurityItem
	prices     map[[2]string]repository.FinancialAssetPriceItem
}

func ofUser[T any](m map[[2]string]T, user string) []T {
	var out []T
	for _, k := range slices.SortedFunc(maps.Keys(m), func(a, b [2]string) int { return strings.Compare(a[1], b[1]) }) {
		if k[0] == user {
			out = append(out, m[k])
		}
	}
	return out
}

func (f *fakeStore) FindSnapshots(_ context.Context, u string) ([]repository.FinancialAssetSnapshotItem, error) {
	return ofUser(f.snapshots, u), nil
}
func (f *fakeStore) FindSecurities(_ context.Context, u string) ([]repository.FinancialAssetSecurityItem, error) {
	return ofUser(f.securities, u), nil
}
func (f *fakeStore) FindPrices(_ context.Context, u string) ([]repository.FinancialAssetPriceItem, error) {
	return ofUser(f.prices, u), nil
}
func (f *fakeStore) GetSecurity(_ context.Context, u, id string) (*repository.FinancialAssetSecurityItem, error) {
	if s, ok := f.securities[[2]string{u, id}]; ok {
		return &s, nil
	}
	return nil, nil
}
func (f *fakeStore) SetSecurityAssetType(_ context.Context, u, id, assetType, updatedAt string) error {
	s := f.securities[[2]string{u, id}]
	s.AssetType, s.UpdatedAt = assetType, updatedAt
	f.securities[[2]string{u, id}] = s
	return nil
}
func (f *fakeStore) SaveImport(_ context.Context, in repository.FinancialAssetImport) error {
	f.snapshots[[2]string{in.Snapshot.UserID, in.Snapshot.SnapshotKey}] = in.Snapshot
	for _, s := range in.NewSecurities {
		f.securities[[2]string{s.UserID, s.SecurityID}] = s
	}
	for _, p := range in.Prices {
		f.prices[[2]string{p.UserID, p.PriceKey}] = p
	}
	f.deletePrices(in.StalePrices)
	return nil
}
func (f *fakeStore) SaveHoldings(_ context.Context, snapshots []repository.FinancialAssetSnapshotItem, price *repository.FinancialAssetPriceItem) error {
	for _, s := range snapshots {
		f.snapshots[[2]string{s.UserID, s.SnapshotKey}] = s
	}
	if price != nil {
		f.prices[[2]string{price.UserID, price.PriceKey}] = *price
	}
	return nil
}
func (f *fakeStore) DeleteSnapshot(_ context.Context, u, key string, stale []repository.FinancialAssetPriceItem) error {
	delete(f.snapshots, [2]string{u, key})
	f.deletePrices(stale)
	return nil
}
func (f *fakeStore) deletePrices(items []repository.FinancialAssetPriceItem) {
	for _, p := range items {
		delete(f.prices, [2]string{p.UserID, p.PriceKey})
	}
}

type fakeTasks struct {
	items []repository.FinancialAssetPriceTaskItem
}

func (f *fakeTasks) GetByID(_ context.Context, id string) (*repository.FinancialAssetPriceTaskItem, error) {
	for _, t := range f.items {
		if t.TaskID == id {
			return &t, nil
		}
	}
	return nil, nil
}
func (f *fakeTasks) GetLatest(_ context.Context, u string) (*repository.FinancialAssetPriceTaskItem, error) {
	for _, t := range slices.Backward(f.items) {
		if t.UserID == u {
			return &t, nil
		}
	}
	return nil, nil
}
func (f *fakeTasks) Put(_ context.Context, item repository.FinancialAssetPriceTaskItem) error {
	f.items = slices.DeleteFunc(f.items, func(t repository.FinancialAssetPriceTaskItem) bool { return t.TaskID == item.TaskID })
	f.items = append(f.items, item)
	return nil
}

type fakeQueue struct {
	sent []any
	err  error
}

func (f *fakeQueue) SendJSON(_ context.Context, v any) error {
	f.sent = append(f.sent, v)
	return f.err
}

type env struct {
	*testing.T
	store  *fakeStore
	tasks  *fakeTasks
	queue  *fakeQueue
	server http.Handler
	now    time.Time
}

// newEnv starts at 2026-03-15 08:00 JST, when the date in UTC is still 03-14.
func newEnv(t *testing.T) *env {
	e := &env{T: t, now: time.Date(2026, 3, 14, 23, 0, 0, 0, time.UTC), store: &fakeStore{
		snapshots:  map[[2]string]repository.FinancialAssetSnapshotItem{},
		securities: map[[2]string]repository.FinancialAssetSecurityItem{},
		prices:     map[[2]string]repository.FinancialAssetPriceItem{},
	}}
	e.tasks, e.queue = &fakeTasks{}, &fakeQueue{}
	e.server = testutil.Server(t, func(mux *http.ServeMux) {
		Register(mux, "/api/v1", NewHandler(Deps{Store: e.store, PriceTasks: e.tasks, PriceQueue: e.queue, Now: func() time.Time { return e.now }}))
	})
	return e
}

func stock(code string, quantity, cost, price float64) string {
	return fmt.Sprintf(`{"code":%q,"name":"Stock %s","assetType":"stock","depositType":"specific","quantity":%v,"unitCost":%v,"price":%v}`, code, code, quantity, cost, price)
}

func fund(name, deposit string, quantity, cost, price float64, priceDate string) string {
	return fmt.Sprintf(`{"name":%q,"assetType":"fund","depositType":%q,"quantity":%v,"unitCost":%v,"price":%v,"priceDate":%q}`, name, deposit, quantity, cost, price, priceDate)
}

func (e *env) put(status int, path string, holdings ...string) string {
	e.Helper()
	rec := testutil.Do(e.server, http.MethodPut, base+"/snapshots/"+path, "user-1", `{"holdings":[`+strings.Join(holdings, ",")+`]}`)
	testutil.AssertStatus(e.T, rec, status)
	return rec.Body.String()
}

func get[T any](e *env, path string) []T {
	e.Helper()
	rec := testutil.Do(e.server, http.MethodGet, base+path, "user-1", "")
	testutil.AssertStatus(e.T, rec, http.StatusOK)
	var out []T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out == nil {
		e.Fatalf("body %s: %v", rec.Body, err)
	}
	return out
}

func (e *env) holdings(query string) []openapi.FinancialAssetHolding {
	e.Helper()
	return get[openapi.FinancialAssetHolding](e, "/holdings"+query)
}

func (e *env) transitions(query string) string {
	e.Helper()
	var parts []string
	for _, m := range get[openapi.FinancialAssetTransition](e, "/transitions"+query) {
		parts = append(parts, fmt.Sprintf("%s:%d/%d", m.TargetMonth, m.CostAmount, m.ValuationAmount))
	}
	return strings.Join(parts, " ")
}

func (e *env) equal(what string, got, want any) {
	e.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		e.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestHoldingsAreEmptyWithoutImports(t *testing.T) {
	e := newEnv(t)
	e.equal("holdings", len(e.holdings("")), 0)
	e.equal("transitions", e.transitions(""), "")
	e.equal("snapshots", len(get[openapi.FinancialAssetSnapshot](e, "/snapshots")), 0)
}

// Amounts round down like the brokers. A fund is quoted per 10,000 units.
func TestAmounts(t *testing.T) {
	e := newEnv(t)
	e.put(200, "nomura/2026-03-15", fund("Fund", "specific", 12345, 10007, 20011, "2026-03-13"))
	e.put(200, "sbi/2026-03-15", stock("546A", 200, 100, 1301.5), stock("2", 10, 182.7, 90))
	h := e.holdings("")
	e.equal("fund", []any{h[0].CostAmount, h[0].ValuationAmount, h[0].ProfitLoss, h[0].PriceUnit, h[0].PriceDate, h[0].BaseDate},
		"[12353 24703 12350 10000 2026-03-13 2026-03-15]") // 12353.6415 and 24703.5795
	e.equal("stock", []any{*h[1].Code, h[1].ValuationAmount, h[1].PriceDate, h[1].PriceSource}, "[546A 260300 2026-03-15 csv]")
	e.equal("float error", h[2].CostAmount, 1827)
}

func TestSecuritiesMatchAcrossImports(t *testing.T) {
	e := newEnv(t)
	e.put(200, "nomura/2026-03-01",
		fund("ｅＭＡＸＩＳ　Ｓｌｉｍ　（ＴＯＰＩＸ）", "specific", 1, 1, 1, "2026-03-01"),
		fund("ｅＭＡＸＩＳ　Ｓｌｉｍ　（ＴＯＰＩＸ）", "nisa_growth", 1, 1, 1, "2026-03-01"), stock("1489", 1, 1, 1))
	e.put(200, "sbi/2026-03-02", fund("eMAXIS Slim(TOPIX)", "specific", 1, 1, 1, "2026-03-02"), stock(" 1489", 1, 1, 1))
	e.equal("securities", len(e.store.securities), 2)
}

func TestPutRejectsInconsistentImports(t *testing.T) {
	tests := map[string]struct {
		path     string
		holdings []string
		message  string
	}{
		"future base date":    {"sbi/2026-03-16", []string{stock("1", 1, 1, 1)}, "future"},
		"duplicated holding":  {"sbi/2026-03-15", []string{stock("1", 1, 1, 1), stock("1", 2, 1, 1)}, "duplicated"},
		"price after base":    {"sbi/2026-03-10", []string{fund("F", "specific", 1, 1, 1, "2026-03-11")}, "after the base date"},
		"prices differ":       {"sbi/2026-03-10", []string{fund("F", "specific", 1, 1, 1, "2026-03-01"), fund("F", "nisa_growth", 1, 1, 2, "2026-03-01")}, "differ"},
		"unit does not match": {"sbi/2026-03-10", []string{strings.Replace(fund("Known", "specific", 1, 1, 1, "2026-03-01"), `"fund"`, `"etf"`, 1)}, "does not match"},
		"zero quantity":       {"sbi/2026-03-10", []string{stock("1", 0, 1, 1)}, "INVALID_REQUEST_BODY"},
		"unknown account":     {"other/2026-03-10", nil, "account"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			e.put(200, "nomura/2026-01-01", fund("Known", "specific", 1, 1, 1, "2026-01-01"))
			if body := e.put(400, tt.path, tt.holdings...); !strings.Contains(body, tt.message) {
				t.Errorf("body %s does not contain %q", body, tt.message)
			}
			e.equal("snapshots", len(e.store.snapshots), 1)
		})
	}
}

func TestPutReplacesTheSnapshotOfTheSameDate(t *testing.T) {
	e := newEnv(t)
	e.put(200, "sbi/2026-03-01", stock("1", 1, 1, 10), stock("2", 1, 1, 20))
	e.now = e.now.Add(time.Hour)
	e.put(200, "sbi/2026-03-01", stock("1", 5, 1, 11))
	h := e.holdings("")
	e.equal("holdings", []any{len(h), h[0].Quantity, h[0].Price}, "[1 5 11]")
	e.equal("prices", len(e.store.prices), 1)
	s := get[openapi.FinancialAssetSnapshot](e, "/snapshots")
	e.equal("snapshot", []any{len(s), s[0].HoldingCount, s[0].UpdatedAt.Sub(s[0].CreatedAt)}, "[1 1 1h0m0s]")
}

func TestOfficialPriceTakesPrecedence(t *testing.T) {
	e := newEnv(t)
	e.put(200, "nomura/2026-03-10", fund("F", "specific", 10000, 1, 100, "2026-03-09"))
	official := e.store.prices[[2]string{"user-1", ofUser(e.store.prices, "user-1")[0].PriceKey}]
	official.Price, official.Source = 200, sourceMUFG
	e.store.prices[[2]string{"user-1", official.PriceKey}] = official

	e.put(200, "nomura/2026-03-10", fund("F", "specific", 10000, 1, 100, "2026-03-09"))
	h := e.holdings("")
	e.equal("price", []any{h[0].Price, h[0].PriceSource}, "[200 mufg]")

	rec := testutil.Do(e.server, http.MethodDelete, base+"/snapshots/nomura/2026-03-10", "user-1", "")
	testutil.AssertStatus(t, rec, http.StatusNoContent)
	e.equal("official prices kept", len(e.store.prices), 1)
}

// Two imports in a row carry the same fund price, which must survive the deletion of either.
func TestDeleteKeepsPricesOfOtherSnapshots(t *testing.T) {
	e := newEnv(t)
	f := fund("F", "specific", 10000, 1, 100, "2026-03-09")
	e.put(200, "nomura/2026-03-10", f)
	e.put(200, "nomura/2026-03-11", f, stock("1", 1, 1, 1))
	del := func(status int, user string) {
		t.Helper()
		testutil.AssertStatus(t, testutil.Do(e.server, http.MethodDelete, base+"/snapshots/nomura/2026-03-11", user, ""), status)
	}
	del(404, "user-2")
	del(204, "user-1")
	del(404, "user-1")
	h := e.holdings("")
	e.equal("holdings", []any{len(h), h[0].BaseDate, h[0].ValuationAmount}, "[1 2026-03-10 100]")
	e.equal("prices", len(e.store.prices), 1)
}

func TestTransitions(t *testing.T) {
	e := newEnv(t)
	e.put(200, "sbi/2025-12-10", stock("1", 10, 100, 100))
	e.put(200, "sbi/2025-12-20", stock("1", 20, 100, 110))
	e.put(200, "nomura/2026-01-31", fund("F", "nisa_growth", 10000, 500, 600, "2026-01-30"))
	e.put(200, "sbi/2026-02-28")
	// A price of the batch after the last import counts from its date on.
	p := ofUser(e.store.prices, "user-1")
	i := slices.IndexFunc(p, func(p repository.FinancialAssetPriceItem) bool { return p.Price == 600 })
	fundID := p[i].SecurityID
	next := p[i]
	next.PriceDate, next.PriceKey, next.Price = "2026-03-13", repository.FinancialAssetPriceKey(fundID, "2026-03-13"), 700
	e.store.prices[[2]string{"user-1", next.PriceKey}] = next

	e.equal("all", e.transitions(""), "2025-12:2000/2200 2026-01:2500/2800 2026-02:500/600 2026-03:500/700")
	e.equal("range", e.transitions("?targetMonthFrom=2026-01&targetMonthTo=2026-02"), "2026-01:2500/2800 2026-02:500/600")
	e.equal("before and after the data", e.transitions("?targetMonthFrom=2020-01&targetMonthTo=2030-01"), e.transitions(""))
	e.equal("reversed", e.transitions("?targetMonthFrom=2026-02&targetMonthTo=2026-01"), "")
	e.equal("security", e.transitions("?securityId="+fundID), "2026-01:500/600 2026-02:500/600 2026-03:500/700")
	e.equal("unknown security", e.transitions("?securityId=11111111-1111-1111-1111-111111111111"), "")
	e.equal("holdings in the past", e.holdings("?baseDate=2025-12-15")[0].Quantity, 10)

	b := get[openapi.FinancialAssetTransition](e, "/transitions?targetMonthTo=2026-01")[1].Breakdowns
	e.equal("breakdowns", b, "[{nomura fund 500 nisa_growth 600} {sbi stock 2000 specific 2200}]")
}

func TestPutHoldings(t *testing.T) {
	detail := func(account, deposit string, quantity, cost float64) string {
		return fmt.Sprintf(`{"account":%q,"depositType":%q,"quantity":%v,"unitCost":%v}`, account, deposit, quantity, cost)
	}
	// Today is 2026-03-15. SBI and Nomura both hold "1"; Nomura holds it in two deposits, between other securities.
	setup := func(t *testing.T) (*env, string, func(status int, user, id string, price float64, details ...string)) {
		e := newEnv(t)
		e.put(200, "sbi/2026-02-10", stock("1", 5, 100, 100))
		e.put(200, "sbi/2026-03-01", stock("1", 10, 100, 110))
		e.put(200, "nomura/2026-03-02", stock("2", 1, 1, 1), stock("1", 20, 90, 120), strings.Replace(stock("1", 30, 95, 120), "specific", "nisa_growth", 1), stock("3", 1, 1, 1))
		id := ""
		for _, h := range e.holdings("") {
			if *h.Code == "1" {
				id = h.SecurityId.String()
			}
		}
		return e, id, func(status int, user, id string, price float64, details ...string) {
			t.Helper()
			body := fmt.Sprintf(`{"price":%v,"details":[%s]}`, price, strings.Join(details, ","))
			testutil.AssertStatus(t, testutil.Do(e.server, http.MethodPut, base+"/holdings/"+id, user, body), status)
		}
	}
	list := func(e *env, query string) string {
		var parts []string
		for _, h := range e.holdings(query) {
			parts = append(parts, fmt.Sprintf("%s:%s:%s:%v@%v/%v", h.Account, *h.Code, h.DepositType, h.Quantity, h.UnitCost, h.Price))
		}
		return strings.Join(parts, " ")
	}
	all := []string{detail("sbi", "specific", 10, 100), detail("nomura", "specific", 20, 90), detail("nomura", "nisa_growth", 30, 95)}

	t.Run("corrects the current snapshots and records today's price", func(t *testing.T) {
		e, id, put := setup(t)
		before := ofUser(e.store.snapshots, "user-1")
		e.now = e.now.Add(time.Hour)
		put(200, "user-1", id, 130.5, detail("nomura", "nisa_tsumitate", 21, 91), detail("sbi", "specific", 11, 101.5), detail("nomura", "nisa_growth", 30, 95))
		e.equal("holdings", list(e, ""), "nomura:2:specific:1@1/1 nomura:1:nisa_tsumitate:21@91/130.5 nomura:1:nisa_growth:30@95/130.5 nomura:3:specific:1@1/1 sbi:1:specific:11@101.5/130.5")
		h := e.holdings("")[1]
		e.equal("price", []any{h.PriceDate, h.PriceSource, h.BaseDate}, "[2026-03-15 manual 2026-03-02]")
		e.equal("the price of yesterday", e.holdings("?baseDate=2026-03-14")[1].Price, 120)
		e.equal("the older snapshot", list(e, "?baseDate=2026-02-28"), "sbi:1:specific:5@100/100")
		after := ofUser(e.store.snapshots, "user-1")
		e.equal("snapshots", len(after), len(before))
		e.equal("time of the import", after[0].UpdatedAt, before[0].UpdatedAt)
	})

	t.Run("an unchanged price is not recorded", func(t *testing.T) {
		e, id, put := setup(t)
		n := len(e.store.prices)
		put(200, "user-1", id, 120, all...)
		e.equal("prices", len(e.store.prices), n)
	})

	t.Run("the next import replaces the corrections", func(t *testing.T) {
		e, id, put := setup(t)
		put(200, "user-1", id, 130, detail("sbi", "specific", 11, 101), all[1], all[2])
		e.put(200, "sbi/2026-03-15", stock("1", 12, 102, 140))
		holdings := e.holdings("")
		h := holdings[len(holdings)-1]
		e.equal("sbi", []any{h.Quantity, h.UnitCost, h.Price, h.PriceSource}, "[12 102 140 csv]")
	})

	t.Run("rejects", func(t *testing.T) {
		e, id, put := setup(t)
		before := list(e, "")
		put(400, "user-1", id, 130, all[0], all[1], detail("nomura", "specific", 1, 1)) // duplicated deposit
		put(400, "user-1", id, 130, all[1], all[2])                                     // the account sbi is missing
		put(400, "user-1", id, 130)
		put(400, "user-1", id, 130, detail("sbi", "specific", 0, 100), all[1], all[2])
		put(400, "user-1", id, -1, all...)
		put(404, "user-2", id, 130, all...)
		put(404, "user-1", "11111111-1111-1111-1111-111111111111", 130, all...)
		put(401, "", id, 130, all...)
		e.equal("holdings", list(e, ""), before)
		// "2" is only in Nomura.
		put(400, "user-1", e.holdings("")[0].SecurityId.String(), 1, detail("nomura", "specific", 1, 1), detail("sbi", "specific", 1, 1))
	})
}

func TestPutSecurity(t *testing.T) {
	e := newEnv(t)
	e.put(200, "nomura/2026-03-01", stock("1489", 1, 1, 1))
	id := e.holdings("")[0].SecurityId.String()
	put := func(status int, user, id, assetType string) {
		t.Helper()
		testutil.AssertStatus(t, testutil.Do(e.server, http.MethodPut, base+"/securities/"+id, user, `{"assetType":"`+assetType+`"}`), status)
	}
	put(200, "user-1", id, "etf")
	put(400, "user-1", id, "fund")
	put(404, "user-2", id, "etf")
	// The next import says "stock" again and must not undo the correction.
	e.put(200, "nomura/2026-03-02", stock("1489", 2, 1, 1))
	h := e.holdings("")
	e.equal("holding", []any{h[0].AssetType, h[0].Quantity}, "[etf 2]")
}

func TestUsersAreSeparated(t *testing.T) {
	e := newEnv(t)
	e.put(200, "sbi/2026-03-01", stock("1", 1, 1, 1))
	testutil.AssertJSON(t, testutil.Do(e.server, http.MethodGet, base+"/holdings", "user-2", ""), 200, `[]`)
	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodGet, base+"/holdings", "", ""), 401)
}

func TestPriceTasks(t *testing.T) {
	e := newEnv(t)
	post := func(user string) string {
		t.Helper()
		rec := testutil.Do(e.server, http.MethodPost, base+"/price-tasks", user, "")
		testutil.AssertStatus(t, rec, http.StatusAccepted)
		var body struct{ TaskID string }
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return body.TaskID
	}
	status := func(want int, user, id string) string {
		t.Helper()
		rec := testutil.Do(e.server, http.MethodGet, base+"/price-tasks/"+id, user, "")
		testutil.AssertStatus(t, rec, want)
		var body struct{ Status string }
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		return body.Status
	}

	first := post("user-1")
	e.equal("message", e.queue.sent, "[map[taskId:"+first+" userId:user-1]]")
	e.equal("status", status(200, "user-1", first), "PENDING")
	status(404, "user-2", first)
	e.equal("task while one is in progress", post("user-1"), first)
	if post("user-2") == first {
		t.Error("another user got the same task")
	}

	e.now = e.now.Add(priceTaskTimeout)
	e.equal("status after the timeout", status(200, "user-1", first), "FAILED")
	second := post("user-1")
	if second == first {
		t.Error("a timed out task must not block a new one")
	}

	done, _ := e.tasks.GetByID(context.Background(), second)
	done.Status = "COMPLETED"
	_ = e.tasks.Put(context.Background(), *done)
	if post("user-1") == second {
		t.Error("a completed task must not be returned again")
	}
}

func TestPriceTaskFailsWhenTheQueueIsDown(t *testing.T) {
	e := newEnv(t)
	e.queue.err = errors.New("down")
	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodPost, base+"/price-tasks", "user-1", ""), 500)
	e.equal("status", e.tasks.items[0].Status, "FAILED")
}
