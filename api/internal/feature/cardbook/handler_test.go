package cardbook

import (
	"context"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
	"github.com/mori-akira/jibun-dashboard/api/internal/testutil"
)

const (
	book1  = "11111111-1111-1111-1111-111111111111"
	book2  = "22222222-2222-2222-2222-222222222222"
	card1  = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	card2  = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	card3  = "cccccccc-cccc-cccc-cccc-cccccccccccc"
	quiz1  = "dddddddd-dddd-dddd-dddd-dddddddddddd"
	quiz2  = "eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee"
	check1 = "ffffffff-ffff-ffff-ffff-ffffffffffff"
	newID  = "99999999-9999-9999-9999-999999999999"
)

var now = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

type fakeCardbooks struct {
	items map[string]repository.CardbookItem
}

func (f *fakeCardbooks) Get(_ context.Context, userID, id string) (*repository.CardbookItem, error) {
	if item, ok := f.items[id]; ok && item.UserID == userID {
		return &item, nil
	}
	return nil, nil
}

func (f *fakeCardbooks) FindByUser(_ context.Context, userID string) ([]repository.CardbookItem, error) {
	var out []repository.CardbookItem
	for _, id := range []string{book1, book2, newID} {
		if item, ok := f.items[id]; ok && item.UserID == userID {
			out = append(out, item)
		}
	}
	return out, nil
}

func (f *fakeCardbooks) Put(_ context.Context, item repository.CardbookItem) error {
	f.items[item.CardbookID] = item
	return nil
}

func (f *fakeCardbooks) Delete(_ context.Context, _, id string) error {
	delete(f.items, id)
	return nil
}

type fakeCards struct {
	items map[string]repository.CardbookCardItem
}

func (f *fakeCards) Get(_ context.Context, userID, id string) (*repository.CardbookCardItem, error) {
	if item, ok := f.items[id]; ok && item.UserID == userID {
		return &item, nil
	}
	return nil, nil
}

func (f *fakeCards) FindByCardbookID(_ context.Context, cardbookID string) ([]repository.CardbookCardItem, error) {
	var out []repository.CardbookCardItem
	for _, id := range []string{card3, card2, card1, newID} {
		if item, ok := f.items[id]; ok && item.CardbookID == cardbookID {
			out = append(out, item)
		}
	}
	return out, nil
}

func (f *fakeCards) Put(_ context.Context, item repository.CardbookCardItem) error {
	f.items[item.CardID] = item
	return nil
}

func (f *fakeCards) Delete(_ context.Context, _, id string) error {
	delete(f.items, id)
	return nil
}

type fakeQuiz struct {
	items map[string]repository.CardbookQuizHistoryItem
}

func (f *fakeQuiz) Get(_ context.Context, userID, id string) (*repository.CardbookQuizHistoryItem, error) {
	if item, ok := f.items[id]; ok && item.UserID == userID {
		return &item, nil
	}
	return nil, nil
}

func (f *fakeQuiz) FindByUser(_ context.Context, userID string) ([]repository.CardbookQuizHistoryItem, error) {
	var out []repository.CardbookQuizHistoryItem
	for _, item := range f.items {
		if item.UserID == userID {
			out = append(out, item)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].QuizHistoryID < out[j].QuizHistoryID })
	return out, nil
}

func (f *fakeQuiz) Put(_ context.Context, item repository.CardbookQuizHistoryItem) error {
	f.items[item.QuizHistoryID] = item
	return nil
}

func (f *fakeQuiz) Delete(_ context.Context, _, id string) error {
	delete(f.items, id)
	return nil
}

type fakeChecks struct {
	items   []repository.CardbookCheckResultItem
	set     []string
	deleted []string
}

func (f *fakeChecks) FindByUser(_ context.Context, userID string) ([]repository.CardbookCheckResultItem, error) {
	var out []repository.CardbookCheckResultItem
	for _, item := range f.items {
		if item.UserID == userID {
			out = append(out, item)
		}
	}
	return out, nil
}

func (f *fakeChecks) GetByID(_ context.Context, id string) (*repository.CardbookCheckResultItem, error) {
	for _, item := range f.items {
		if item.CardbookCheckResultID == id {
			return &item, nil
		}
	}
	return nil, nil
}

