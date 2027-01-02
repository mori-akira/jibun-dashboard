package weight

import (
	"context"
	"maps"
	"net/http"
	"testing"

	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
	"github.com/mori-akira/jibun-dashboard/api/internal/testutil"
)

const goalPath = "/api/v1/weight-goals"

// fakeGoals keeps the goals by user.
type fakeGoals map[string]float64

func (f fakeGoals) Get(_ context.Context, userID string) (*repository.WeightGoalItem, error) {
	if weight, ok := f[userID]; ok {
		return &repository.WeightGoalItem{UserID: userID, Weight: weight}, nil
	}
	return nil, nil
}

func (f fakeGoals) Put(_ context.Context, item repository.WeightGoalItem) error {
	f[item.UserID] = item.Weight
	return nil
}

func (f fakeGoals) Delete(_ context.Context, userID string) error {
	delete(f, userID)
	return nil
}

func goalServer(t *testing.T, goals fakeGoals) http.Handler {
	t.Helper()
	return testutil.Server(t, func(mux *http.ServeMux) {
		Register(mux, "/api/v1", NewHandler(Deps{Goals: goals}))
	})
}

func TestGetWeightGoals(t *testing.T) {
	server := goalServer(t, fakeGoals{"user-1": 60.5})
	testutil.AssertJSON(t, testutil.Do(server, http.MethodGet, goalPath, "user-1", ""), http.StatusOK, `{"weight":60.5}`)
	testutil.AssertJSON(t, testutil.Do(server, http.MethodGet, goalPath, "user-2", ""), http.StatusOK, `{}`)
	testutil.AssertStatus(t, testutil.Do(server, http.MethodGet, goalPath, "", ""), http.StatusUnauthorized)
}

func TestPutWeightGoals(t *testing.T) {
	for name, tt := range map[string]struct {
		user, body string
		status     int
		want       fakeGoals
	}{
		"creates a goal":     {"user-1", `{"weight":64.3}`, http.StatusNoContent, fakeGoals{"user-1": 64.3, "user-2": 50}},
		"replaces the goal":  {"user-2", `{"weight":48}`, http.StatusNoContent, fakeGoals{"user-2": 48}},
		"empty body":         {"user-2", "", http.StatusBadRequest, fakeGoals{"user-2": 50}},
		"without a weight":   {"user-2", `{}`, http.StatusBadRequest, fakeGoals{"user-2": 50}},
		"two decimal places": {"user-2", `{"weight":64.35}`, http.StatusBadRequest, fakeGoals{"user-2": 50}},
		"too light":          {"user-2", `{"weight":0.9}`, http.StatusBadRequest, fakeGoals{"user-2": 50}},
		"too heavy":          {"user-2", `{"weight":500.1}`, http.StatusBadRequest, fakeGoals{"user-2": 50}},
	} {
		t.Run(name, func(t *testing.T) {
			goals := fakeGoals{"user-2": 50}
			rec := testutil.Do(goalServer(t, goals), http.MethodPut, goalPath, tt.user, tt.body)
			testutil.AssertStatus(t, rec, tt.status)
			if !maps.Equal(goals, tt.want) {
				t.Errorf("goals = %v, want %v", goals, tt.want)
			}
		})
	}
}

func TestDeleteWeightGoals(t *testing.T) {
	goals := fakeGoals{"user-1": 60, "user-2": 50}
	server := goalServer(t, goals)
	// the second time there is no goal
	for range 2 {
		testutil.AssertStatus(t, testutil.Do(server, http.MethodDelete, goalPath, "user-1", ""), http.StatusNoContent)
	}
	if want := (fakeGoals{"user-2": 50}); !maps.Equal(goals, want) {
		t.Errorf("goals = %v, want %v", goals, want)
	}
}
