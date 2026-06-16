// Package company holds the company/branch use cases (spec 03).
package company

import (
	"context"

	domuser "github.com/gwtech/customer-hub-support-backend/internal/domain/user"
)

// UserLookup resolves users for role/active checks when managing links (RN06/RN07).
type UserLookup interface {
	GetByID(ctx context.Context, id string) (*domuser.User, error)
}