func (f *fakeChecks) SetStatus(_ context.Context, userID, cardID, status string) error {
	f.set = append(f.set, userID+"/"+cardID+"="+status)
	return nil
}

func (f *fakeChecks) Delete(_ context.Context, _, cardID string) error {
	f.deleted = append(f.deleted, cardID)
	return nil
}

type env struct {
	cardbooks *fakeCardbooks
	cards     *fakeCards
	quiz      *fakeQuiz
	checks    *fakeChecks
	server    http.Handler
}

func ptr[T any](v T) *T { return &v }

func newEnv(t *testing.T) *env {
	e := &env{
		cardbooks: &fakeCardbooks{items: map[string]repository.CardbookItem{
			book1: {CardbookID: book1, UserID: "user-1", Name: "go", CreatedDateTime: "2025-01-01T00:00:00Z", UpdatedDateTime: "2025-01-01T00:00:00Z"},
			book2: {CardbookID: book2, UserID: "user-1", Name: "aws", CreatedDateTime: "2025-01-01T00:00:00Z", UpdatedDateTime: "2025-02-01T00:00:00+09:00"},
		}},
		cards: &fakeCards{items: map[string]repository.CardbookCardItem{
			card1: {CardID: card1, CardbookID: book1, UserID: "user-1", Front: "f1", Back: ptr("b1"), CreatedDateTime: "2025-01-01T00:00:00Z", UpdatedDateTime: "2025-01-05T00:00:00Z"},
			card2: {CardID: card2, CardbookID: book1, UserID: "user-1", Front: "f2", CreatedDateTime: "2025-01-02T00:00:00Z"},
			card3: {CardID: card3, CardbookID: book2, UserID: "user-1", Front: "f3", CreatedDateTime: "2025-01-03T00:00:00Z"},
		}},
		quiz: &fakeQuiz{items: map[string]repository.CardbookQuizHistoryItem{
			quiz1: {QuizHistoryID: quiz1, UserID: "user-1", CardbookID: book1, AnsweredAt: "2025-03-01T00:00:00Z", QuestionCount: 1, Direction: "FRONT_TO_BACK",
				CorrectCount: 1, Answers: []repository.CardbookQuizHistoryAnswer{{CardID: card1, Result: "CORRECT"}}},
			quiz2: {QuizHistoryID: quiz2, UserID: "user-1", CardbookID: book2, AnsweredAt: "2025-03-02T00:00:00Z", QuestionCount: 1, Direction: "BACK_TO_FRONT",
				IncorrectCount: 1, Answers: []repository.CardbookQuizHistoryAnswer{{CardID: card3, Result: "INCORRECT"}}},
		}},
		checks: &fakeChecks{},
	}
	e.server = testutil.Server(t, func(mux *http.ServeMux) {
		Register(mux, "/api/v1", NewHandler(Deps{
			Cardbooks: e.cardbooks, Cards: e.cards, QuizHistory: e.quiz, CheckResults: e.checks,
			NewID: func() uuid.UUID { return uuid.MustParse(newID) },
			Now:   func() time.Time { return now },
		}))
	})
	return e
}

func ids(body, key string) []string {
	var out []string
	for _, part := range strings.Split(body, `"`+key+`":"`)[1:] {
		out = append(out, part[:36])
	}
	return out
}

func TestCardbooks(t *testing.T) {
	e := newEnv(t)
	rec := testutil.Do(e.server, http.MethodGet, "/api/v1/cardbooks", "user-1", "")
	testutil.AssertStatus(t, rec, http.StatusOK)
	if got, want := ids(rec.Body.String(), "cardbookId"), []string{book2, book1}; !reflect.DeepEqual(got, want) {
		t.Errorf("cardbookIds = %v, want %v", got, want)
	}
	testutil.AssertJSON(t, testutil.Do(e.server, http.MethodGet, "/api/v1/cardbooks", "user-2", ""), http.StatusOK, `[]`)

	rec = testutil.Do(e.server, http.MethodPost, "/api/v1/cardbooks", "user-1", `{"name":"k8s"}`)
	testutil.AssertJSON(t, rec, http.StatusCreated, `{"cardbookId":"`+newID+`"}`)

	rec = testutil.Do(e.server, http.MethodPut, "/api/v1/cardbooks/"+book1, "user-1", `{"name":"golang"}`)
	testutil.AssertJSON(t, rec, http.StatusOK, `{"cardbookId":"`+book1+`"}`)
	want := repository.CardbookItem{CardbookID: book1, UserID: "user-1", Name: "golang", CreatedDateTime: "2025-01-01T00:00:00Z", UpdatedDateTime: "2026-01-02T03:04:05Z"}
	if got := e.cardbooks.items[book1]; got != want {
		t.Errorf("replaced %+v\nwant     %+v", got, want)
	}
	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodGet, "/api/v1/cardbooks/"+book1, "user-2", ""), http.StatusNotFound)
}

