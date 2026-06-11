package auth

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	domainAuth "github.com/customer-hub/support-backend/internal/domain/auth"
	"github.com/customer-hub/support-backend/internal/domain/user"
	"github.com/customer-hub/support-backend/pkg/apperrors"
	"github.com/customer-hub/support-backend/pkg/crypto"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 7 * 24 * time.Hour
)

type Claims struct {
	UserID    uuid.UUID `json:"user_id"`
	CompanyID uuid.UUID `json:"company_id"`
	Role      user.Role `json:"role"`
	jwt.RegisteredClaims
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type UseCase struct {
	userRepo user.Repository
	authRepo domainAuth.Repository
}

func NewUseCase(userRepo user.Repository, authRepo domainAuth.Repository) *UseCase {
	return &UseCase{userRepo: userRepo, authRepo: authRepo}
}

func (uc *UseCase) Login(ctx context.Context, email, password string) (*TokenPair, error) {
	u, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, apperrors.ErrInvalidCredentials
	}
	if !u.Active {
		return nil, apperrors.ErrAccountDisabled
	}
	if !crypto.CheckPassword(u.PasswordHash, password) {
		return nil, apperrors.ErrInvalidCredentials
	}
	return uc.issueTokenPair(ctx, u)
}

func (uc *UseCase) Refresh(ctx context.Context, rawToken string) (*TokenPair, error) {
	rt, err := uc.authRepo.GetByToken(ctx, rawToken)
	if err != nil {
		return nil, apperrors.ErrInvalidToken
	}
	if rt.RevokedAt != nil {
		return nil, apperrors.ErrTokenRevoked
	}
	if time.Now().After(rt.ExpiresAt) {
		return nil, apperrors.ErrTokenExpired
	}
	if err := uc.authRepo.RevokeToken(ctx, rawToken); err != nil {
		return nil, err
	}
	u, err := uc.userRepo.GetByID(ctx, rt.UserID)
	if err != nil {
		return nil, err
	}
	return uc.issueTokenPair(ctx, u)
}

func (uc *UseCase) Logout(ctx context.Context, userID uuid.UUID) error {
	return uc.authRepo.RevokeByUserID(ctx, userID)
}

func (uc *UseCase) issueTokenPair(ctx context.Context, u *user.User) (*TokenPair, error) {
	accessToken, err := uc.signAccessToken(u)
	if err != nil {
		return nil, fmt.Errorf("sign access token: %w", err)
	}
	refreshTokenStr := uuid.NewString()
	now := time.Now().UTC()
	rt := &domainAuth.RefreshToken{
		ID:        uuid.New(),
		UserID:    u.ID,
		Token:     refreshTokenStr,
		ExpiresAt: now.Add(refreshTokenTTL),
		CreatedAt: now,
	}
	if err := uc.authRepo.Save(ctx, rt); err != nil {
		return nil, fmt.Errorf("save refresh token: %w", err)
	}
	return &TokenPair{AccessToken: accessToken, RefreshToken: refreshTokenStr}, nil
}

func (uc *UseCase) signAccessToken(u *user.User) (string, error) {
	secret := jwtSecret()
	claims := Claims{
		UserID:    u.ID,
		CompanyID: u.CompanyID,
		Role:      u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ParseAccessToken(tokenStr string) (*Claims, error) {
	secret := jwtSecret()
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, apperrors.ErrTokenExpired
		}
		return nil, apperrors.ErrInvalidToken
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, apperrors.ErrInvalidToken
	}
	return claims, nil
}

func jwtSecret() string {
	s := os.Getenv("JWT_SECRET")
	if s == "" {
		return "changeme"
	}
	return s
}
