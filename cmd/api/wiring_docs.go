package main

import (
	"fmt"
	"log/slog"

	"github.com/go-chi/chi/v5"
	"github.com/gwtech/customer-hub-support-backend/internal/interfaces/http/docs"
	"github.com/gwtech/customer-hub-support-backend/pkg/config"
)

// buildDocsMount wires the feature 05 (DocWire OpenAPI) docs handler at /docwire/.
// When docs are disabled (production default, RN08) it returns nil and the routes
// are never registered, so /docwire/* returns 404 (does not reveal the docs exist).
func buildDocsMount(cfg *config.Config, log *slog.Logger) func(chi.Router) {
	if !cfg.Docs.Enabled {
		log.Info("docs disabled", slog.String("env", string(cfg.App.Env)))
		return nil
	}

	engine := docs.BuildEngine(fmt.Sprintf("http://localhost:%d", cfg.App.Port))
	if err := docs.BuildSpec(engine); err != nil {
		// Fail fast at boot on unresolved annotations/types (RN05).
		log.Error("failed to build OpenAPI spec from annotations", slog.Any("err", err))
		panic(err)
	}

	handler := engine.Handler()
	return func(r chi.Router) {
		r.Handle("/docwire", handler)
		r.Handle("/docwire/*", handler)
	}
}
