// Package identity holds the user/auth use cases (orchestration). It depends only
// on the domain and on small ports it declares here (DIP, AGENTS.md §1, §9).
package identity

import (
	"time"

	domuser "github.com/gwtech/customer-hub-support-backend/internal/domain/user"
)

// PasswordHasher hashes and verifies passwords (implemented by infrastructure/auth).
type PasswordHasher interface {
	Hash(plain string) (string, error)
	Verify(hash, plain string) bool
}

// TokenIssuer issues and validates tokens (implemented by infrastructure/auth).
type TokenIssuer interface {
	IssueAccessToken(userID string, role domuser.Role, now time.Time) (string, error)
	NewRefreshToken() (token string, hash string, err error)
	HashRefreshToken(token string) string
	AccessTTLSeconds() int
	RefreshTTL() time.Duration
}

// TokenPair is the result of a successful login/refresh.
type TokenPair struct {
	AccessToken  string
	TokenType    string
	ExpiresIn    int
	RefreshToken string
}
