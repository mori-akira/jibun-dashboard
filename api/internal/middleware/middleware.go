// Package middleware provides the net/http middlewares applied to every request.
package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/mori-akira/jibun-dashboard/api/internal/apperror"
)

// Wrap applies the common middlewares. The first one runs outermost.
func Wrap(h http.Handler) http.Handler {
	return Logging(Recover(h))
}

// Recover turns a panic into a 500 response, so that one bad request does not crash the Lambda.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				apperror.WriteUnexpected(w, r, fmt.Errorf("panic: %v", v))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// Logging writes one access log line per request.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.InfoContext(r.Context(), "request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"durationMs", time.Since(start).Milliseconds(),
		)
	})
}

// statusRecorder remembers the status code, which http.ResponseWriter does not expose.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
