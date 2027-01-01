package notification

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
	"github.com/mori-akira/jibun-dashboard/api/internal/testutil"
)

const (
	path     = "/api/v1/notifications/subscriptions"
	endpoint = "https://web.push.apple.com/abc"
	// printf %s https://web.push.apple.com/abc | sha256sum
	id = "3333140aac13e319742cc23ced811fe20c92632f4fba808301416da9d9e50796"
)

var (
	p256dh = strings.Repeat("A", 87)
	secret = strings.Repeat("b", 22)
)

// fakeStore keeps the items by user and subscription.
type fakeStore map[[2]string]repository.PushSubscriptionItem

func (f fakeStore) Get(_ context.Context, userID, subscriptionID string) (*repository.PushSubscriptionItem, error) {
	if item, ok := f[[2]string{userID, subscriptionID}]; ok {
		return &item, nil
	}
	return nil, nil
}

func (f fakeStore) Put(_ context.Context, item repository.PushSubscriptionItem) error {
	f[[2]string{item.UserID, item.SubscriptionID}] = item
	return nil
}

func (f fakeStore) Delete(_ context.Context, userID, subscriptionID string) error {
	delete(f, [2]string{userID, subscriptionID})
	return nil
}

func newServer(t *testing.T, store fakeStore) http.Handler {
	t.Helper()
	return testutil.Server(t, func(mux *http.ServeMux) {
		Register(mux, "/api/v1", NewHandler(Deps{
			Subscriptions: store,
			Now:           func() time.Time { return time.Date(2026, 3, 14, 23, 0, 0, 0, time.UTC) },
		}))
	})
}

func body(endpoint, p256dh, auth string) string {
	return `{"endpoint":"` + endpoint + `","expirationTime":null,"keys":{"p256dh":"` + p256dh + `","auth":"` + auth + `"}}`
}

func TestPutNotificationSubscriptions(t *testing.T) {
	t.Run("adds the device", func(t *testing.T) {
		store := fakeStore{}
		rec := testutil.Do(newServer(t, store), http.MethodPut, path, "user-1", body(endpoint, p256dh, secret))
		testutil.AssertJSON(t, rec, http.StatusOK, `{"subscriptionId":"`+id+`"}`)
		item := store[[2]string{"user-1", id}]
		if item.CreatedDateTime == "" || item.CreatedDateTime != item.UpdatedDateTime {
			t.Errorf("createdDateTime = %q, updatedDateTime = %q", item.CreatedDateTime, item.UpdatedDateTime)
		}
		item.CreatedDateTime, item.UpdatedDateTime = "", ""
		want := repository.PushSubscriptionItem{UserID: "user-1", SubscriptionID: id, Endpoint: endpoint, P256dh: p256dh, Auth: secret}
		if !reflect.DeepEqual(item, want) {
			t.Errorf("saved %+v\nwant  %+v", item, want)
		}
	})

	t.Run("replaces the keys of the same device", func(t *testing.T) {
		const created = "2026-01-01T00:00:00Z"
		store := fakeStore{{"user-1", id}: {UserID: "user-1", SubscriptionID: id, Endpoint: endpoint, P256dh: "old", Auth: "old", CreatedDateTime: created, UpdatedDateTime: created}}
		rec := testutil.Do(newServer(t, store), http.MethodPut, path, "user-1", body(endpoint, p256dh, secret))
		testutil.AssertStatus(t, rec, http.StatusOK)
		item := store[[2]string{"user-1", id}]
		if len(store) != 1 || item.P256dh != p256dh || item.Auth != secret || item.CreatedDateTime != created || item.UpdatedDateTime == created {
			t.Errorf("store = %+v", store)
		}
	})

	t.Run("push services", func(t *testing.T) {
		for endpoint, want := range map[string]int{
			"https://fcm.googleapis.com/fcm/send/x":            http.StatusOK,
			"https://jmt17.google.com/fcm/send/x":              http.StatusOK,
			"https://updates.push.services.mozilla.com/wpush/": http.StatusOK,
			"https://wns2-par02p.notify.windows.com/w/?token=": http.StatusOK,
			"https://example.com/":                             http.StatusBadRequest,
			"https://fcm.googleapis.com.example.com/":          http.StatusBadRequest,
			"https://evilpush.apple.com/":                      http.StatusBadRequest,
			"https://fcm.googleapis.com@example.com/":          http.StatusBadRequest,
			"https://fcm.googleapis.com:8443/":                 http.StatusBadRequest,
			"https://169.254.169.254/latest/meta-data/":        http.StatusBadRequest,
			"http://fcm.googleapis.com/":                       http.StatusBadRequest,
		} {
			store := fakeStore{}
			rec := testutil.Do(newServer(t, store), http.MethodPut, path, "user-1", body(endpoint, p256dh, secret))
			if rec.Code != want || (len(store) == 1) != (want == http.StatusOK) {
				t.Errorf("%s: status = %d, want %d; saved %d", endpoint, rec.Code, want, len(store))
			}
		}
	})

	t.Run("invalid keys", func(t *testing.T) {
		rec := testutil.Do(newServer(t, fakeStore{}), http.MethodPut, path, "user-1", body(endpoint, "short", secret))
		testutil.AssertStatus(t, rec, http.StatusBadRequest)
	})

	t.Run("without a user", func(t *testing.T) {
		rec := testutil.Do(newServer(t, fakeStore{}), http.MethodPut, path, "", body(endpoint, p256dh, secret))
		testutil.AssertStatus(t, rec, http.StatusUnauthorized)
	})
}

func TestDeleteNotificationSubscriptions(t *testing.T) {
	store := fakeStore{{"user-1", id}: {}, {"user-2", id}: {}}
	h := newServer(t, store)

	// the second time, the device is already gone
	for range 2 {
		rec := testutil.Do(h, http.MethodDelete, path+"/"+id, "user-1", "")
		testutil.AssertStatus(t, rec, http.StatusNoContent)
	}
	if _, ok := store[[2]string{"user-2", id}]; !ok || len(store) != 1 {
		t.Errorf("store = %+v, want only the one of user-2", store)
	}

	testutil.AssertStatus(t, testutil.Do(h, http.MethodDelete, path+"/invalid", "user-1", ""), http.StatusBadRequest)
	testutil.AssertStatus(t, testutil.Do(h, http.MethodDelete, path+"/"+id, "", ""), http.StatusUnauthorized)
}
