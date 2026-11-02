package health

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
)

// Handler provides HTTP handlers for health check endpoints.
type Handler struct {
	logger        *slog.Logger
	healthChecker *Checker
}

// NewHandler creates a new health check handler.
func NewHandler(logger *slog.Logger, healthChecker *Checker) *Handler {
	return &Handler{
		logger:        logging.Required(logger),
		healthChecker: healthChecker,
	}
}

// HealthHandler handles GET /health requests.
func (h *Handler) HealthHandler(w http.ResponseWriter, r *http.Request) {
	const op = "health.Handler.HealthHandler"

	ctx := r.Context()
	h.logger.DebugContext(ctx, "Health check requested", slog.String("operation", op))

	health := h.healthChecker.CheckHealth(ctx)
	h.writeHealthResponse(ctx, w, health)
}

func (h *Handler) writeHealthResponse(
	ctx context.Context,
	w http.ResponseWriter,
	health map[string]any,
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
		case "UP", statusOK:
			statusCode = http.StatusOK
		case statusUnavailable:
			statusCode = http.StatusServiceUnavailable
		default:
			statusCode = http.StatusInternalServerError
		}
	}

	w.WriteHeader(statusCode)

	// Encode and write response
	if err := json.NewEncoder(w).Encode(health); err != nil {
		h.logger.ErrorContext(ctx, "Failed to encode health response", logging.WithError(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Log health check result
	status := "unknown"
	if s, ok := health["status"].(string); ok {
		status = s
	}
	h.logger.InfoContext(ctx, "Health check completed",
		slog.String("status", status),
		slog.Int("status_code", statusCode))
}
