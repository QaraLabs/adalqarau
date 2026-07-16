package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const _dayInSeconds = 24 * 60 * 60

// CORSConfig represents CORS configuration options.
type CORSConfig struct {
	AllowedOrigins   []string // Allowed origins, use "*" for all
	AllowedMethods   []string // Allowed HTTP methods
	AllowedHeaders   []string // Allowed headers
	ExposedHeaders   []string // Headers to expose to client
	AllowCredentials bool     // Whether to allow credentials
	MaxAge           int      // Preflight cache duration in seconds
}

// DefaultCORSConfig returns a permissive CORS configuration that allows all origins.
func DefaultCORSConfig() *CORSConfig {
	return &CORSConfig{
		AllowedOrigins: []string{"*"}, // Allow requests from any origin
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodDelete,
			http.MethodOptions,
			http.MethodHead,
			http.MethodPatch,
		},
		AllowedHeaders: []string{
			"Content-Type",
			"Authorization",
			RequestIDHeader,
			CorrelationIDHeader,
			"Connect-Protocol-Version",
			"Connect-Timeout-Ms",
			"X-Grpc-Web",
			"X-User-Agent",
		},
		ExposedHeaders: []string{
			RequestIDHeader,
			CorrelationIDHeader,
			ServerTimingHeader,
			SLOClassHeader,
			CacheStatusHeader,
			"grpc-status",
			"grpc-message",
			"grpc-status-details-bin",
		},
		AllowCredentials: false,         // Set to true if using cookies/auth
		MaxAge:           _dayInSeconds, // 24 hours in seconds
	}
}

// CORSMiddleware creates a CORS middleware with the specified configuration.
func CORSMiddleware(cfg *CORSConfig) func(http.Handler) http.Handler {
	if cfg == nil {
		cfg = DefaultCORSConfig()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			setCORSHeaders(w, r, cfg)

			// Handle preflight requests
			if r.Method == http.MethodOptions {
				handlePreflightRequest(w, r)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// setCORSHeaders sets all CORS headers based on configuration.
func setCORSHeaders(w http.ResponseWriter, r *http.Request, cfg *CORSConfig) {
	origin := r.Header.Get("Origin")
	// Set origin header
	setOriginHeader(w, origin, cfg.AllowedOrigins)

	// Set other CORS headers
	if len(cfg.AllowedMethods) > 0 {
		w.Header().Set("Access-Control-Allow-Methods", strings.Join(cfg.AllowedMethods, ", "))
	}

	setAllowedHeaders(w, r, cfg.AllowedHeaders)
	setExposedHeaders(w, cfg.ExposedHeaders)

	if cfg.AllowCredentials {
		w.Header().Set("Access-Control-Allow-Credentials", "true")
	}

	if cfg.MaxAge > 0 {
		w.Header().Set("Access-Control-Max-Age", strconv.Itoa(cfg.MaxAge))
	}
}

// setAllowedHeaders sets Access-Control-Allow-Headers with wildcard support.
func setAllowedHeaders(w http.ResponseWriter, r *http.Request, allowedHeaders []string) {
	if len(allowedHeaders) == 0 {
		return
	}

	if contains(allowedHeaders, "*") {
		// For wildcard, echo back requested headers or use wildcard
		requestedHeaders := r.Header.Get("Access-Control-Request-Headers")
		if requestedHeaders != "" {
			w.Header().Set("Access-Control-Allow-Headers", requestedHeaders)
		} else {
			w.Header().Set("Access-Control-Allow-Headers", "*")
		}
		return
	}

	w.Header().Set("Access-Control-Allow-Headers", strings.Join(allowedHeaders, ", "))
}

// setExposedHeaders sets Access-Control-Expose-Headers with wildcard support.
func setExposedHeaders(w http.ResponseWriter, exposedHeaders []string) {
	if len(exposedHeaders) == 0 {
		return
	}

	if contains(exposedHeaders, "*") {
		w.Header().Set("Access-Control-Expose-Headers", "*")
		return
	}

	w.Header().Set("Access-Control-Expose-Headers", strings.Join(exposedHeaders, ", "))
}

// setOriginHeader sets the Access-Control-Allow-Origin header.
func setOriginHeader(w http.ResponseWriter, origin string, allowedOrigins []string) {
	if len(allowedOrigins) == 0 {
		return
	}

	if contains(allowedOrigins, "*") {
		w.Header().Set("Access-Control-Allow-Origin", "*")
	} else if origin != "" && contains(allowedOrigins, origin) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
	}
}

// handlePreflightRequest handles CORS preflight OPTIONS requests.
func handlePreflightRequest(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	logger.Debug(r.Context(), "CORS preflight request handled",
		slog.String("origin", origin),
		slog.String("method", r.Header.Get("Access-Control-Request-Method")),
		slog.String("headers", r.Header.Get("Access-Control-Request-Headers")))
	w.WriteHeader(http.StatusNoContent)
}

// ProductionCORSConfig returns a production-ready CORS configuration.
// This should be used with specific allowed origins instead of "*".
func ProductionCORSConfig(allowedOrigins []string) *CORSConfig {
	cfg := DefaultCORSConfig()
	if len(allowedOrigins) > 0 {
		cfg.AllowedOrigins = allowedOrigins
	}
	cfg.AllowCredentials = true // Usually needed in production for auth
	return cfg
}

// contains checks if a string slice contains a specific string.
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// ConfigFromEnv creates CORS configuration from environment variables or config.
func ConfigFromEnv(cfg *config.Config) *CORSConfig {
	const op = "middleware.ConfigFromEnv"

	// Always use permissive CORS configuration to allow requests from any origin
	// This allows any website to call the backend without CORS errors
	corsConfig := DefaultCORSConfig()

	ctx := context.TODO()

	var isProduction bool
	if cfg != nil {
		isProduction = !cfg.IsLocal()
	}

	logger.Info(ctx, "CORS configuration loaded",
		slog.String("operation", op),
		slog.String("allowed_origins", strings.Join(corsConfig.AllowedOrigins, ",")),
		slog.Bool("allow_credentials", corsConfig.AllowCredentials),
		slog.Bool("is_production", isProduction))

	return corsConfig
}
