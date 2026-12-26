package salary

import (
	"context"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
	"github.com/mori-akira/jibun-dashboard/api/internal/testutil"
)

const (
	id1   = "11111111-1111-1111-1111-111111111111"
	newID = "22222222-2222-2222-2222-222222222222"
)

var now = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

// fakeSalaries keys the items by userId and targetDate, like the table.
type fakeSalaries struct {
	items map[[2]string]repository.SalaryItem
}

func (f *fakeSalaries) FindByUserBetween(_ context.Context, userID string, from, to *string) ([]repository.SalaryItem, error) {
	var out []repository.SalaryItem
	for k, item := range f.items {
		if k[0] == userID && (from == nil || k[1] >= *from) && (to == nil || k[1] <= *to) {
			out = append(out, item)
		}
	}
	slices.SortFunc(out, func(a, b repository.SalaryItem) int { return strings.Compare(a.TargetDate, b.TargetDate) })
	return out, nil
}

func (f *fakeSalaries) GetByID(_ context.Context, id string) (*repository.SalaryItem, error) {
	for _, item := range f.items {
		if item.SalaryID == id {
			return &item, nil
		}
	}
	return nil, nil
}

func (f *fakeSalaries) Put(_ context.Context, item repository.SalaryItem) error {
	f.items[[2]string{item.UserID, item.TargetDate}] = item
	return nil
}

func (f *fakeSalaries) Delete(_ context.Context, userID, targetDate string) error {
	delete(f.items, [2]string{userID, targetDate})
	return nil
}

type fakeTasks struct {
	items []repository.SalaryOcrTaskItem
}

func (f *fakeTasks) GetByID(_ context.Context, id string) (*repository.SalaryOcrTaskItem, error) {
	for _, t := range f.items {
		if t.TaskID == id {
			return &t, nil
		}
	}
	return nil, nil
}

