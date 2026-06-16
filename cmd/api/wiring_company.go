package main

import (
	"errors"
	"log/slog"
	"time"

	"github.com/go-chi/chi/v5"
	appcompany "github.com/gwtech/customer-hub-support-backend/internal/application/company"
	domuser "github.com/gwtech/customer-hub-support-backend/internal/domain/user"
	"github.com/gwtech/customer-hub-support-backend/internal/infrastructure/auth"
	"github.com/gwtech/customer-hub-support-backend/internal/infrastructure/persistence"
	"github.com/gwtech/customer-hub-support-backend/internal/interfaces/http/companyhttp"
	"github.com/gwtech/customer-hub-support-backend/internal/interfaces/http/userhttp"
	"github.com/gwtech/customer-hub-support-backend/pkg/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// companyMount wires the feature 03 (companies/branches) routes under /v1, behind
// the JWT auth middleware (every company route requires authentication).
func companyMount(cfg *config.Config, pool *pgxpool.Pool, log *slog.Logger) func(chi.Router) {
	repo := persistence.NewCompanyRepository(pool)
	userRepo := persistence.NewUserRepository(pool)
	svc := appcompany.NewService(repo, userRepo)
	handler := companyhttp.NewHandler(svc)

	tokens := auth.NewTokenService(
		cfg.Auth.JWTSecret.Reveal(),
		time.Duration(cfg.Auth.AccessTokenTTLMin)*time.Minute,
		time.Duration(cfg.Auth.RefreshTokenTTLDay)*24*time.Hour,
	)
	parse := func(raw string) (*domuser.User, error) {
		claims, err := tokens.ParseAccessToken(raw)
		if err != nil {
			return nil, errors.New("invalid token")
		}
		return &domuser.User{ID: claims.UserID, Role: claims.Role}, nil
	}

	return func(r chi.Router) {
		r.Group(func(priv chi.Router) {
			priv.Use(userhttp.Authenticator(parse))
			handler.Routes(priv)
		})
	}
}
