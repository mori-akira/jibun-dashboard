package vocabulary

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
	"github.com/mori-akira/jibun-dashboard/api/internal/testutil"
)

const (
	vocab1 = "11111111-1111-1111-1111-111111111111"
	vocab2 = "22222222-2222-2222-2222-222222222222"
	tag1   = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	tag2   = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	newID  = "99999999-9999-9999-9999-999999999999"
	check1 = "cccccccc-cccc-cccc-cccc-cccccccccccc"
)

var now = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

type fakeVocabularies struct {
	items map[string]repository.VocabularyItem
}

func (f *fakeVocabularies) FindByUserMatching(_ context.Context, userID string, name, description *string) ([]repository.VocabularyItem, error) {
	var out []repository.VocabularyItem
	for _, id := range []string{vocab1, vocab2, newID} {
		item, ok := f.items[id]
		if !ok || item.UserID != userID || (name != nil && !strings.Contains(item.Name, *name)) {
			continue
		}
		if description != nil && (item.Description == nil || !strings.Contains(*item.Description, *description)) {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

func (f *fakeVocabularies) GetByID(_ context.Context, id string) (*repository.VocabularyItem, error) {
	if item, ok := f.items[id]; ok {
		return &item, nil
	}
	return nil, nil
}

func (f *fakeVocabularies) Put(_ context.Context, item repository.VocabularyItem) error {
	f.items[item.VocabularyID] = item
	return nil
}

func (f *fakeVocabularies) Delete(_ context.Context, _, id string) error {
	delete(f.items, id)
	return nil
}

type fakeTags struct {
	items map[string]repository.VocabularyTagItem
}

func (f *fakeTags) FindByUserMatching(_ context.Context, userID string, tag *string) ([]repository.VocabularyTagItem, error) {
	var out []repository.VocabularyTagItem
	for _, id := range []string{tag2, tag1, newID} { // ascending order
		if item, ok := f.items[id]; ok && item.UserID == userID && (tag == nil || strings.Contains(item.VocabularyTag, *tag)) {
			out = append(out, item)
		}
	}
	return out, nil
}

func (f *fakeTags) FindByIDs(_ context.Context, userID string, ids []string) ([]repository.VocabularyTagItem, error) {
	var out []repository.VocabularyTagItem
	for _, id := range ids {
		if item, ok := f.items[id]; ok && item.UserID == userID {
			out = append(out, item)
		}
	}
	return out, nil
}

func (f *fakeTags) GetByID(_ context.Context, id string) (*repository.VocabularyTagItem, error) {
	if item, ok := f.items[id]; ok {
		return &item, nil
	}
	return nil, nil
}

func (f *fakeTags) Put(_ context.Context, item repository.VocabularyTagItem) error {
	f.items[item.VocabularyTagID] = item
	return nil
}

func (f *fakeTags) Delete(_ context.Context, _, id string) error {
	delete(f.items, id)
	return nil
}

type fakeQuiz struct {
	items map[string]repository.VocabularyQuizHistoryItem
}

func (f *fakeQuiz) Get(_ context.Context, userID, id string) (*repository.VocabularyQuizHistoryItem, error) {
	if item, ok := f.items[id]; ok && item.UserID == userID {
		return &item, nil
	}
	return nil, nil
}

func (f *fakeQuiz) FindByUser(_ context.Context, userID string) ([]repository.VocabularyQuizHistoryItem, error) {
	var out []repository.VocabularyQuizHistoryItem
	for _, item := range f.items {
		if item.UserID == userID {
			out = append(out, item)
		}
	}
	return out, nil
}

func (f *fakeQuiz) Put(_ context.Context, item repository.VocabularyQuizHistoryItem) error {
	f.items[item.QuizHistoryID] = item
	return nil
}

func (f *fakeQuiz) Delete(_ context.Context, _, id string) error {
	delete(f.items, id)
	return nil
}

type fakeChecks struct {
	items []repository.VocabularyCheckResultItem
	set   []string
}

func (f *fakeChecks) FindByUser(_ context.Context, userID string) ([]repository.VocabularyCheckResultItem, error) {
	var out []repository.VocabularyCheckResultItem
	for _, item := range f.items {
		if item.UserID == userID {
			out = append(out, item)
		}
	}
	return out, nil
}

func (f *fakeChecks) GetByID(_ context.Context, id string) (*repository.VocabularyCheckResultItem, error) {
	for _, item := range f.items {
		if item.VocabularyCheckResultID == id {
			return &item, nil
		}
	}
	return nil, nil
}

func (f *fakeChecks) SetStatus(_ context.Context, userID, vocabularyID, status string) error {
	f.set = append(f.set, userID+"/"+vocabularyID+"="+status)
	return nil
}

type env struct {
	vocabularies *fakeVocabularies
	tags         *fakeTags
	quiz         *fakeQuiz
	checks       *fakeChecks
	server       http.Handler
}

func ptr[T any](v T) *T { return &v }

func newEnv(t *testing.T) *env {
	e := &env{
		vocabularies: &fakeVocabularies{items: map[string]repository.VocabularyItem{
			vocab1: {VocabularyID: vocab1, UserID: "user-1", Name: "apple", Description: ptr("a fruit"), TagIDs: []string{tag1, tag2},
				CreatedDateTime: "2025-01-01T00:00Z", UpdatedDateTime: "2025-01-01T00:00Z"},
			vocab2: {VocabularyID: vocab2, UserID: "user-1", Name: "run", TagIDs: []string{},
				CreatedDateTime: "2025-01-01T00:00:00Z", UpdatedDateTime: "2025-02-01T09:00:00+09:00"},
		}},
		tags: &fakeTags{items: map[string]repository.VocabularyTagItem{
			tag1: {VocabularyTagID: tag1, UserID: "user-1", VocabularyTag: "noun", Order: 2},
			tag2: {VocabularyTagID: tag2, UserID: "user-1", VocabularyTag: "food", Order: 1},
		}},
		quiz:   &fakeQuiz{items: map[string]repository.VocabularyQuizHistoryItem{}},
		checks: &fakeChecks{},
	}
	e.server = testutil.Server(t, func(mux *http.ServeMux) {
		Register(mux, "/api/v1", NewHandler(Deps{
			Vocabularies: e.vocabularies, Tags: e.tags, QuizHistory: e.quiz, CheckResults: e.checks,
			NewID: func() uuid.UUID { return uuid.MustParse(newID) },
			Now:   func() time.Time { return now },
		}))
	})
	return e
}

func ids(body string, key string) []string {
	var out []string
	for _, part := range strings.Split(body, `"`+key+`":"`)[1:] {
		out = append(out, part[:36])
	}
	return out
}

func TestGetVocabularies(t *testing.T) {
	e := newEnv(t)
	tests := []struct {
		query string
		want  []string
	}{
		{"", []string{vocab2, vocab1}}, // the most recently updated first
		{"?vocabularyName=app", []string{vocab1}},
		{"?description=fruit", []string{vocab1}},
		{"?tagIds=" + tag2, []string{vocab1}},
		{"?tagIds=" + newID, nil},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			rec := testutil.Do(e.server, http.MethodGet, "/api/v1/vocabularies"+tt.query, "user-1", "")
			testutil.AssertStatus(t, rec, http.StatusOK)
			if got := ids(rec.Body.String(), "vocabularyId"); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("vocabularyIds = %v, want %v", got, tt.want)
			}
		})
	}

	t.Run("tags keep the order of tagIds and skip deleted ones", func(t *testing.T) {
		e := newEnv(t)
		delete(e.tags.items, tag1)
		rec := testutil.Do(e.server, http.MethodGet, "/api/v1/vocabularies/"+vocab1, "user-1", "")
		testutil.AssertJSON(t, rec, http.StatusOK, `{"vocabularyId":"`+vocab1+`","name":"apple","description":"a fruit",`+
			`"tags":[{"vocabularyTagId":"`+tag2+`","vocabularyTag":"food","order":1}],`+
			`"createdDateTime":"2025-01-01T00:00:00Z","updatedDateTime":"2025-01-01T00:00:00Z"}`)
	})
}

