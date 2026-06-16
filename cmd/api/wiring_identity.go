package main

import (
	"errors"
	"log/slog"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/gwtech/customer-hub-support-backend/internal/application/identity"
	domuser "github.com/gwtech/customer-hub-support-backend/internal/domain/user"
	"github.com/gwtech/customer-hub-support-backend/internal/infrastructure/auth"
	"github.com/gwtech/customer-hub-support-backend/internal/infrastructure/persistence"
	"github.com/gwtech/customer-hub-support-backend/internal/interfaces/http/ratelimit"
	"github.com/gwtech/customer-hub-support-backend/internal/interfaces/http/userhttp"
	"github.com/gwtech/customer-hub-support-backend/pkg/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// identityMount wires the feature 02 (users/auth/RBAC) routes under /v1.
func identityMount(cfg *config.Config, pool *pgxpool.Pool, log *slog.Logger) func(chi.Router) {
	userRepo := persistence.NewUserRepository(pool)
	tokenRepo := persistence.NewRefreshTokenRepository(pool)
	hasher := auth.NewHasher()
	tokens := auth.NewTokenService(
		cfg.Auth.JWTSecret.Reveal(),
		time.Duration(cfg.Auth.AccessTokenTTLMin)*time.Minute,
		time.Duration(cfg.Auth.RefreshTokenTTLDay)*24*time.Hour,
	)
	svc := identity.NewService(userRepo, tokenRepo, hasher, tokens)

	// parse adapts the token service into the userhttp.ParseFunc (interface layer
	// stays decoupled from the JWT implementation).
	parse := func(raw string) (*domuser.User, error) {
		claims, err := tokens.ParseAccessToken(raw)
		if err != nil {
			return nil, errors.New("invalid token")
		}
		return &domuser.User{ID: claims.UserID, Role: claims.Role}, nil
	}

	limiter := ratelimit.New(5, time.Minute)
	handler := userhttp.NewHandler(svc, parse, limiter)
	return handler.Routes
}
