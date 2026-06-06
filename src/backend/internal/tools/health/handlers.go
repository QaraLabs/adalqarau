package health

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

// Handler provides HTTP handlers for health check endpoints.
type Handler struct {
	healthChecker *Checker
}

// NewHandler creates a new health check handler.
func NewHandler(healthChecker *Checker) *Handler {
	return &Handler{
		healthChecker: healthChecker,
	}
}

// HealthHandler handles GET /health requests.
func (h *Handler) HealthHandler(w http.ResponseWriter, r *http.Request) {
	const op = "health.Handler.HealthHandler"

	ctx := r.Context()
	logger.Debug(ctx, "Health check requested", slog.String("operation", op))

	health := h.healthChecker.CheckHealth(ctx)
	h.writeHealthResponse(ctx, w, health)
}

// ReadinessHandler handles GET /readiness requests.
func (h *Handler) ReadinessHandler(w http.ResponseWriter, r *http.Request) {
	const op = "health.Handler.ReadinessHandler"

	ctx := r.Context()
	logger.Debug(ctx, "Readiness check requested", slog.String("operation", op))

	health := h.healthChecker.CheckReadiness(ctx)
	h.writeHealthResponse(ctx, w, health)
}

// LivenessHandler handles GET /liveness requests.
func (h *Handler) LivenessHandler(w http.ResponseWriter, r *http.Request) {
	const op = "health.Handler.LivenessHandler"

	ctx := r.Context()
	logger.Debug(ctx, "Liveness check requested", slog.String("operation", op))

	health := h.healthChecker.CheckLiveness(ctx)
	h.writeHealthResponse(ctx, w, health)
}

func (h *Handler) writeHealthResponse(
	ctx context.Context,
	w http.ResponseWriter,
	health map[string]interface{},
) {
	// Set content type
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	// Determine HTTP status code based on health status
	statusCode := http.StatusOK
	if status, ok := health["status"].(string); ok {
		switch status {
		case "UP":
			statusCode = http.StatusOK
		case "DEGRADED":
			statusCode = http.StatusOK // 200 for degraded but still functional
		case "DOWN":
			statusCode = http.StatusServiceUnavailable
		default:
			statusCode = http.StatusInternalServerError
		}
	}

	w.WriteHeader(statusCode)

	// Encode and write response
	if err := json.NewEncoder(w).Encode(health); err != nil {
		logger.Error(ctx, "Failed to encode health response", logger.WithError(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Log health check result
	status := "unknown"
	if s, ok := health["status"].(string); ok {
		status = s
	}
	logger.Info(ctx, "Health check completed",
		slog.String("status", status),
		slog.Int("status_code", statusCode))
}

// RegisterRoutes registers health check routes with the provided mux.
func RegisterRoutes(mux *http.ServeMux, handler *Handler) {
	mux.HandleFunc("/health", handler.HealthHandler)
	mux.HandleFunc("/readiness", handler.ReadinessHandler)
	mux.HandleFunc("/liveness", handler.LivenessHandler)

	// Also register Kubernetes-style endpoints
	mux.HandleFunc("/healthz", handler.HealthHandler)
	mux.HandleFunc("/readyz", handler.ReadinessHandler)
	mux.HandleFunc("/livez", handler.LivenessHandler)
}
