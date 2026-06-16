// Package authctx stores and retrieves the authenticated user on the request
// context, decoupling handlers from the auth mechanism.
package authctx

import (
	"context"

	domuser "github.com/gwtech/customer-hub-support-backend/internal/domain/user"
)

type ctxKey struct{}

// With returns a context carrying the authenticated user.
func With(ctx context.Context, u *domuser.User) context.Context {
	return context.WithValue(ctx, ctxKey{}, u)
}

// From returns the authenticated user, or nil if the request is unauthenticated.
func From(ctx context.Context) *domuser.User {
	u, _ := ctx.Value(ctxKey{}).(*domuser.User)
	return u
}
