package health

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/DACA-Project/daca-api/internal/tools/cron"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

// Handler provides HTTP handlers for health check endpoints.
type Handler struct {
	healthChecker    *Checker
	telemetryManager *cron.JobTelemetryManager
	jobWrapper       *cron.JobWrapper
}

// NewHandler creates a new health check handler.
func NewHandler(healthChecker *Checker) *Handler {
	return &Handler{
		healthChecker: healthChecker,
	}
}

// NewHandlerWithTelemetry creates a new health check handler with job telemetry support.
func NewHandlerWithTelemetry(
	healthChecker *Checker,
	telemetryManager *cron.JobTelemetryManager,
	jobWrapper *cron.JobWrapper,
) *Handler {
	return &Handler{
		healthChecker:    healthChecker,
		telemetryManager: telemetryManager,
		jobWrapper:       jobWrapper,
	}
}

// HealthHandler handles GET /health requests.
func (h *Handler) HealthHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger.Debug(ctx, "Health check requested")

	health := h.healthChecker.CheckHealth(ctx)
	h.writeHealthResponse(ctx, w, health)
}

// ReadinessHandler handles GET /readiness requests.
func (h *Handler) ReadinessHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger.Debug(ctx, "Readiness check requested")

	health := h.healthChecker.CheckReadiness(ctx)
	h.writeHealthResponse(ctx, w, health)
}

// LivenessHandler handles GET /liveness requests.
func (h *Handler) LivenessHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger.Debug(ctx, "Liveness check requested")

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
	var statusCode int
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
	} else {
		statusCode = http.StatusOK // Default to OK if status is missing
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
		logger.WithString("status", status),
		logger.WithInt("status_code", statusCode))
}

// JobMetricsHandler handles GET /jobs/metrics requests.
func (h *Handler) JobMetricsHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if h.telemetryManager == nil {
		http.Error(w, "Job telemetry not available", http.StatusServiceUnavailable)
		return
	}

	logger.Debug(ctx, "Job metrics requested")

	metrics, err := h.telemetryManager.GetAllJobMetrics(ctx)
	if err != nil {
		logger.Error(ctx, "Failed to get job metrics", logger.WithError(err))
		http.Error(w, "Failed to get job metrics", http.StatusInternalServerError)
		return
	}

	h.writeJSONResponse(ctx, w, http.StatusOK, metrics)
}

// JobHealthHandler handles GET /jobs/health requests.
func (h *Handler) JobHealthHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if h.telemetryManager == nil {
		http.Error(w, "Job telemetry not available", http.StatusServiceUnavailable)
		return
	}

	logger.Debug(ctx, "Job health check requested")

	isHealthy, details, err := h.telemetryManager.GetHealthStatus(ctx)
	if err != nil {
		logger.Error(ctx, "Failed to get job health status", logger.WithError(err))
		http.Error(w, "Failed to get job health status", http.StatusInternalServerError)
		return
	}

	statusCode := http.StatusOK
	if !isHealthy {
		statusCode = http.StatusServiceUnavailable
	}

	response := map[string]interface{}{
		"healthy": isHealthy,
		"details": details,
	}

	h.writeJSONResponse(ctx, w, statusCode, response)
}

// JobStatusHandler handles GET /jobs/status requests.
func (h *Handler) JobStatusHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if h.jobWrapper == nil {
		http.Error(w, "Job wrapper not available", http.StatusServiceUnavailable)
		return
	}

	logger.Debug(ctx, "Job status requested")

	running := h.jobWrapper.GetRunningExecutions()
	recent := h.jobWrapper.GetRecentExecutions()
	concurrency := h.jobWrapper.GetConcurrencyStats()

	response := map[string]interface{}{
		"running_executions": running,
		"recent_executions":  recent,
		"concurrency_stats":  concurrency,
		"timestamp":          ctx.Value("request_time"),
	}

	h.writeJSONResponse(ctx, w, http.StatusOK, response)
}

func (h *Handler) writeJSONResponse(
	ctx context.Context,
	w http.ResponseWriter,
	statusCode int,
	data interface{},
) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error(ctx, "Failed to encode JSON response", logger.WithError(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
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

	// Job telemetry endpoints
	if handler.telemetryManager != nil {
		mux.HandleFunc("/jobs/metrics", handler.JobMetricsHandler)
		mux.HandleFunc("/jobs/health", handler.JobHealthHandler)
	}

	if handler.jobWrapper != nil {
		mux.HandleFunc("/jobs/status", handler.JobStatusHandler)
	}
}
