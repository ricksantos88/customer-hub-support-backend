package http

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/gwtech/customer-hub-support-backend/internal/interfaces/http/health"
	"github.com/gwtech/customer-hub-support-backend/internal/interfaces/http/middleware"
)

// RouterDeps carries the dependencies needed to build the HTTP router. Feature
// route groups are registered via Mount funcs so each feature owns its wiring.
type RouterDeps struct {
	Logger *slog.Logger
	Health *health.Handler
	// Mounts registers additional route groups (features 02/03) under /v1.
	Mounts []func(r chi.Router)
	// DocsMount registers the docs handler (feature 05) at the root, if enabled.
	DocsMount func(r chi.Router)
}

// NewRouter assembles the chi router with the base middleware chain
// (RequestID -> Recovery -> StructuredLogging) and mounts all routes.
func NewRouter(deps RouterDeps) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Recovery(deps.Logger))
	r.Use(middleware.StructuredLogging(deps.Logger))

	// Health probes (public, no /v1 prefix).
	r.Get("/healthz", deps.Health.Live)
	r.Get("/readyz", deps.Health.Ready)

	// Versioned API surface.
	r.Route("/v1", func(api chi.Router) {
		for _, mount := range deps.Mounts {
			mount(api)
		}
	})

	if deps.DocsMount != nil {
		deps.DocsMount(r)
	}

	return r
}