func TestPostAndPutVocabularies(t *testing.T) {
	e := newEnv(t)
	rec := testutil.Do(e.server, http.MethodPost, "/api/v1/vocabularies", "user-1", `{"name":"pear"}`)
	testutil.AssertJSON(t, rec, http.StatusCreated, `{"vocabularyId":"`+newID+`"}`)
	want := repository.VocabularyItem{VocabularyID: newID, UserID: "user-1", Name: "pear", TagIDs: []string{},
		CreatedDateTime: "2026-01-02T03:04:05Z", UpdatedDateTime: "2026-01-02T03:04:05Z"}
	if got := e.vocabularies.items[newID]; !reflect.DeepEqual(got, want) {
		t.Errorf("saved %+v\nwant  %+v", got, want)
	}

	rec = testutil.Do(e.server, http.MethodPut, "/api/v1/vocabularies/"+vocab1, "user-1", `{"name":"apples","tagIds":["`+tag2+`"]}`)
	testutil.AssertJSON(t, rec, http.StatusOK, `{"vocabularyId":"`+vocab1+`"}`)
	want = repository.VocabularyItem{VocabularyID: vocab1, UserID: "user-1", Name: "apples", TagIDs: []string{tag2},
		CreatedDateTime: "2025-01-01T00:00Z", UpdatedDateTime: "2026-01-02T03:04:05Z"}
	if got := e.vocabularies.items[vocab1]; !reflect.DeepEqual(got, want) {
		t.Errorf("replaced %+v\nwant     %+v", got, want)
	}

	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodPut, "/api/v1/vocabularies/"+vocab1, "user-2", `{"name":"x"}`), http.StatusNotFound)
	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodDelete, "/api/v1/vocabularies/"+vocab1, "user-2", ""), http.StatusNotFound)
}

