package main

import (
	"log/slog"

	"github.com/go-chi/chi/v5"
	"github.com/gwtech/customer-hub-support-backend/pkg/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// buildMounts assembles the /v1 route groups for the business features. Each
// feature appends its mount here as it is wired in.
func buildMounts(cfg *config.Config, pool *pgxpool.Pool, log *slog.Logger) []func(chi.Router) {
	var mounts []func(chi.Router)
	mounts = append(mounts, identityMount(cfg, pool, log))
	mounts = append(mounts, companyMount(cfg, pool, log))
	return mounts
}
