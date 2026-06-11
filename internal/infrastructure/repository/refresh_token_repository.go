package repository

import (
	"context"
	"errors"

	"github.com/customer-hub/support-backend/internal/domain/auth"
	"github.com/customer-hub/support-backend/pkg/apperrors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type refreshTokenRepo struct {
	pool *pgxpool.Pool
}

func NewRefreshTokenRepository(pool *pgxpool.Pool) auth.Repository {
	return &refreshTokenRepo{pool: pool}
}

func (r *refreshTokenRepo) Save(ctx context.Context, rt *auth.RefreshToken) error {
	q := `INSERT INTO refresh_tokens (id, user_id, token, expires_at, created_at)
		VALUES ($1,$2,$3,$4,$5)`
	_, err := r.pool.Exec(ctx, q, rt.ID, rt.UserID, rt.Token, rt.ExpiresAt, rt.CreatedAt)
	return err
}

func (r *refreshTokenRepo) GetByToken(ctx context.Context, token string) (*auth.RefreshToken, error) {
	q := `SELECT id, user_id, token, expires_at, revoked_at, created_at
		FROM refresh_tokens WHERE token=$1`
	rt := &auth.RefreshToken{}
	err := r.pool.QueryRow(ctx, q, token).Scan(
		&rt.ID, &rt.UserID, &rt.Token, &rt.ExpiresAt, &rt.RevokedAt, &rt.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return rt, nil
}

func (r *refreshTokenRepo) RevokeByUserID(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		"UPDATE refresh_tokens SET revoked_at=NOW() WHERE user_id=$1 AND revoked_at IS NULL", userID)
	return err
}

func (r *refreshTokenRepo) RevokeToken(ctx context.Context, token string) error {
	_, err := r.pool.Exec(ctx,
		"UPDATE refresh_tokens SET revoked_at=NOW() WHERE token=$1", token)
	return err
}
