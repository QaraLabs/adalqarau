package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
)

const (
	RequestIDHeader     = "X-Request-ID"
	CorrelationIDHeader = "X-Correlation-ID"
	idLength            = 8 // bytes, produces 16 character hex string
)

type requestIDContextKey struct{}
type correlationIDContextKey struct{}

var (
	requestIDKey     = requestIDContextKey{}
	correlationIDKey = correlationIDContextKey{}
)

func generateID() string {
	bytes := make([]byte, idLength)
	if _, err := rand.Read(bytes); err != nil {
		return "fallback-id"
	}
	return hex.EncodeToString(bytes)
}

// RequestIDHTTPMiddleware adds request ID and correlation ID to HTTP requests.
func RequestIDHTTPMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	const op = "middleware.RequestIDHTTPMiddleware"

	logging.Required(logger)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		requestID := r.Header.Get(RequestIDHeader)
		if requestID == "" {
			requestID = generateID()
		}

		correlationID := r.Header.Get(CorrelationIDHeader)
		if correlationID == "" {
			correlationID = generateID()
		}

		ctx = context.WithValue(ctx, requestIDKey, requestID)
		ctx = context.WithValue(ctx, correlationIDKey, correlationID)

		w.Header().Set(RequestIDHeader, requestID)
		w.Header().Set(CorrelationIDHeader, correlationID)

		logger.DebugContext(ctx, "Request IDs assigned",
			slog.String("operation", op),
			slog.String("request_id", requestID),
			slog.String("correlation_id", correlationID))

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
