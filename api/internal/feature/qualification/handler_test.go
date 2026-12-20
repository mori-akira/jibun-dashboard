package qualification

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
	"github.com/mori-akira/jibun-dashboard/api/internal/storage"
	"github.com/mori-akira/jibun-dashboard/api/internal/testutil"
)

const (
	id1    = "11111111-1111-1111-1111-111111111111"
	newID  = "22222222-2222-2222-2222-222222222222"
	asset1 = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	asset2 = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
)

type fakeStore struct {
	items      map[string]repository.QualificationItem
	lastFilter repository.QualificationFilter
	deleted    []string
}

func (f *fakeStore) FindByUserMatching(_ context.Context, userID string, filter repository.QualificationFilter) ([]repository.QualificationItem, error) {
	f.lastFilter = filter
	var items []repository.QualificationItem
	for _, item := range f.items {
		if item.UserID == userID {
			items = append(items, item)
		}
	}
	return items, nil
}

func (f *fakeStore) GetByID(_ context.Context, id string) (*repository.QualificationItem, error) {
	if item, ok := f.items[id]; ok {
		return &item, nil
	}
	return nil, nil
}

func (f *fakeStore) Put(_ context.Context, item repository.QualificationItem) error {
	f.items[item.QualificationID] = item
	return nil
}

func (f *fakeStore) Delete(_ context.Context, userID, id string) error {
	f.deleted = append(f.deleted, userID+"/"+id)
	delete(f.items, id)
	return nil
}

// fakeAssets records the operations, e.g. "copy qualification-certifications/user-1/<id>".
type fakeAssets struct{ ops []string }

func (f *fakeAssets) CopyUploadToAsset(_ context.Context, t storage.AssetType, userID, fileID string) error {
	f.ops = append(f.ops, "copy "+string(t)+"/"+userID+"/"+fileID)
	return nil
}

func (f *fakeAssets) DeleteAsset(_ context.Context, t storage.AssetType, userID, assetID string) error {
	f.ops = append(f.ops, "delete "+string(t)+"/"+userID+"/"+assetID)
	return nil
}

func newServer(t *testing.T, store *fakeStore, assets *fakeAssets) http.Handler {
	t.Helper()
	return testutil.Server(t, func(mux *http.ServeMux) {
		Register(mux, "/api/v1", NewHandler(Deps{
			Qualifications: store,
			Assets:         assets,
			NewID:          func() uuid.UUID { return uuid.MustParse(newID) },
		}))
	})
}

func seeded(assetID *string) *fakeStore {
	return &fakeStore{items: map[string]repository.QualificationItem{
		id1: {
			QualificationID: id1, UserID: "user-1", Order: 1, QualificationName: "Go", Status: "acquired", Rank: "A",
			Organization: "Org", AcquiredDate: ptr("2025-04-01"), OfficialURL: "https://example.com", CertificationAssetID: assetID,
		},
	}}
}

const body = `{"order":2,"qualificationName":"Kotlin","status":"dream","rank":"B","organization":"JB","officialUrl":"https://example.org"}`

func TestGetQualifications(t *testing.T) {
	t.Run("passes the query to the repository", func(t *testing.T) {
		store := seeded(nil)
		rec := testutil.Do(newServer(t, store, &fakeAssets{}), http.MethodGet,
			"/api/v1/qualifications?qualificationName=G&status=acquired&status=dream&rank=A&acquiredDateFrom=2025-01-01", "user-1", "")
		testutil.AssertJSON(t, rec, http.StatusOK, `[{"qualificationId":"`+id1+`","order":1,"qualificationName":"Go","status":"acquired","rank":"A","organization":"Org","acquiredDate":"2025-04-01","officialUrl":"https://example.com"}]`)
		want := repository.QualificationFilter{
			QualificationName: ptr("G"), Statuses: []string{"acquired", "dream"}, Ranks: []string{"A"}, AcquiredDateFrom: ptr("2025-01-01"),
		}
		if !reflect.DeepEqual(store.lastFilter, want) {
			t.Errorf("filter %+v\nwant   %+v", store.lastFilter, want)
		}
	})

	t.Run("empty list", func(t *testing.T) {
		rec := testutil.Do(newServer(t, seeded(nil), &fakeAssets{}), http.MethodGet, "/api/v1/qualifications", "user-2", "")
		testutil.AssertJSON(t, rec, http.StatusOK, `[]`)
	})
}

func TestGetQualificationsById(t *testing.T) {
	t.Run("another user's qualification is not found", func(t *testing.T) {
		rec := testutil.Do(newServer(t, seeded(nil), &fakeAssets{}), http.MethodGet, "/api/v1/qualifications/"+id1, "user-2", "")
		testutil.AssertStatus(t, rec, http.StatusNotFound)
	})
}

