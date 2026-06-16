package user

import (
	"context"
	"errors"
	"time"
)

// Repository-level sentinel errors. The application layer maps these to the
// standardized API errors (409/404/...).
var (
	ErrEmailTaken    = errors.New("email já cadastrado")
	ErrDocumentTaken = errors.New("documento já cadastrado")
	ErrNotFound      = errors.New("usuário não encontrado")
)

// ListFilter carries pagination and optional filters for listing users (RN04).
type ListFilter struct {
	Limit     int
	Offset    int
	Role      *Role
	Active    *bool
	ManagerID *string // forced to the caller's id for managers
}

// Page is a paginated result set.
type Page struct {
	Data   []User
	Total  int
	Limit  int
	Offset int
}

// Repository persists users. Implementations use prepared statements only
// (AGENTS.md §6) and run uniqueness+insert in a transaction.
type Repository interface {
	Create(ctx context.Context, u *User) error
	GetByID(ctx context.Context, id string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	List(ctx context.Context, f ListFilter) (*Page, error)
	Update(ctx context.Context, u *User) error
	SoftDelete(ctx context.Context, id string, now time.Time) error
	UpdatePassword(ctx context.Context, id, passwordHash string, now time.Time) error
}

// RefreshToken is a persisted, revocable refresh token (only its hash is stored).
type RefreshToken struct {
	ID        string
	UserID    string
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

// RefreshTokenRepository persists refresh tokens for rotation and revocation.
type RefreshTokenRepository interface {
	Store(ctx context.Context, rt *RefreshToken) error
	GetByHash(ctx context.Context, tokenHash string) (*RefreshToken, error)
	Revoke(ctx context.Context, id string, now time.Time) error
	RevokeAllForUser(ctx context.Context, userID string, now time.Time) error
}
