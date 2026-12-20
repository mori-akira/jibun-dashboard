package sharedlink

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/middleware"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

const (
	token1 = "11111111-1111-1111-1111-111111111111"
	token2 = "22222222-2222-2222-2222-222222222222"
)

type fakeStore struct {
	items   map[string]repository.SharedLinkItem
	deleted []string
}

func (f *fakeStore) GetByToken(_ context.Context, token string) (*repository.SharedLinkItem, error) {
	if item, ok := f.items[token]; ok {
		return &item, nil
	}
	return nil, nil
}

func (f *fakeStore) FindByUserID(_ context.Context, userID string) ([]repository.SharedLinkItem, error) {
	var items []repository.SharedLinkItem
	for _, token := range []string{token1, token2} {
		if item, ok := f.items[token]; ok && item.UserID == userID {
			items = append(items, item)
		}
	}
	return items, nil
}

func (f *fakeStore) Put(_ context.Context, item repository.SharedLinkItem) error {
	f.items[item.Token] = item
	return nil
}

func (f *fakeStore) Delete(_ context.Context, token string) error {
	f.deleted = append(f.deleted, token)
	delete(f.items, token)
	return nil
}

func newServer(t *testing.T, store *fakeStore) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	Register(mux, "/api/v1", NewHandler(Deps{
		SharedLinks: store,
		BaseURL:     "https://example.com",
		NewToken:    func() string { return token2 },
	}))
	validated, err := middleware.ValidateRequest("/api/v1", mux)
	if err != nil {
		t.Fatal(err)
	}
	return auth.Middleware(func(r *http.Request) (auth.Claims, bool) {
		sub := r.Header.Get("X-User")
		return auth.Claims{Subject: sub}, sub != ""
	}, validated)
}

func do(h http.Handler, method, path, user, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if user != "" {
		r.Header.Set("X-User", user)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func seeded() *fakeStore {
	return &fakeStore{items: map[string]repository.SharedLinkItem{
		token1: {Token: token1, UserID: "user-1", DataTypes: []string{"salary"}, ExpiresAt: "2026-01-31"},
	}}
}

func TestGetSharedLinks(t *testing.T) {
	t.Run("returns the user's links", func(t *testing.T) {
		rec := do(newServer(t, seeded()), http.MethodGet, "/api/v1/shared-links", "user-1", "")
		assertResponse(t, rec, http.StatusOK, `[{"token":"`+token1+`","dataTypes":["salary"],"expiresAt":"2026-01-31","shareUrl":"https://example.com/share/`+token1+`"}]`)
	})

	t.Run("empty list", func(t *testing.T) {
		rec := do(newServer(t, seeded()), http.MethodGet, "/api/v1/shared-links", "user-2", "")
		assertResponse(t, rec, http.StatusOK, `[]`)
	})

	t.Run("without a user", func(t *testing.T) {
		rec := do(newServer(t, seeded()), http.MethodGet, "/api/v1/shared-links", "", "")
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d", rec.Code)
		}
	})
}

func TestPostSharedLinks(t *testing.T) {
	t.Run("creates a link", func(t *testing.T) {
		store := seeded()
		rec := do(newServer(t, store), http.MethodPost, "/api/v1/shared-links", "user-1", `{"dataTypes":["salary","qualification"],"expiresAt":"2026-02-28"}`)
		assertResponse(t, rec, http.StatusCreated, `{"token":"`+token2+`","dataTypes":["salary","qualification"],"expiresAt":"2026-02-28","shareUrl":"https://example.com/share/`+token2+`"}`)
		want := repository.SharedLinkItem{Token: token2, UserID: "user-1", DataTypes: []string{"salary", "qualification"}, ExpiresAt: "2026-02-28"}
		if got := store.items[token2]; !reflect.DeepEqual(got, want) {
			t.Errorf("saved %+v\nwant  %+v", got, want)
		}
	})

	t.Run("empty body", func(t *testing.T) {
		rec := do(newServer(t, seeded()), http.MethodPost, "/api/v1/shared-links", "user-1", "")
		assertResponse(t, rec, http.StatusBadRequest, `{"errors":[{"errorCode":"INVALID_ARGUMENT","errorLevel":"WARN","errorMessage":"Request body is required."}]}`)
	})

	t.Run("unknown data type", func(t *testing.T) {
		rec := do(newServer(t, seeded()), http.MethodPost, "/api/v1/shared-links", "user-1", `{"dataTypes":["unknown"],"expiresAt":"2026-02-28"}`)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d; body %s", rec.Code, rec.Body)
		}
	})
}

func TestDeleteSharedLinksById(t *testing.T) {
	t.Run("deletes the user's link", func(t *testing.T) {
		store := seeded()
		rec := do(newServer(t, store), http.MethodDelete, "/api/v1/shared-links/"+token1, "user-1", "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d; body %s", rec.Code, rec.Body)
		}
		if _, ok := store.items[token1]; ok {
			t.Error("the link was not deleted")
		}
	})

	t.Run("another user's link", func(t *testing.T) {
		store := seeded()
		rec := do(newServer(t, store), http.MethodDelete, "/api/v1/shared-links/"+token1, "user-2", "")
		assertResponse(t, rec, http.StatusForbidden, `{"errors":[{"errorCode":"INVALID_ARGUMENT","errorLevel":"WARN","errorMessage":"Token does not belong to user."}]}`)
		if len(store.deleted) != 0 {
			t.Error("deleted another user's link")
		}
	})

	t.Run("missing token", func(t *testing.T) {
		store := seeded()
		rec := do(newServer(t, store), http.MethodDelete, "/api/v1/shared-links/"+token2, "user-1", "")
		if rec.Code != http.StatusNoContent {
			t.Errorf("status = %d; body %s", rec.Code, rec.Body)
		}
		if len(store.deleted) != 0 {
			t.Error("called Delete for a missing token")
		}
	})
}

func assertResponse(t *testing.T, rec *httptest.ResponseRecorder, status int, want string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, status, rec.Body)
	}
	var g, w any
	if err := json.Unmarshal(rec.Body.Bytes(), &g); err != nil {
		t.Fatalf("invalid JSON %s: %v", rec.Body, err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("body = %s\nwant   %s", rec.Body, want)
	}
}
