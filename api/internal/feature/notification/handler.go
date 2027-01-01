// Package notification implements the Notification API: the devices that receive the signed-in user's push notifications.
// The push-notification batch sends the notifications.
package notification

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mori-akira/jibun-dashboard/api/internal/app"
	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/convert"
	"github.com/mori-akira/jibun-dashboard/api/internal/openapi"
	gen "github.com/mori-akira/jibun-dashboard/api/internal/openapi/notification"
	"github.com/mori-akira/jibun-dashboard/api/internal/repository"
)

type SubscriptionStore interface {
	Get(ctx context.Context, userID, subscriptionID string) (*repository.PushSubscriptionItem, error)
	Put(ctx context.Context, item repository.PushSubscriptionItem) error
	Delete(ctx context.Context, userID, subscriptionID string) error
}

type Deps struct {
	Subscriptions SubscriptionStore
	// Now returns the current time. Leave it nil to use time.Now.
	Now func() time.Time
}

// Handler implements the generated StrictServerInterface.
type Handler struct {
	Deps
}

var _ gen.StrictServerInterface = (*Handler)(nil)

func NewHandler(deps Deps) *Handler {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &Handler{Deps: deps}
}

// Register mounts the Notification routes on mux under basePath (e.g. "/api/v1").
func Register(mux *http.ServeMux, basePath string, h *Handler) {
	strict := gen.NewStrictHandlerWithOptions(h, nil, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  apperror.WriteRequestError,
		ResponseErrorHandlerFunc: apperror.WriteResponseError,
	})
	gen.HandlerWithOptions(strict, gen.StdHTTPServerOptions{
		BaseURL:          basePath,
		BaseRouter:       mux,
		ErrorHandlerFunc: apperror.WriteParamError,
	})
}

// Mount registers the Notification routes with the shared dependencies. It is an app.RegisterFunc.
func Mount(mux *http.ServeMux, deps app.Deps) {
	Register(mux, deps.Config.BasePath, NewHandler(Deps{
		Subscriptions: repository.NewPushSubscriptionRepository(deps.DynamoDB, deps.Config),
	}))
}

// PutNotificationSubscriptions adds a device to the destinations of the user's notifications.
// A device already there, which has the same endpoint, gets the new keys.
func (h *Handler) PutNotificationSubscriptions(ctx context.Context, req gen.PutNotificationSubscriptionsRequestObject) (gen.PutNotificationSubscriptionsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if err := apperror.RequireBody(req.Body); err != nil {
		return nil, err
	}
	if !isPushService(ctx, req.Body.Endpoint) {
		return nil, apperror.BadRequest("Endpoint is not of a supported push service.")
	}

	id := subscriptionID(req.Body.Endpoint)
	current, err := h.Subscriptions.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	now := convert.FormatDateTime(h.Now())
	created := now
	if current != nil {
		created = current.CreatedDateTime
	}
	if err := h.Subscriptions.Put(ctx, repository.PushSubscriptionItem{
		UserID:          userID,
		SubscriptionID:  id,
		Endpoint:        req.Body.Endpoint,
		P256dh:          req.Body.Keys.P256dh,
		Auth:            req.Body.Keys.Auth,
		CreatedDateTime: created,
		UpdatedDateTime: now,
	}); err != nil {
		return nil, err
	}
	return gen.PutNotificationSubscriptions200JSONResponse(openapi.PushSubscriptionId{SubscriptionId: id}), nil
}

// DeleteNotificationSubscriptions removes a device from the destinations. A missing one is not an error,
// because the push-notification batch may have deleted it already.
func (h *Handler) DeleteNotificationSubscriptions(ctx context.Context, req gen.DeleteNotificationSubscriptionsRequestObject) (gen.DeleteNotificationSubscriptionsResponseObject, error) {
	userID, err := auth.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.Subscriptions.Delete(ctx, userID, req.SubscriptionId); err != nil {
		return nil, err
	}
	return gen.DeleteNotificationSubscriptions204Response{}, nil
}

func subscriptionID(endpoint string) string {
	sum := sha256.Sum256([]byte(endpoint))
	return hex.EncodeToString(sum[:])
}

// The hosts of the push services of the browsers. An entry that starts with a dot matches the subdomains.
var pushServiceHosts = []string{
	"fcm.googleapis.com", // Chrome and other Chromium browsers
	"jmt17.google.com",   // Chrome, for some of the devices
	".push.apple.com",    // Safari
	".push.services.mozilla.com",
	".notify.windows.com", // Edge
}

// isPushService reports whether endpoint is a URL of a known push service. The batch sends a request to the endpoint,
// so any other URL would let a user make it call an arbitrary server.
func isPushService(ctx context.Context, endpoint string) bool {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	for _, allowed := range pushServiceHosts {
		if host == allowed || (allowed[0] == '.' && strings.HasSuffix(host, allowed)) {
			return true
		}
	}
	// Tells which host to add when a browser starts to use another one.
	slog.WarnContext(ctx, "unsupported push service", "host", host)
	return false
}
