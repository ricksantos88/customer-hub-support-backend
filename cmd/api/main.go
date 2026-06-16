// Command api is the single entrypoint of the service. main stays thin: it loads
// config, wires dependencies, starts the HTTP server and handles graceful
// shutdown (AGENTS.md §1, §8).
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gwtech/customer-hub-support-backend/internal/infrastructure/database"
	nethttp "github.com/gwtech/customer-hub-support-backend/internal/interfaces/http"
	"github.com/gwtech/customer-hub-support-backend/internal/interfaces/http/health"
	"github.com/gwtech/customer-hub-support-backend/pkg/config"
	"github.com/gwtech/customer-hub-support-backend/pkg/logger"
)

// version is overridable at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := run(); err != nil {
		// Boot failures are fatal and printed plainly; the logger may not exist yet.
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := logger.New(cfg.Log.Level)
	slog.SetDefault(log)
	log.Info("starting service",
		slog.String("env", string(cfg.App.Env)),
		slog.Int("port", cfg.App.Port),
		slog.String("version", version))

	ctx := context.Background()
	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer pool.Close()

	router := nethttp.NewRouter(nethttp.RouterDeps{
		Logger:    log,
		Health:    health.NewHandler(pool, version),
		Mounts:    buildMounts(cfg, pool, log),
		DocsMount: buildDocsMount(cfg, log),
	})

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.App.Port),
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.App.ReadTimeoutSeconds) * time.Second,
		WriteTimeout: time.Duration(cfg.App.WriteTimeoutSeconds) * time.Second,
		IdleTimeout:  time.Duration(cfg.App.IdleTimeoutSeconds) * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Info("http server listening", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		return fmt.Errorf("server failed: %w", err)
	case sig := <-stop:
		log.Info("shutdown signal received", slog.String("signal", sig.String()))
	}

	// Graceful shutdown: stop accepting connections and drain in-flight requests
	// within the configured timeout (RN06, AGENTS.md §8).
	shutdownCtx, cancel := context.WithTimeout(context.Background(),
		time.Duration(cfg.App.ShutdownTimeoutSeconds)*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown failed: %w", err)
	}
	log.Info("server stopped cleanly")
	return nil
}