func TestVocabularyTags(t *testing.T) {
	e := newEnv(t)
	rec := testutil.Do(e.server, http.MethodGet, "/api/v1/vocabulary-tags?vocabularyTag=o", "user-1", "")
	testutil.AssertJSON(t, rec, http.StatusOK, `[{"vocabularyTagId":"`+tag2+`","vocabularyTag":"food","order":1},{"vocabularyTagId":"`+tag1+`","vocabularyTag":"noun","order":2}]`)

	rec = testutil.Do(e.server, http.MethodPost, "/api/v1/vocabulary-tags", "user-1", `{"vocabularyTag":"verb","order":3}`)
	testutil.AssertJSON(t, rec, http.StatusCreated, `{"vocabularyTagId":"`+newID+`"}`)

	rec = testutil.Do(e.server, http.MethodPut, "/api/v1/vocabulary-tags/"+tag1, "user-1", `{"vocabularyTag":"nouns","order":5}`)
	testutil.AssertStatus(t, rec, http.StatusOK)
	if got := e.tags.items[tag1]; got.VocabularyTag != "nouns" || got.Order != 5 || got.UserID != "user-1" {
		t.Errorf("replaced %+v", got)
	}
	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodGet, "/api/v1/vocabulary-tags/"+tag1, "user-2", ""), http.StatusNotFound)
}

