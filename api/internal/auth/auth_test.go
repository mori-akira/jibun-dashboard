package auth

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"

	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
)

// captured runs a request through Middleware and returns the claims the handler saw.
func captured(t *testing.T, source Source, r *http.Request) (Claims, bool) {
	t.Helper()
	var got Claims
	var ok bool
	h := Middleware(source, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got, ok = FromContext(r.Context())
	}))
	h.ServeHTTP(httptest.NewRecorder(), r)
	return got, ok
}

func TestAPIGateway(t *testing.T) {
	// Go through the real adapter, so the test also covers how it stores the request context.
	run := func(t *testing.T, claims map[string]string) (Claims, bool) {
		t.Helper()
		var got Claims
		var ok bool
		h := Middleware(APIGateway, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got, ok = FromContext(r.Context())
			w.WriteHeader(http.StatusNoContent)
		}))
		ev := events.APIGatewayV2HTTPRequest{
			Version: "2.0",
			RawPath: "/api/v1/settings",
			RequestContext: events.APIGatewayV2HTTPRequestContext{
				HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{Method: http.MethodGet},
			},
		}
		ev.Headers = map[string]string{"authorization": "Bearer token-1"}
		if claims != nil {
			ev.RequestContext.Authorizer = &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: claims},
			}
		}
		if _, err := httpadapter.NewV2(h).ProxyWithContext(context.Background(), ev); err != nil {
			t.Fatal(err)
		}
		return got, ok
	}

	t.Run("claims from the authorizer", func(t *testing.T) {
		got, ok := run(t, map[string]string{"sub": "user-1", "email": "a@example.com"})
		if !ok || got != (Claims{Subject: "user-1", Email: "a@example.com", AccessToken: "token-1"}) {
			t.Errorf("got %+v, %v", got, ok)
		}
	})
	t.Run("no authorizer", func(t *testing.T) {
		if got, ok := run(t, nil); ok {
			t.Errorf("got %+v, want none", got)
		}
	})
	t.Run("no sub", func(t *testing.T) {
		if got, ok := run(t, map[string]string{"email": "a@example.com"}); ok {
			t.Errorf("got %+v, want none", got)
		}
	})
}

func TestUnverifiedBearer(t *testing.T) {
	jwt := func(payload string) string {
		return "e30." + base64.RawURLEncoding.EncodeToString([]byte(payload)) + ".sig"
	}
	token := func(payload string) string { return "Bearer " + jwt(payload) }
	tests := []struct {
		name   string
		header string
		want   Claims
		wantOK bool
	}{
		{"valid", token(`{"sub":"user-1","email":"a@example.com"}`), Claims{"user-1", "a@example.com", jwt(`{"sub":"user-1","email":"a@example.com"}`)}, true},
		{"no email", token(`{"sub":"user-1"}`), Claims{Subject: "user-1", AccessToken: jwt(`{"sub":"user-1"}`)}, true},
		{"no sub", token(`{"email":"a@example.com"}`), Claims{}, false},
		{"no header", "", Claims{}, false},
		{"not bearer", "Basic abc", Claims{}, false},
		{"not a jwt", "Bearer abc", Claims{}, false},
		{"broken payload", "Bearer e30.!!!.sig", Claims{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.header != "" {
				r.Header.Set("Authorization", tt.header)
			}
			got, ok := captured(t, UnverifiedBearer, r)
			if ok != tt.wantOK || got != tt.want {
				t.Errorf("got %+v, %v; want %+v, %v", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestUserID(t *testing.T) {
	if _, err := UserID(context.Background()); !isStatus(err, http.StatusUnauthorized) {
		t.Errorf("without claims: got %v, want 401", err)
	}
	ctx := context.WithValue(context.Background(), contextKey{}, Claims{Subject: "user-1"})
	if id, err := UserID(ctx); err != nil || id != "user-1" {
		t.Errorf("got %q, %v", id, err)
	}
}

func TestAccessToken(t *testing.T) {
	ctx := context.WithValue(context.Background(), contextKey{}, Claims{Subject: "user-1"})
	if _, err := AccessToken(ctx); !isStatus(err, http.StatusUnauthorized) {
		t.Errorf("without a token: got %v, want 401", err)
	}
	ctx = context.WithValue(context.Background(), contextKey{}, Claims{Subject: "user-1", AccessToken: "token-1"})
	if token, err := AccessToken(ctx); err != nil || token != "token-1" {
		t.Errorf("got %q, %v", token, err)
	}
}

func isStatus(err error, status int) bool {
	var appErr *apperror.Error
	return errors.As(err, &appErr) && appErr.Status == status
}
