// Package database provides the PostgreSQL connection pool used by repositories.
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/gwtech/customer-hub-support-backend/pkg/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Pinger is the subset of the pool used by the readiness check; it keeps the
// health handler decoupled from pgx for testability.
type Pinger interface {
	Ping(ctx context.Context) error
}

// NewPool opens a pgx connection pool honoring the configured limits and
// timeouts (RN03) and verifies connectivity with an initial Ping.
func NewPool(ctx context.Context, cfg config.DatabaseConfig) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.ConnString())
	if err != nil {
		return nil, fmt.Errorf("parse pool config: %w", err)
	}
	poolCfg.MaxConns = int32(cfg.MaxConns)
	connTimeout := time.Duration(cfg.ConnTimeoutSeconds) * time.Second
	poolCfg.ConnConfig.ConnectTimeout = connTimeout

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, connTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}
