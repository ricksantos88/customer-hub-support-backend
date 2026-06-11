package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	appauth "github.com/customer-hub/support-backend/internal/application/auth"
	appcompany "github.com/customer-hub/support-backend/internal/application/company"
	"github.com/customer-hub/support-backend/internal/application/registry"
	appuser "github.com/customer-hub/support-backend/internal/application/user"
	"github.com/customer-hub/support-backend/internal/infrastructure/database"
	"github.com/customer-hub/support-backend/internal/infrastructure/repository"
	"github.com/customer-hub/support-backend/internal/interfaces/http/handler"
	"github.com/customer-hub/support-backend/internal/interfaces/http/router"
	"github.com/customer-hub/support-backend/pkg/logger"
)

func main() {
	ctx := context.Background()

	dsn := mustEnv("DB_DSN")
	pool, err := database.NewPool(ctx, dsn)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// repositories
	companyRepo := repository.NewCompanyRepository(pool)
	userRepo := repository.NewUserRepository(pool)
	authRepo := repository.NewRefreshTokenRepository(pool)
	transactor := database.NewTransactor(pool)

	// use cases
	companyUC := appcompany.NewUseCase(companyRepo)
	userUC := appuser.NewUseCase(userRepo)
	authUC := appauth.NewUseCase(userRepo, authRepo)
	registryUC := registry.NewUseCase(companyRepo, userRepo, transactor)

	// handlers
	registryH := handler.NewRegistryHandler(registryUC)
	authH := handler.NewAuthHandler(authUC)
	companyH := handler.NewCompanyHandler(companyUC)
	userH := handler.NewUserHandler(userUC)

	// router + docs
	serverURL := "http://localhost:" + getEnv("PORT", "8080")
	r := router.New(registryH, authH, companyH, userH, serverURL)

	port := getEnv("PORT", "8080")
	addr := fmt.Sprintf(":%s", port)
	logger.Info("server starting", "addr", addr)

	if err := http.ListenAndServe(addr, r); err != nil {
		logger.Error("server error", "error", err)
		os.Exit(1)
	}
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		logger.Error("required env var not set", "key", key)
		os.Exit(1)
	}
	return v
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
