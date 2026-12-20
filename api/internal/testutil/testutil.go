// Package testutil has helpers for the handler tests of the features.
package testutil

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/mori-akira/jibun-dashboard/api/internal/auth"
	"github.com/mori-akira/jibun-dashboard/api/internal/middleware"
)

// Server wraps the routes registered by register in the same middlewares as app.Handler,
// reading the signed-in user from the X-User header.
func Server(t *testing.T, register func(mux *http.ServeMux)) http.Handler {
	t.Helper()
	return ServerWithClaims(t, func(r *http.Request) (auth.Claims, bool) {
		sub := r.Header.Get("X-User")
		return auth.Claims{Subject: sub}, sub != ""
	}, register)
}

// ServerWithClaims is Server with the signed-in user read by claims, for a test that needs
// claims other than the subject (email, access token).
func ServerWithClaims(t *testing.T, claims auth.Source, register func(mux *http.ServeMux)) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	register(mux)
	validated, err := middleware.ValidateRequest("/api/v1", mux)
	if err != nil {
		t.Fatal(err)
	}
	return auth.Middleware(claims, validated)
}

// Do sends a request as user (none when empty) with a JSON body (none when empty).
func Do(h http.Handler, method, path, user, body string) *httptest.ResponseRecorder {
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

// AssertStatus fails the test when the status is not want.
func AssertStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, want, rec.Body)
	}
}

// AssertJSON fails the test when the status is not status or the body is not the JSON want.
func AssertJSON(t *testing.T, rec *httptest.ResponseRecorder, status int, want string) {
	t.Helper()
	AssertStatus(t, rec, status)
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
