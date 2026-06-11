package auth

//go:generate mockgen -source=repository.go -destination=mock/mock_repository.go -package=mock

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Save(ctx context.Context, rt *RefreshToken) error
	GetByToken(ctx context.Context, token string) (*RefreshToken, error)
	RevokeByUserID(ctx context.Context, userID uuid.UUID) error
	RevokeToken(ctx context.Context, token string) error
}
