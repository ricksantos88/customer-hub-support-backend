package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/customer-hub/support-backend/internal/domain/user"
	"github.com/customer-hub/support-backend/pkg/apperrors"
	"github.com/customer-hub/support-backend/pkg/txctx"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type userRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) user.Repository {
	return &userRepo{pool: pool}
}

func (r *userRepo) conn(ctx context.Context) dbQuerier {
	if tx, ok := txctx.GetTx(ctx); ok {
		return tx
	}
	return r.pool
}

const userCols = `id, email, document, password_hash, role, company_id, parent_user_id, active, created_at, updated_at`

func (r *userRepo) Create(ctx context.Context, u *user.User) error {
	q := `INSERT INTO users (id, email, document, password_hash, role, company_id, parent_user_id, active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`
	_, err := r.conn(ctx).Exec(ctx, q,
		u.ID, u.Email, u.Document, u.PasswordHash, u.Role, u.CompanyID, u.ParentUserID,
		u.Active, u.CreatedAt, u.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("%w: email or document already exists", apperrors.ErrConflict)
		}
		return err
	}
	return nil
}

func (r *userRepo) GetByID(ctx context.Context, id uuid.UUID) (*user.User, error) {
	q := "SELECT " + userCols + " FROM users WHERE id=$1"
	return r.scanOne(r.conn(ctx).QueryRow(ctx, q, id))
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	q := "SELECT " + userCols + " FROM users WHERE email=$1"
	return r.scanOne(r.conn(ctx).QueryRow(ctx, q, email))
}

func (r *userRepo) GetByDocument(ctx context.Context, document string) (*user.User, error) {
	q := "SELECT " + userCols + " FROM users WHERE document=$1"
	return r.scanOne(r.conn(ctx).QueryRow(ctx, q, document))
}

func (r *userRepo) List(ctx context.Context, f user.Filter) ([]*user.User, int, error) {
	where := "WHERE 1=1"
	args := []any{}
	i := 1
	if f.Active != nil {
		where += fmt.Sprintf(" AND active=$%d", i)
		args = append(args, *f.Active)
		i++
	}
	if f.CompanyID != nil {
		where += fmt.Sprintf(" AND company_id=$%d", i)
		args = append(args, *f.CompanyID)
		i++
	}

	var total int
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM users "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}
	offset := (f.Page - 1) * limit
	if offset < 0 {
		offset = 0
	}
	args = append(args, limit, offset)
	q := fmt.Sprintf("SELECT %s FROM users %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d",
		userCols, where, i, i+1)

	rows, err := r.conn(ctx).Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]*user.User, 0)
	for rows.Next() {
		u, err := r.scanRow(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, u)
	}
	return list, total, rows.Err()
}

func (r *userRepo) Update(ctx context.Context, u *user.User) error {
	q := `UPDATE users SET email=$1, document=$2, password_hash=$3, role=$4,
		company_id=$5, parent_user_id=$6, active=$7, updated_at=NOW()
		WHERE id=$8`
	tag, err := r.conn(ctx).Exec(ctx, q,
		u.Email, u.Document, u.PasswordHash, u.Role,
		u.CompanyID, u.ParentUserID, u.Active, u.ID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperrors.ErrNotFound
	}
	return nil
}

func (r *userRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.conn(ctx).Exec(ctx,
		"UPDATE users SET active=false, updated_at=NOW() WHERE id=$1", id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperrors.ErrNotFound
	}
	return nil
}

func (r *userRepo) scanOne(row pgx.Row) (*user.User, error) {
	u := &user.User{}
	err := row.Scan(&u.ID, &u.Email, &u.Document, &u.PasswordHash, &u.Role,
		&u.CompanyID, &u.ParentUserID, &u.Active, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return u, nil
}

func (r *userRepo) scanRow(rows pgx.Rows) (*user.User, error) {
	u := &user.User{}
	err := rows.Scan(&u.ID, &u.Email, &u.Document, &u.PasswordHash, &u.Role,
		&u.CompanyID, &u.ParentUserID, &u.Active, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}
