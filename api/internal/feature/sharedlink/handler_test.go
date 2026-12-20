package sharedlink

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
	"github.com/mori-akira/jibun-dashboard/api/internal/testutil"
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
	return testutil.Server(t, func(mux *http.ServeMux) {
		Register(mux, "/api/v1", NewHandler(Deps{
			SharedLinks: store,
			BaseURL:     "https://example.com",
			NewToken:    func() string { return token2 },
		}))
	})
}

func seeded() *fakeStore {
	return &fakeStore{items: map[string]repository.SharedLinkItem{
		token1: {Token: token1, UserID: "user-1", DataTypes: []string{"salary"}, ExpiresAt: "2026-01-31"},
	}}
}

func TestGetSharedLinks(t *testing.T) {
	t.Run("returns the user's links", func(t *testing.T) {
		rec := testutil.Do(newServer(t, seeded()), http.MethodGet, "/api/v1/shared-links", "user-1", "")
		testutil.AssertJSON(t, rec, http.StatusOK, `[{"token":"`+token1+`","dataTypes":["salary"],"expiresAt":"2026-01-31","shareUrl":"https://example.com/share/`+token1+`"}]`)
	})

	t.Run("empty list", func(t *testing.T) {
		rec := testutil.Do(newServer(t, seeded()), http.MethodGet, "/api/v1/shared-links", "user-2", "")
		testutil.AssertJSON(t, rec, http.StatusOK, `[]`)
	})

	t.Run("without a user", func(t *testing.T) {
		rec := testutil.Do(newServer(t, seeded()), http.MethodGet, "/api/v1/shared-links", "", "")
		testutil.AssertStatus(t, rec, http.StatusUnauthorized)
	})
}

func TestPostSharedLinks(t *testing.T) {
	t.Run("creates a link", func(t *testing.T) {
		store := seeded()
		rec := testutil.Do(newServer(t, store), http.MethodPost, "/api/v1/shared-links", "user-1", `{"dataTypes":["salary","qualification"],"expiresAt":"2026-02-28"}`)
		testutil.AssertJSON(t, rec, http.StatusCreated, `{"token":"`+token2+`","dataTypes":["salary","qualification"],"expiresAt":"2026-02-28","shareUrl":"https://example.com/share/`+token2+`"}`)
		want := repository.SharedLinkItem{Token: token2, UserID: "user-1", DataTypes: []string{"salary", "qualification"}, ExpiresAt: "2026-02-28"}
		if got := store.items[token2]; !reflect.DeepEqual(got, want) {
			t.Errorf("saved %+v\nwant  %+v", got, want)
		}
	})

	t.Run("empty body", func(t *testing.T) {
		rec := testutil.Do(newServer(t, seeded()), http.MethodPost, "/api/v1/shared-links", "user-1", "")
		testutil.AssertJSON(t, rec, http.StatusBadRequest, `{"errors":[{"errorCode":"INVALID_ARGUMENT","errorLevel":"WARN","errorMessage":"Request body is required."}]}`)
	})

	t.Run("unknown data type", func(t *testing.T) {
		rec := testutil.Do(newServer(t, seeded()), http.MethodPost, "/api/v1/shared-links", "user-1", `{"dataTypes":["unknown"],"expiresAt":"2026-02-28"}`)
		testutil.AssertStatus(t, rec, http.StatusBadRequest)
	})
}

func TestDeleteSharedLinksById(t *testing.T) {
	t.Run("deletes the user's link", func(t *testing.T) {
		store := seeded()
		rec := testutil.Do(newServer(t, store), http.MethodDelete, "/api/v1/shared-links/"+token1, "user-1", "")
		testutil.AssertStatus(t, rec, http.StatusNoContent)
		if _, ok := store.items[token1]; ok {
			t.Error("the link was not deleted")
		}
	})

	t.Run("another user's link", func(t *testing.T) {
		store := seeded()
		rec := testutil.Do(newServer(t, store), http.MethodDelete, "/api/v1/shared-links/"+token1, "user-2", "")
		testutil.AssertJSON(t, rec, http.StatusForbidden, `{"errors":[{"errorCode":"INVALID_ARGUMENT","errorLevel":"WARN","errorMessage":"Token does not belong to user."}]}`)
		if len(store.deleted) != 0 {
			t.Error("deleted another user's link")
		}
	})

	t.Run("missing token", func(t *testing.T) {
		store := seeded()
		rec := testutil.Do(newServer(t, store), http.MethodDelete, "/api/v1/shared-links/"+token2, "user-1", "")
		testutil.AssertStatus(t, rec, http.StatusNoContent)
		if len(store.deleted) != 0 {
			t.Error("called Delete for a missing token")
		}
	})
}