func TestPostVocabularyQuizHistories(t *testing.T) {
	e := newEnv(t)
	rec := testutil.Do(e.server, http.MethodPost, "/api/v1/vocabulary-quiz-histories", "user-1",
		`{"questionCount":3,"direction":"FRONT_TO_BACK","answers":[{"vocabularyId":"`+vocab1+`","result":"CORRECT"},{"vocabularyId":"`+vocab2+`","result":"INCORRECT"},{"vocabularyId":"`+vocab2+`","result":"CORRECT"}]}`)
	testutil.AssertJSON(t, rec, http.StatusCreated, `{"quizHistoryId":"`+newID+`"}`)

	rec = testutil.Do(e.server, http.MethodGet, "/api/v1/vocabulary-quiz-histories", "user-1", "")
	testutil.AssertJSON(t, rec, http.StatusOK, `[{"quizHistoryId":"`+newID+`","answeredAt":"2026-01-02T03:04:05Z","tagIds":[],"questionCount":3,`+
		`"direction":"FRONT_TO_BACK","correctCount":2,"incorrectCount":1,"answers":[{"vocabularyId":"`+vocab1+`","result":"CORRECT"},`+
		`{"vocabularyId":"`+vocab2+`","result":"INCORRECT"},{"vocabularyId":"`+vocab2+`","result":"CORRECT"}]}]`)

	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodDelete, "/api/v1/vocabulary-quiz-histories/"+newID, "user-2", ""), http.StatusNotFound)
	testutil.AssertStatus(t, testutil.Do(e.server, http.MethodDelete, "/api/v1/vocabulary-quiz-histories/"+newID, "user-1", ""), http.StatusNoContent)
	if len(e.quiz.items) != 0 {
		t.Error("not deleted")
	}
}

func TestVocabularyCheckResults(t *testing.T) {
	e := newEnv(t)
	result := func(id, vocabularyID string, severity *string, status, checkedAt string) repository.VocabularyCheckResultItem {
		return repository.VocabularyCheckResultItem{
			UserID: "user-1", VocabularyID: vocabularyID, VocabularyCheckResultID: id, VocabularyName: "w",
			Severity: severity, Status: status, Report: "r", VocabularyUpdatedAt: "2025-01-01T00:00:00Z", CheckedAt: checkedAt,
		}
	}
	e.checks.items = []repository.VocabularyCheckResultItem{
		result(check1, vocab1, ptr("HIGH"), "UNCHECKED", "2025-03-01T10:00:00Z"),
		result(newID, vocab2, ptr("LOW"), "CHECKED", "2025-03-02T10:00:00+09:00"),
		result(tag1, newID, nil, "CHECKED", "2025-03-03T10:00:00Z"), // no issues
	}
	tests := []struct {
		query string
		want  []string
	}{
		{"", []string{newID, check1}},
		{"?checkedAtFrom=2025-03-02", []string{newID}},
		{"?checkedAtTo=2025-03-01", []string{check1}},
		{"?severities=HIGH&severities=MEDIUM", []string{check1}},
		{"?statuses=CHECKED", []string{newID}},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			rec := testutil.Do(e.server, http.MethodGet, "/api/v1/vocabulary-check-results"+tt.query, "user-1", "")
			testutil.AssertStatus(t, rec, http.StatusOK)
			if got := ids(rec.Body.String(), "vocabularyCheckResultId"); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ids = %v, want %v", got, tt.want)
			}
		})
	}

	t.Run("status", func(t *testing.T) {
		testutil.AssertStatus(t, testutil.Do(e.server, http.MethodPut, "/api/v1/vocabulary-check-results/"+check1+"/status", "user-2", `{"status":"CHECKED"}`), http.StatusNotFound)
		testutil.AssertStatus(t, testutil.Do(e.server, http.MethodPut, "/api/v1/vocabulary-check-results/"+check1+"/status", "user-1", `{"status":"CHECKED"}`), http.StatusNoContent)
		if want := []string{"user-1/" + vocab1 + "=CHECKED"}; !reflect.DeepEqual(e.checks.set, want) {
			t.Errorf("set %v, want %v", e.checks.set, want)
		}
	})
}
