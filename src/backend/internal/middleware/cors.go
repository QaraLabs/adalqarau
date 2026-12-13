package middleware

import (
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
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

type precomputedCORS struct {
	allowAllOrigins bool
	allowedOrigins  map[string]struct{}
	methodsHeader   string
	allowAllHeaders bool
	headersHeader   string
	exposedHeader   string
	allowCreds      bool
	maxAgeHeader    string
}

func compileCORSConfig(cfg *CORSConfig) precomputedCORS {
	compiled := precomputedCORS{
		allowAllOrigins: slices.Contains(cfg.AllowedOrigins, "*"),
		allowAllHeaders: slices.Contains(cfg.AllowedHeaders, "*"),
		allowCreds:      cfg.AllowCredentials,
	}
	if !compiled.allowAllOrigins && len(cfg.AllowedOrigins) > 0 {
		compiled.allowedOrigins = make(map[string]struct{}, len(cfg.AllowedOrigins))
		for _, origin := range cfg.AllowedOrigins {
			compiled.allowedOrigins[origin] = struct{}{}
		}
	}
	if len(cfg.AllowedMethods) > 0 {
		compiled.methodsHeader = strings.Join(cfg.AllowedMethods, ", ")
	}
	if !compiled.allowAllHeaders && len(cfg.AllowedHeaders) > 0 {
		compiled.headersHeader = strings.Join(cfg.AllowedHeaders, ", ")
	}
	if len(cfg.ExposedHeaders) > 0 {
		if slices.Contains(cfg.ExposedHeaders, "*") {
			compiled.exposedHeader = "*"
		} else {
			compiled.exposedHeader = strings.Join(cfg.ExposedHeaders, ", ")
		}
	}
	if cfg.MaxAge > 0 {
		compiled.maxAgeHeader = strconv.Itoa(cfg.MaxAge)
	}
	return compiled
}

// CORSMiddleware creates a CORS middleware with the specified configuration.
func CORSMiddleware(logger *slog.Logger, cfg *CORSConfig) func(http.Handler) http.Handler {
	logging.Required(logger)

	if cfg == nil {
		cfg = DefaultCORSConfig()
	}
	compiled := compileCORSConfig(cfg)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			setCORSHeaders(w, r, &compiled)

			// Handle preflight requests
			if r.Method == http.MethodOptions {
				handlePreflightRequest(logger, w, r)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// setCORSHeaders sets all CORS headers based on precomputed configuration.
func setCORSHeaders(w http.ResponseWriter, r *http.Request, cfg *precomputedCORS) {
	headers := w.Header()
	if cfg.allowAllOrigins {
		headers.Set("Access-Control-Allow-Origin", "*")
	} else if len(cfg.allowedOrigins) > 0 {
		if origin := r.Header.Get("Origin"); origin != "" {
			if _, ok := cfg.allowedOrigins[origin]; ok {
				headers.Set("Access-Control-Allow-Origin", origin)
			}
		}
	}

	if cfg.methodsHeader != "" {
		headers.Set("Access-Control-Allow-Methods", cfg.methodsHeader)
	}

	if cfg.allowAllHeaders {
		if requestedHeaders := r.Header.Get("Access-Control-Request-Headers"); requestedHeaders != "" {
			headers.Set("Access-Control-Allow-Headers", requestedHeaders)
		} else {
			headers.Set("Access-Control-Allow-Headers", "*")
		}
	} else if cfg.headersHeader != "" {
		headers.Set("Access-Control-Allow-Headers", cfg.headersHeader)
	}

	if cfg.exposedHeader != "" {
		headers.Set("Access-Control-Expose-Headers", cfg.exposedHeader)
	}

	if cfg.allowCreds {
		headers.Set("Access-Control-Allow-Credentials", "true")
	}

	if cfg.maxAgeHeader != "" {
		headers.Set("Access-Control-Max-Age", cfg.maxAgeHeader)
	}
}

// handlePreflightRequest handles CORS preflight OPTIONS requests.
func handlePreflightRequest(logger *slog.Logger, w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	logger.DebugContext(r.Context(), "CORS preflight request handled",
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
		cfg.AllowCredentials = true
	}
	return cfg
}
