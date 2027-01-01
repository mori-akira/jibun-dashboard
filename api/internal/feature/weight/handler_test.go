package weight

import (
	"cmp"
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
	"github.com/mori-akira/jibun-dashboard/api/internal/testutil"
)

const path = "/api/v1/weights"

// fakeStore keeps the items by user and date.
type fakeStore map[[2]string]repository.WeightItem

func (f fakeStore) FindByUser(_ context.Context, userID string) ([]repository.WeightItem, error) {
	var items []repository.WeightItem
	for key, item := range f {
		if key[0] == userID {
			items = append(items, item)
		}
	}
	slices.SortFunc(items, func(a, b repository.WeightItem) int { return cmp.Compare(a.TargetDate, b.TargetDate) })
	return items, nil
}

func (f fakeStore) Get(_ context.Context, userID, targetDate string) (*repository.WeightItem, error) {
	if item, ok := f[[2]string{userID, targetDate}]; ok {
		return &item, nil
	}
	return nil, nil
}

func (f fakeStore) Put(_ context.Context, item repository.WeightItem) error {
	f[[2]string{item.UserID, item.TargetDate}] = item
	return nil
}

func (f fakeStore) Delete(_ context.Context, userID, targetDate string) error {
	delete(f, [2]string{userID, targetDate})
	return nil
}

func seeded() fakeStore {
	return fakeStore{
		{"user-1", "2026-03-10"}: {UserID: "user-1", TargetDate: "2026-03-10", Weight: 65.8},
		{"user-1", "2026-03-12"}: {UserID: "user-1", TargetDate: "2026-03-12", Weight: 66},
		{"user-2", "2026-03-11"}: {UserID: "user-2", TargetDate: "2026-03-11", Weight: 50.1},
	}
}

// newServer starts at 2026-03-15 08:00 JST, when the date in UTC is still 03-14.
func newServer(t *testing.T, store fakeStore) http.Handler {
	t.Helper()
	return testutil.Server(t, func(mux *http.ServeMux) {
		Register(mux, "/api/v1", NewHandler(Deps{
			Weights: store,
			Now:     func() time.Time { return time.Date(2026, 3, 14, 23, 0, 0, 0, time.UTC) },
		}))
	})
}

func TestGetWeights(t *testing.T) {
	t.Run("returns only the user's weights", func(t *testing.T) {
		rec := testutil.Do(newServer(t, seeded()), http.MethodGet, path, "user-1", "")
		testutil.AssertJSON(t, rec, http.StatusOK, `[{"targetDate":"2026-03-10","weight":65.8},{"targetDate":"2026-03-12","weight":66}]`)
	})

	t.Run("empty list", func(t *testing.T) {
		rec := testutil.Do(newServer(t, seeded()), http.MethodGet, path, "user-3", "")
		testutil.AssertJSON(t, rec, http.StatusOK, `[]`)
	})

	t.Run("without a user", func(t *testing.T) {
		rec := testutil.Do(newServer(t, seeded()), http.MethodGet, path, "", "")
		testutil.AssertStatus(t, rec, http.StatusUnauthorized)
	})
}

func TestPutWeights(t *testing.T) {
	for name, date := range map[string]string{
		"creates a record":    "2026-03-11",
		"replaces the record": "2026-03-10",
		"today in Japan":      "2026-03-15",
	} {
		t.Run(name, func(t *testing.T) {
			store := seeded()
			rec := testutil.Do(newServer(t, store), http.MethodPut, path+"/"+date, "user-1", `{"weight":64.3}`)
			testutil.AssertJSON(t, rec, http.StatusOK, `{"targetDate":"`+date+`"}`)
			want := repository.WeightItem{UserID: "user-1", TargetDate: date, Weight: 64.3}
			if got := store[[2]string{"user-1", date}]; got != want {
				t.Errorf("saved %+v, want %+v", got, want)
			}
			if got := store[[2]string{"user-2", "2026-03-11"}].Weight; got != 50.1 {
				t.Errorf("another user's weight became %v", got)
			}
		})
	}

	for name, tt := range map[string]struct{ date, body, message string }{
		"future date":        {"2026-03-16", `{"weight":64.3}`, "future"},
		"invalid date":       {"2026-02-30", `{"weight":64.3}`, ""},
		"empty body":         {"2026-03-11", "", ""},
		"without a weight":   {"2026-03-11", `{}`, ""},
		"two decimal places": {"2026-03-11", `{"weight":64.35}`, ""},
		"too light":          {"2026-03-11", `{"weight":0.9}`, ""},
		"too heavy":          {"2026-03-11", `{"weight":500.1}`, ""},
	} {
		t.Run(name, func(t *testing.T) {
			store := seeded()
			rec := testutil.Do(newServer(t, store), http.MethodPut, path+"/"+tt.date, "user-1", tt.body)
			testutil.AssertStatus(t, rec, http.StatusBadRequest)
			if !strings.Contains(rec.Body.String(), tt.message) {
				t.Errorf("body = %s, want it to contain %q", rec.Body, tt.message)
			}
			if len(store) != len(seeded()) {
				t.Error("saved an invalid weight")
			}
		})
	}
}

func TestDeleteWeights(t *testing.T) {
	t.Run("deletes the record", func(t *testing.T) {
		store := seeded()
		rec := testutil.Do(newServer(t, store), http.MethodDelete, path+"/2026-03-10", "user-1", "")
		testutil.AssertStatus(t, rec, http.StatusNoContent)
		if _, ok := store[[2]string{"user-1", "2026-03-10"}]; ok || len(store) != 2 {
			t.Errorf("left %v", store)
		}
	})

	t.Run("date that only another user has", func(t *testing.T) {
		store := seeded()
		rec := testutil.Do(newServer(t, store), http.MethodDelete, path+"/2026-03-11", "user-1", "")
		testutil.AssertJSON(t, rec, http.StatusNotFound, `{"errors":[{"errorCode":"INVALID_ARGUMENT","errorLevel":"WARN","errorMessage":"Weight not found."}]}`)
		if len(store) != 3 {
			t.Error("deleted another user's weight")
		}
	})
}
