package user

//go:generate mockgen -source=repository.go -destination=mock/mock_repository.go -package=mock

import (
	"context"

	"github.com/google/uuid"
)

type Filter struct {
	Active    *bool
	CompanyID *uuid.UUID
	Page      int
	Limit     int
}

type Repository interface {
	Create(ctx context.Context, u *User) error
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByDocument(ctx context.Context, document string) (*User, error)
	List(ctx context.Context, filter Filter) ([]*User, int, error)
	Update(ctx context.Context, u *User) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
}
