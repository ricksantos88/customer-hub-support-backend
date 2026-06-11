package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	appauth "github.com/customer-hub/support-backend/internal/application/auth"
	"github.com/customer-hub/support-backend/pkg/apperrors"
	"github.com/customer-hub/support-backend/pkg/httputil"
	"github.com/google/uuid"
)

type contextKey string

const (
	ContextKeyUserID    contextKey = "user_id"
	ContextKeyCompanyID contextKey = "company_id"
	ContextKeyRole      contextKey = "role"
)

func Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			httputil.Err(w, http.StatusUnauthorized, apperrors.ErrMissingToken.Error())
			return
		}
		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims, err := appauth.ParseAccessToken(tokenStr)
		if err != nil {
			if errors.Is(err, apperrors.ErrTokenExpired) {
				httputil.Err(w, http.StatusUnauthorized, apperrors.ErrTokenExpired.Error())
				return
			}
			httputil.Err(w, http.StatusUnauthorized, apperrors.ErrInvalidToken.Error())
			return
		}
		ctx := context.WithValue(r.Context(), ContextKeyUserID, claims.UserID)
		ctx = context.WithValue(ctx, ContextKeyCompanyID, claims.CompanyID)
		ctx = context.WithValue(ctx, ContextKeyRole, string(claims.Role))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetUserID(ctx context.Context) uuid.UUID {
	v, _ := ctx.Value(ContextKeyUserID).(uuid.UUID)
	return v
}

func GetCompanyID(ctx context.Context) uuid.UUID {
	v, _ := ctx.Value(ContextKeyCompanyID).(uuid.UUID)
	return v
}

func GetRole(ctx context.Context) string {
	v, _ := ctx.Value(ContextKeyRole).(string)
	return v
}