func (f *fakeTasks) FindByUserAndDate(_ context.Context, userID, date string) ([]repository.SalaryOcrTaskItem, error) {
	var out []repository.SalaryOcrTaskItem
	for _, t := range f.items {
		if t.UserID == userID && t.TargetDate == date {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *fakeTasks) Put(_ context.Context, item repository.SalaryOcrTaskItem) error {
	f.items = append(f.items, item)
	return nil
}

type fakeQueue struct{ sent []any }

func (f *fakeQueue) SendJSON(_ context.Context, v any) error {
	f.sent = append(f.sent, v)
	return nil
}

type env struct {
	salaries *fakeSalaries
	tasks    *fakeTasks
	queue    *fakeQueue
	server   http.Handler
}

func newEnv(t *testing.T) *env {
	e := &env{
		salaries: &fakeSalaries{items: map[[2]string]repository.SalaryItem{
			{"user-1", "2025-04-25"}: {SalaryID: id1, UserID: "user-1", TargetDate: "2025-04-25", Overview: repository.SalaryOverview{GrossIncome: 1}},
		}},
		tasks: &fakeTasks{},
		queue: &fakeQueue{},
	}
	e.server = testutil.Server(t, func(mux *http.ServeMux) {
		Register(mux, "/api/v1", NewHandler(Deps{
			Salaries: e.salaries, OcrTasks: e.tasks, OcrQueue: e.queue,
			NewID: func() uuid.UUID { return uuid.MustParse(newID) },
			Now:   func() time.Time { return now },
		}))
	})
	return e
}

func salaryJSON(date string) string {
	return `{"targetDate":"` + date + `","overview":{"grossIncome":300,"netIncome":250,"operatingTime":160.5,"overtime":1.5,"bonus":0,"bonusTakeHome":0},` +
		`"structure":{"basicSalary":280,"overtimePay":20,"housingAllowance":0,"positionAllowance":0,"other":0},` +
		`"payslipData":[{"key":"pay","data":[{"key":"basic","data":280}]}]}`
}

const monthTaken = `{"errors":[{"errorCode":"INVALID_ARGUMENT","errorLevel":"WARN","errorMessage":"Salary for 2025-04 already exists."}]}`

func TestPostSalaries(t *testing.T) {
	t.Run("creates a salary", func(t *testing.T) {
		e := newEnv(t)
		rec := testutil.Do(e.server, http.MethodPost, "/api/v1/salaries", "user-1", salaryJSON("2025-05-25"))
		testutil.AssertJSON(t, rec, http.StatusCreated, `{"salaryId":"`+newID+`"}`)
		got := e.salaries.items[[2]string{"user-1", "2025-05-25"}]
		want := repository.SalaryItem{
			SalaryID: newID, UserID: "user-1", TargetDate: "2025-05-25",
			Overview:    repository.SalaryOverview{GrossIncome: 300, NetIncome: 250, OperatingTime: 160.5, Overtime: 1.5},
			Structure:   repository.SalaryStructure{BasicSalary: 280, OvertimePay: 20},
			PayslipData: []repository.PayslipCategory{{Key: "pay", Data: []repository.PayslipEntry{{Key: "basic", Data: 280}}}},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("saved %+v\nwant  %+v", got, want)
		}
	})

	t.Run("one salary a month", func(t *testing.T) {
		rec := testutil.Do(newEnv(t).server, http.MethodPost, "/api/v1/salaries", "user-1", salaryJSON("2025-04-01"))
		testutil.AssertJSON(t, rec, http.StatusBadRequest, monthTaken)
	})

	t.Run("another user may use the month", func(t *testing.T) {
		rec := testutil.Do(newEnv(t).server, http.MethodPost, "/api/v1/salaries", "user-2", salaryJSON("2025-04-01"))
		testutil.AssertStatus(t, rec, http.StatusCreated)
	})
}

func TestGetSalaries(t *testing.T) {
	e := newEnv(t)
	_ = e.salaries.Put(context.Background(), repository.SalaryItem{SalaryID: newID, UserID: "user-1", TargetDate: "2025-06-25"})
	tests := []struct {
		query string
		want  []string
	}{
		{"", []string{id1, newID}},
		{"?targetDate=2025-04-25", []string{id1}},
		{"?targetDate=2025-04-24", nil},
		{"?targetDateFrom=2025-05-01", []string{newID}},
		{"?targetDateTo=2025-05-01", []string{id1}},
		{"?targetDateFrom=2025-04-01&targetDateTo=2025-06-30", []string{id1, newID}},
		// The payslip page sends empty values when no period is selected.
		{"?targetDateFrom=&targetDateTo=", []string{id1, newID}},
		{"?targetDateFrom=2025-05-01&targetDateTo=", []string{newID}},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			rec := testutil.Do(e.server, http.MethodGet, "/api/v1/salaries"+tt.query, "user-1", "")
			testutil.AssertStatus(t, rec, http.StatusOK)
			var got []string
			for _, part := range strings.Split(rec.Body.String(), `"salaryId":"`)[1:] {
				got = append(got, part[:36])
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("salaryIds = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPutSalariesById(t *testing.T) {
	t.Run("moving to another date deletes the old item", func(t *testing.T) {
		e := newEnv(t)
		rec := testutil.Do(e.server, http.MethodPut, "/api/v1/salaries/"+id1, "user-1", salaryJSON("2025-05-25"))
		testutil.AssertJSON(t, rec, http.StatusOK, `{"salaryId":"`+id1+`"}`)
		if _, ok := e.salaries.items[[2]string{"user-1", "2025-04-25"}]; ok {
			t.Error("the old item remains")
		}
		if got := e.salaries.items[[2]string{"user-1", "2025-05-25"}]; got.SalaryID != id1 {
			t.Errorf("moved item %+v", got)
		}
	})

	t.Run("its own month is available", func(t *testing.T) {
		rec := testutil.Do(newEnv(t).server, http.MethodPut, "/api/v1/salaries/"+id1, "user-1", salaryJSON("2025-04-01"))
		testutil.AssertStatus(t, rec, http.StatusOK)
	})

	t.Run("another salary's month is not", func(t *testing.T) {
		e := newEnv(t)
		_ = e.salaries.Put(context.Background(), repository.SalaryItem{SalaryID: newID, UserID: "user-1", TargetDate: "2025-06-25"})
		rec := testutil.Do(e.server, http.MethodPut, "/api/v1/salaries/"+newID, "user-1", salaryJSON("2025-04-30"))
		testutil.AssertJSON(t, rec, http.StatusBadRequest, monthTaken)
	})

	t.Run("another user's salary is not found", func(t *testing.T) {
		rec := testutil.Do(newEnv(t).server, http.MethodPut, "/api/v1/salaries/"+id1, "user-2", salaryJSON("2025-04-25"))
		testutil.AssertStatus(t, rec, http.StatusNotFound)
	})
}

func TestDeleteSalariesById(t *testing.T) {
	e := newEnv(t)
	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodDelete, "/api/v1/salaries/"+id1, "user-2", ""), http.StatusNotFound)
	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodDelete, "/api/v1/salaries/"+id1, "user-1", ""), http.StatusNoContent)
	if len(e.salaries.items) != 0 {
		t.Errorf("items %v", e.salaries.items)
	}
}

func TestPostSalaryOcrTasks(t *testing.T) {
	body := `{"fileId":"33333333-3333-3333-3333-333333333333","targetDate":"2025-05-10"}`

	t.Run("saves a pending task and sends it to the queue", func(t *testing.T) {
		e := newEnv(t)
		rec := testutil.Do(e.server, http.MethodPost, "/api/v1/salaries/ocr-tasks", "user-1", body)
		testutil.AssertJSON(t, rec, http.StatusAccepted, `{"ocrTaskId":"`+newID+`"}`)
		wantTask := repository.SalaryOcrTaskItem{
			TaskID: newID, UserID: "user-1", TargetDate: "2025-05-10", Status: "PENDING",
			CreatedAt: "2026-01-02T03:04:05Z", UpdatedAt: "2026-01-02T03:04:05Z",
		}
		if !reflect.DeepEqual(e.tasks.items, []repository.SalaryOcrTaskItem{wantTask}) {
			t.Errorf("tasks %+v", e.tasks.items)
		}
		wantMessage := map[string]string{"ocrTaskId": newID, "userId": "user-1", "targetDate": "2025-05-10", "fileId": "33333333-3333-3333-3333-333333333333"}
		if !reflect.DeepEqual(e.queue.sent, []any{wantMessage}) {
			t.Errorf("sent %v", e.queue.sent)
		}
	})

	t.Run("a task in progress conflicts", func(t *testing.T) {
		e := newEnv(t)
		e.tasks.items = []repository.SalaryOcrTaskItem{{TaskID: id1, UserID: "user-1", TargetDate: "2025-05-10", Status: "RUNNING"}}
		rec := testutil.Do(e.server, http.MethodPost, "/api/v1/salaries/ocr-tasks", "user-1", body)
		testutil.AssertJSON(t, rec, http.StatusConflict,
			`{"errors":[{"errorCode":"INVALID_ARGUMENT","errorLevel":"WARN","errorMessage":"OCR task is already in progress for userId=user-1, targetDate=2025-05-10"}]}`)
		if len(e.queue.sent) != 0 {
			t.Error("sent a message")
		}
	})

	t.Run("a finished task does not", func(t *testing.T) {
		e := newEnv(t)
		e.tasks.items = []repository.SalaryOcrTaskItem{{TaskID: id1, UserID: "user-1", TargetDate: "2025-05-10", Status: "FAILED"}}
		testutil.AssertStatus(t, testutil.Do(e.server, http.MethodPost, "/api/v1/salaries/ocr-tasks", "user-1", body), http.StatusAccepted)
	})

	t.Run("the month must be free", func(t *testing.T) {
		e := newEnv(t)
		rec := testutil.Do(e.server, http.MethodPost, "/api/v1/salaries/ocr-tasks", "user-1", strings.Replace(body, "2025-05-10", "2025-04-10", 1))
		testutil.AssertJSON(t, rec, http.StatusBadRequest, monthTaken)
		if len(e.tasks.items) != 0 || len(e.queue.sent) != 0 {
			t.Error("started a task")
		}
	})
}

func TestGetSalaryOcrTasksById(t *testing.T) {
	e := newEnv(t)
	e.tasks.items = []repository.SalaryOcrTaskItem{{
		TaskID: id1, UserID: "user-1", TargetDate: "2025-05-10", Status: "COMPLETED",
		CreatedAt: "2025-05-10T00:00:00Z", UpdatedAt: "2025-05-10T00:01:00.5+09:00",
	}}
	rec := testutil.Do(e.server, http.MethodGet, "/api/v1/salaries/ocr-tasks/"+id1, "user-1", "")
	testutil.AssertJSON(t, rec, http.StatusOK,
		`{"ocrTaskId":"`+id1+`","status":"COMPLETED","targetDate":"2025-05-10","createdAt":"2025-05-10T00:00:00Z","updatedAt":"2025-05-10T00:01:00.5+09:00"}`)
	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodGet, "/api/v1/salaries/ocr-tasks/"+id1, "user-2", ""), http.StatusNotFound)
}