func TestDeleteCardbookCascades(t *testing.T) {
	e := newEnv(t)
	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodDelete, "/api/v1/cardbooks/"+book1, "user-2", ""), http.StatusNotFound)
	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodDelete, "/api/v1/cardbooks/"+book1, "user-1", ""), http.StatusNoContent)

	if _, ok := e.cardbooks.items[book1]; ok {
		t.Error("cardbook not deleted")
	}
	if _, ok := e.cardbooks.items[book2]; !ok {
		t.Error("other cardbook deleted")
	}
	if got := len(e.cards.items); got != 1 || e.cards.items[card3].CardID == "" {
		t.Errorf("cards left = %v, want only %s", e.cards.items, card3)
	}
	if want := []string{card2, card1}; !reflect.DeepEqual(e.checks.deleted, want) {
		t.Errorf("check results deleted = %v, want %v", e.checks.deleted, want)
	}
	if _, ok := e.quiz.items[quiz1]; ok || len(e.quiz.items) != 1 {
		t.Errorf("quiz histories left = %v, want only %s", e.quiz.items, quiz2)
	}
}

func TestCards(t *testing.T) {
	e := newEnv(t)
	rec := testutil.Do(e.server, http.MethodGet, "/api/v1/cardbooks/"+book1+"/cards", "user-1", "")
	testutil.AssertJSON(t, rec, http.StatusOK, `[`+
		`{"cardId":"`+card1+`","cardbookId":"`+book1+`","front":"f1","back":"b1","createdDateTime":"2025-01-01T00:00:00Z","updatedDateTime":"2025-01-05T00:00:00Z"},`+
		`{"cardId":"`+card2+`","cardbookId":"`+book1+`","front":"f2","createdDateTime":"2025-01-02T00:00:00Z","updatedDateTime":"2025-01-02T00:00:00Z"}]`)
	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodGet, "/api/v1/cardbooks/"+book1+"/cards", "user-2", ""), http.StatusNotFound)

	rec = testutil.Do(e.server, http.MethodPost, "/api/v1/cardbooks/"+book2+"/cards", "user-1", `{"front":"f4"}`)
	testutil.AssertJSON(t, rec, http.StatusCreated, `{"cardId":"`+newID+`"}`)
	want := repository.CardbookCardItem{CardID: newID, CardbookID: book2, UserID: "user-1", Front: "f4", CreatedDateTime: "2026-01-02T03:04:05Z", UpdatedDateTime: "2026-01-02T03:04:05Z"}
	if got := e.cards.items[newID]; !reflect.DeepEqual(got, want) {
		t.Errorf("saved %+v\nwant  %+v", got, want)
	}

	rec = testutil.Do(e.server, http.MethodPut, "/api/v1/cardbooks/"+book1+"/cards/"+card2, "user-1", `{"front":"F2","back":"B2"}`)
	testutil.AssertJSON(t, rec, http.StatusOK, `{"cardId":"`+card2+`"}`)
	want = repository.CardbookCardItem{CardID: card2, CardbookID: book1, UserID: "user-1", Front: "F2", Back: ptr("B2"), CreatedDateTime: "2025-01-02T00:00:00Z", UpdatedDateTime: "2026-01-02T03:04:05Z"}
	if got := e.cards.items[card2]; !reflect.DeepEqual(got, want) {
		t.Errorf("replaced %+v\nwant     %+v", got, want)
	}

	// The card exists, but in another cardbook.
	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodPut, "/api/v1/cardbooks/"+book2+"/cards/"+card1, "user-1", `{"front":"x"}`), http.StatusNotFound)
	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodDelete, "/api/v1/cardbooks/"+book2+"/cards/"+card1, "user-1", ""), http.StatusNotFound)

	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodDelete, "/api/v1/cardbooks/"+book1+"/cards/"+card1, "user-1", ""), http.StatusNoContent)
	if _, ok := e.cards.items[card1]; ok || !reflect.DeepEqual(e.checks.deleted, []string{card1}) {
		t.Errorf("card left: %v, check results deleted: %v", ok, e.checks.deleted)
	}
}

