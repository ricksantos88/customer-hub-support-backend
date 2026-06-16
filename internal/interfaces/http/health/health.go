// Package health serves the liveness (/healthz) and readiness (/readyz) probes
// used by the orchestrator (AGENTS.md §3, spec 01 RN04/RN05).
package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gwtech/customer-hub-support-backend/internal/infrastructure/database"
	"github.com/gwtech/customer-hub-support-backend/pkg/httputil"
)

// Response is the body of /healthz and /readyz (health_response.schema.json).
type Response struct {
	Status        string            `json:"status"`
	Version       string            `json:"version,omitempty"`
	UptimeSeconds int64             `json:"uptime_seconds,omitempty"`
	Checks        map[string]string `json:"checks,omitempty"`
}

// Handler answers the health probes.
type Handler struct {
	db        database.Pinger
	version   string
	startedAt time.Time
}

// NewHandler builds a health handler. db may be nil only in tests.
func NewHandler(db database.Pinger, version string) *Handler {
	return &Handler{db: db, version: version, startedAt: time.Now()}
}

// Live is the liveness probe: it answers 200 without touching the database
// (RN05) — it only proves the process is up.
//
// @Route    GET /healthz
// @Summary  Liveness probe
// @Tags     health
// @Response 200 HealthResponse "Processo vivo"
func (h *Handler) Live(w http.ResponseWriter, r *http.Request) {
	httputil.JSON(w, http.StatusOK, Response{
		Status:        "ok",
		Version:       h.version,
		UptimeSeconds: int64(time.Since(h.startedAt).Seconds()),
	})
}

// Ready is the readiness probe: it answers 200 only if the database Ping
// responds within the timeout, otherwise 503 (RN04).
//
// @Route    GET /readyz
// @Summary  Readiness probe
// @Tags     health
// @Response 200 HealthResponse "Pronto para receber tráfego"
// @Response 503 HealthResponse "Dependência indisponível"
func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	dbStatus := "ok"
	httpStatus := http.StatusOK
	overall := "ok"
	if h.db == nil || h.db.Ping(ctx) != nil {
		dbStatus = "fail"
		httpStatus = http.StatusServiceUnavailable
		overall = "degraded"
	}
	httputil.JSON(w, httpStatus, Response{
		Status:        overall,
		Version:       h.version,
		UptimeSeconds: int64(time.Since(h.startedAt).Seconds()),
		Checks:        map[string]string{"database": dbStatus},
	})
}
