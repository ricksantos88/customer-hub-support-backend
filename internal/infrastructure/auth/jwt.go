package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	domuser "github.com/gwtech/customer-hub-support-backend/internal/domain/user"
)

// ErrInvalidToken is returned for any token that fails signature/claims checks.
var ErrInvalidToken = errors.New("token inválido")

// Claims is the access-token payload (spec 02 §Fluxos): user_id, role, iat, exp.
type Claims struct {
	UserID string       `json:"user_id"`
	Role   domuser.Role `json:"role"`
	jwt.RegisteredClaims
}

// TokenService issues and validates JWT access tokens and opaque refresh tokens.
type TokenService struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

// NewTokenService builds a token service. accessTTL/refreshTTL come from config.
func NewTokenService(secret string, accessTTL, refreshTTL time.Duration) *TokenService {
	return &TokenService{secret: []byte(secret), accessTTL: accessTTL, refreshTTL: refreshTTL}
}

// AccessTTL exposes the access token lifetime (seconds) for the API response.
func (s *TokenService) AccessTTLSeconds() int { return int(s.accessTTL.Seconds()) }

// RefreshTTL exposes the refresh token lifetime.
func (s *TokenService) RefreshTTL() time.Duration { return s.refreshTTL }

// IssueAccessToken signs an access token for the given user.
func (s *TokenService) IssueAccessToken(userID string, role domuser.Role, now time.Time) (string, error) {
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTTL)),
			Subject:   userID,
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return signed, nil
}

// ParseAccessToken validates the signature and exp/iat and returns the claims.
func (s *TokenService) ParseAccessToken(raw string) (*Claims, error) {
	claims := &Claims{}
	tok, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return s.secret, nil
	})
	if err != nil || !tok.Valid {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

// NewRefreshToken generates a high-entropy opaque refresh token and its storage
// hash. Only the hash is persisted (spec 02 §Considerações de Segurança).
func (s *TokenService) NewRefreshToken() (token string, hash string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("generate refresh token: %w", err)
	}
	token = base64.RawURLEncoding.EncodeToString(buf)
	return token, HashRefreshToken(token), nil
}

// HashRefreshToken returns the SHA-256 hex hash used to look up a refresh token.
func (s *TokenService) HashRefreshToken(token string) string {
	return HashRefreshToken(token)
}

// HashRefreshToken returns the SHA-256 hex hash used to look up a refresh token.
func HashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