func TestCardbookQuizHistories(t *testing.T) {
	e := newEnv(t)
	rec := testutil.Do(e.server, http.MethodGet, "/api/v1/cardbook-quiz-histories?cardbookId="+book2, "user-1", "")
	testutil.AssertStatus(t, rec, http.StatusOK)
	if got := ids(rec.Body.String(), "quizHistoryId"); !reflect.DeepEqual(got, []string{quiz2}) {
		t.Errorf("quizHistoryIds = %v", got)
	}

	delete(e.quiz.items, quiz1)
	delete(e.quiz.items, quiz2)
	rec = testutil.Do(e.server, http.MethodPost, "/api/v1/cardbook-quiz-histories", "user-1",
		`{"cardbookId":"`+book1+`","questionCount":2,"direction":"BACK_TO_FRONT","answers":[{"cardId":"`+card1+`","result":"INCORRECT"},{"cardId":"`+card2+`","result":"INCORRECT"}]}`)
	testutil.AssertJSON(t, rec, http.StatusCreated, `{"quizHistoryId":"`+newID+`"}`)
	got := e.quiz.items[newID]
	if got.AnsweredAt != "2026-01-02T03:04:05Z" || got.CorrectCount != 0 || got.IncorrectCount != 2 || got.CardbookID != book1 || got.UserID != "user-1" {
		t.Errorf("saved %+v", got)
	}

	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodDelete, "/api/v1/cardbook-quiz-histories/"+newID, "user-2", ""), http.StatusNotFound)
	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodDelete, "/api/v1/cardbook-quiz-histories/"+newID, "user-1", ""), http.StatusNoContent)
}

func TestCardbookCheckResults(t *testing.T) {
	e := newEnv(t)
	result := func(id, cardID, cardbookID string, severity *string, status, checkedAt string) repository.CardbookCheckResultItem {
		return repository.CardbookCheckResultItem{
			UserID: "user-1", CardID: cardID, CardbookCheckResultID: id, CardbookID: cardbookID, Front: "f",
			Severity: severity, Status: status, Report: "r", CardUpdatedAt: "2025-01-01T00:00:00Z", CheckedAt: checkedAt,
		}
	}
	e.checks.items = []repository.CardbookCheckResultItem{
		result(check1, card1, book1, ptr("HIGH"), "UNCHECKED", "2025-03-01T10:00:00Z"),
		result(newID, card3, book2, ptr("LOW"), "CHECKED", "2025-03-02T10:00:00Z"),
		result(quiz1, card2, book1, nil, "CHECKED", "2025-03-03T10:00:00Z"), // no issues
	}
	tests := []struct {
		query string
		want  []string
	}{
		{"", []string{newID, check1}},
		{"?cardbookId=" + book1, []string{check1}},
		{"?severities=LOW", []string{newID}},
		{"?statuses=UNCHECKED&checkedAtFrom=2025-03-01&checkedAtTo=2025-03-01", []string{check1}},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			rec := testutil.Do(e.server, http.MethodGet, "/api/v1/cardbook-check-results"+tt.query, "user-1", "")
			testutil.AssertStatus(t, rec, http.StatusOK)
			if got := ids(rec.Body.String(), "cardbookCheckResultId"); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ids = %v, want %v", got, tt.want)
			}
		})
	}

	t.Run("status", func(t *testing.T) {
		testutil.AssertStatus(t, testutil.Do(e.server, http.MethodPut, "/api/v1/cardbook-check-results/"+check1+"/status", "user-2", `{"status":"CHECKED"}`), http.StatusNotFound)
		testutil.AssertStatus(t, testutil.Do(e.server, http.MethodPut, "/api/v1/cardbook-check-results/"+check1+"/status", "user-1", `{"status":"CHECKED"}`), http.StatusNoContent)
		if want := []string{"user-1/" + card1 + "=CHECKED"}; !reflect.DeepEqual(e.checks.set, want) {
			t.Errorf("set %v, want %v", e.checks.set, want)
		}
	})
}