func TestPostQualifications(t *testing.T) {
	t.Run("creates a qualification and copies its certificate", func(t *testing.T) {
		store, assets := seeded(nil), &fakeAssets{}
		rec := testutil.Do(newServer(t, store, assets), http.MethodPost, "/api/v1/qualifications", "user-1",
			strings.Replace(body, `{`, `{"certificationAssetId":"`+asset1+`",`, 1))
		testutil.AssertJSON(t, rec, http.StatusCreated, `{"qualificationId":"`+newID+`"}`)
		want := repository.QualificationItem{
			QualificationID: newID, UserID: "user-1", Order: 2, QualificationName: "Kotlin", Status: "dream", Rank: "B",
			Organization: "JB", OfficialURL: "https://example.org", CertificationAssetID: ptr(asset1),
		}
		if got := store.items[newID]; !reflect.DeepEqual(got, want) {
			t.Errorf("saved %+v\nwant  %+v", got, want)
		}
		assertOps(t, assets, "copy qualification-certifications/user-1/"+asset1)
	})

	t.Run("empty body", func(t *testing.T) {
		rec := testutil.Do(newServer(t, seeded(nil), &fakeAssets{}), http.MethodPost, "/api/v1/qualifications", "user-1", "")
		testutil.AssertJSON(t, rec, http.StatusBadRequest, `{"errors":[{"errorCode":"INVALID_ARGUMENT","errorLevel":"WARN","errorMessage":"Request body is required."}]}`)
	})
}

func TestPutQualificationsById(t *testing.T) {
	t.Run("replacing the certificate copies the new one and deletes the old one", func(t *testing.T) {
		store, assets := seeded(ptr(asset1)), &fakeAssets{}
		rec := testutil.Do(newServer(t, store, assets), http.MethodPut, "/api/v1/qualifications/"+id1, "user-1",
			strings.Replace(body, `{`, `{"certificationAssetId":"`+asset2+`",`, 1))
		testutil.AssertJSON(t, rec, http.StatusOK, `{"qualificationId":"`+id1+`"}`)
		if got := store.items[id1]; got.QualificationName != "Kotlin" || got.UserID != "user-1" {
			t.Errorf("saved %+v", got)
		}
		assertOps(t, assets, "copy qualification-certifications/user-1/"+asset2, "delete qualification-certifications/user-1/"+asset1)
	})

	t.Run("keeping the certificate touches no file", func(t *testing.T) {
		assets := &fakeAssets{}
		rec := testutil.Do(newServer(t, seeded(ptr(asset1)), assets), http.MethodPut, "/api/v1/qualifications/"+id1, "user-1",
			strings.Replace(body, `{`, `{"certificationAssetId":"`+asset1+`",`, 1))
		testutil.AssertStatus(t, rec, http.StatusOK)
		assertOps(t, assets)
	})

	t.Run("another user's qualification is not found", func(t *testing.T) {
		store := seeded(nil)
		rec := testutil.Do(newServer(t, store, &fakeAssets{}), http.MethodPut, "/api/v1/qualifications/"+id1, "user-2", body)
		testutil.AssertStatus(t, rec, http.StatusNotFound)
		if store.items[id1].QualificationName != "Go" {
			t.Error("replaced another user's qualification")
		}
	})
}

func TestDeleteQualificationsById(t *testing.T) {
	t.Run("deletes the qualification and its certificate", func(t *testing.T) {
		store, assets := seeded(ptr(asset1)), &fakeAssets{}
		rec := testutil.Do(newServer(t, store, assets), http.MethodDelete, "/api/v1/qualifications/"+id1, "user-1", "")
		testutil.AssertStatus(t, rec, http.StatusNoContent)
		if !reflect.DeepEqual(store.deleted, []string{"user-1/" + id1}) {
			t.Errorf("deleted %v", store.deleted)
		}
		assertOps(t, assets, "delete qualification-certifications/user-1/"+asset1)
	})

	t.Run("another user's qualification is not found", func(t *testing.T) {
		store := seeded(nil)
		rec := testutil.Do(newServer(t, store, &fakeAssets{}), http.MethodDelete, "/api/v1/qualifications/"+id1, "user-2", "")
		testutil.AssertStatus(t, rec, http.StatusNotFound)
		if len(store.deleted) != 0 {
			t.Error("deleted another user's qualification")
		}
	})
}

func assertOps(t *testing.T, assets *fakeAssets, want ...string) {
	t.Helper()
	if len(assets.ops) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(assets.ops, want) {
		t.Errorf("asset operations %v\nwant %v", assets.ops, want)
	}
}

func ptr[T any](v T) *T { return &v }
