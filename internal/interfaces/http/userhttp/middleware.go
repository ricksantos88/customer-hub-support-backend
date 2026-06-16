// Package userhttp adapts the identity use cases to HTTP (handlers, DTOs and the
// authentication middleware) for spec 02.
package userhttp

import (
	"net/http"
	"strings"

	domuser "github.com/gwtech/customer-hub-support-backend/internal/domain/user"
	"github.com/gwtech/customer-hub-support-backend/internal/interfaces/http/authctx"
	"github.com/gwtech/customer-hub-support-backend/pkg/apperrors"
	"github.com/gwtech/customer-hub-support-backend/pkg/httputil"
)

// ParseFunc validates a raw access token and returns the authenticated user
// (id + role). Provided by wiring to keep this layer off the infra packages.
type ParseFunc func(raw string) (*domuser.User, error)

// Authenticator builds middleware that requires a valid Bearer access token and
// injects the authenticated user into the context (spec 02 §Fluxos).
func Authenticator(parse ParseFunc) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw := bearerToken(r)
			if raw == "" {
				httputil.Error(w, r, apperrors.Unauthorized("token ausente"))
				return
			}
			u, err := parse(raw)
			if err != nil {
				httputil.Error(w, r, apperrors.Unauthorized("token inválido"))
				return
			}
			next.ServeHTTP(w, r.WithContext(authctx.With(r.Context(), u)))
		})
	}
}

func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if len(h) > len(prefix) && strings.EqualFold(h[:len(prefix)], prefix) {
		return strings.TrimSpace(h[len(prefix):])
	}
	return ""
}
