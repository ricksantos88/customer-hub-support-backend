// Package persistence implements the domain repositories on top of PostgreSQL
// using pgx. Every query uses placeholders — input is never concatenated
// (AGENTS.md §6).
package persistence

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	domuser "github.com/gwtech/customer-hub-support-backend/internal/domain/user"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UserRepository is the PostgreSQL-backed user repository.
type UserRepository struct {
	pool *pgxpool.Pool
}

// NewUserRepository builds a UserRepository.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

const userColumns = `id, name, email, password_hash, document, role, manager_id, active, created_at, updated_at`

// Create inserts a user inside a transaction, mapping unique violations to the
// domain conflict errors (RN12).
func (r *UserRepository) Create(ctx context.Context, u *domuser.User) error {
	const q = `
		INSERT INTO users (name, email, password_hash, document, role, manager_id, active)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at`
	err := r.pool.QueryRow(ctx, q,
		u.Name, u.Email, u.PasswordHash, u.Document, u.Role, u.ManagerID, u.Active,
	).Scan(&u.ID, &u.CreatedAt)
	if err != nil {
		return mapUniqueViolation(err)
	}
	return nil
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*domuser.User, error) {
	const q = `SELECT ` + userColumns + ` FROM users WHERE id = $1`
	return scanUser(r.pool.QueryRow(ctx, q, id))
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domuser.User, error) {
	const q = `SELECT ` + userColumns + ` FROM users WHERE email = $1`
	return scanUser(r.pool.QueryRow(ctx, q, email))
}

// List applies pagination and optional filters. Filter columns are fixed
// identifiers (never interpolated from client input) and values are bound
// parameters (AGENTS.md §6).
func (r *UserRepository) List(ctx context.Context, f domuser.ListFilter) (*domuser.Page, error) {
	var where []string
	var args []any
	add := func(cond string, val any) {
		args = append(args, val)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.Role != nil {
		add("role = $%d", *f.Role)
	}
	if f.Active != nil {
		add("active = $%d", *f.Active)
	}
	if f.ManagerID != nil {
		add("manager_id = $%d", *f.ManagerID)
	}
	clause := ""
	if len(where) > 0 {
		clause = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	if err := r.pool.QueryRow(ctx, "SELECT count(*) FROM users"+clause, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count users: %w", err)
	}

	args = append(args, f.Limit, f.Offset)
	q := fmt.Sprintf("SELECT %s FROM users%s ORDER BY created_at DESC LIMIT $%d OFFSET $%d",
		userColumns, clause, len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	page := &domuser.Page{Limit: f.Limit, Offset: f.Offset, Total: total}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		page.Data = append(page.Data, *u)
	}
	return page, rows.Err()
}

// Update writes the mutable fields and sets updated_at (RN11).
func (r *UserRepository) Update(ctx context.Context, u *domuser.User) error {
	const q = `
		UPDATE users SET name = $2, email = $3, document = $4, role = $5, updated_at = $6
		WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, u.ID, u.Name, u.Email, u.Document, u.Role, time.Now())
	if err != nil {
		return mapUniqueViolation(err)
	}
	if tag.RowsAffected() == 0 {
		return domuser.ErrNotFound
	}
	return nil
}

// SoftDelete sets active=false and updated_at (RN05/RN11).
func (r *UserRepository) SoftDelete(ctx context.Context, id string, now time.Time) error {
	const q = `UPDATE users SET active = false, updated_at = $2 WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id, now)
	if err != nil {
		return fmt.Errorf("soft delete user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domuser.ErrNotFound
	}
	return nil
}

// UpdatePassword writes a new hash and updated_at (RN10/RN11).
func (r *UserRepository) UpdatePassword(ctx context.Context, id, hash string, now time.Time) error {
	const q = `UPDATE users SET password_hash = $2, updated_at = $3 WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id, hash, now)
	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domuser.ErrNotFound
	}
	return nil
}

// rowScanner abstracts pgx.Row and pgx.Rows for shared scanning.
type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(row rowScanner) (*domuser.User, error) {
	var u domuser.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Document,
		&u.Role, &u.ManagerID, &u.Active, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domuser.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan user: %w", err)
	}
	return &u, nil
}

// mapUniqueViolation translates a Postgres unique violation into the matching
// domain conflict error based on the constraint/column involved.
func mapUniqueViolation(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch {
		case strings.Contains(pgErr.ConstraintName, "email"):
			return domuser.ErrEmailTaken
		case strings.Contains(pgErr.ConstraintName, "document"):
			return domuser.ErrDocumentTaken
		}
		return domuser.ErrEmailTaken
	}
	return fmt.Errorf("user write: %w", err)
}
