// Package middleware holds the base HTTP middlewares applied to every request
// (AGENTS.md §3): RequestID -> Recovery -> StructuredLogging. Auth and rate limit
// middlewares live in their feature packages and are composed on top of these.
package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gwtech/customer-hub-support-backend/pkg/apperrors"
	"github.com/gwtech/customer-hub-support-backend/pkg/httputil"
)

const requestIDHeader = "X-Request-ID"

// RequestID assigns a request id (honoring an inbound X-Request-ID), stores it in
// the context and echoes it back in the response header.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(requestIDHeader)
		if id == "" {
			id = uuid.NewString()
		}
		ctx := context.WithValue(r.Context(), httputil.RequestIDKey, id)
		w.Header().Set(requestIDHeader, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Recovery captures panics, logs them with the internal stack and returns a
// generic 500 — never leaking the stack trace to the client (AGENTS.md §3).
func Recovery(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					logger.ErrorContext(r.Context(), "panic recovered",
						slog.Any("panic", rec),
						slog.String("request_id", httputil.RequestID(r)))
					httputil.Error(w, r, apperrors.New(http.StatusInternalServerError,
						"INTERNAL", "erro interno"))
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// statusRecorder captures the response status code for logging.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// StructuredLogging logs one structured JSON line per request with method, path,
// status, latency and request id (AGENTS.md §7). It never logs request bodies.
func StructuredLogging(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			logger.InfoContext(r.Context(), "request handled",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", rec.status),
				slog.Duration("latency", time.Since(start)),
				slog.String("request_id", httputil.RequestID(r)),
			)
		})
	}
}
