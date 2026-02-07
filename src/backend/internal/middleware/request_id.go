package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	RequestIDHeader     = "X-Request-ID"
	CorrelationIDHeader = "X-Correlation-ID"
	idLength            = 8 // bytes, produces 16 character hex string
)

type contextKey string

const (
	requestIDKey     contextKey = "request_id"
	correlationIDKey contextKey = "correlation_id"
)

// generateID generates a random ID.
func generateID() string {
	bytes := make([]byte, idLength)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback to timestamp-based ID if random generation fails
		return "fallback-id"
	}
	return hex.EncodeToString(bytes)
}

// RequestIDHTTPMiddleware adds request ID and correlation ID to HTTP requests.
func RequestIDHTTPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Get or generate request ID
		requestID := r.Header.Get(RequestIDHeader)
		if requestID == "" {
			requestID = generateID()
		}

		// Get or generate correlation ID
		correlationID := r.Header.Get(CorrelationIDHeader)
		if correlationID == "" {
			correlationID = generateID()
		}

		// Add IDs to context
		ctx = context.WithValue(ctx, requestIDKey, requestID)
		ctx = context.WithValue(ctx, correlationIDKey, correlationID)

		// Set response headers
		w.Header().Set(RequestIDHeader, requestID)
		w.Header().Set(CorrelationIDHeader, correlationID)

		// Log the request ID assignment
		logger.Debug(ctx, "Request IDs assigned",
			logger.WithString("request_id", requestID),
			logger.WithString("correlation_id", correlationID))

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequestIDGRPCInterceptor adds request ID and correlation ID to gRPC requests.
func RequestIDGRPCInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		// Extract metadata from context
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			md = metadata.New(nil)
		}

		// Get or generate request ID
		requestID := getFirstMetadataValue(md, RequestIDHeader)
		if requestID == "" {
			requestID = generateID()
		}

		// Get or generate correlation ID
		correlationID := getFirstMetadataValue(md, CorrelationIDHeader)
		if correlationID == "" {
			correlationID = generateID()
		}

		// Add IDs to context
		ctx = context.WithValue(ctx, requestIDKey, requestID)
		ctx = context.WithValue(ctx, correlationIDKey, correlationID)

		// Set outgoing metadata
		outgoingMD := metadata.Pairs(
			RequestIDHeader, requestID,
			CorrelationIDHeader, correlationID,
		)
		ctx = metadata.NewOutgoingContext(ctx, outgoingMD)

		// Log the request ID assignment
		logger.Debug(ctx, "Request IDs assigned",
			logger.WithString("request_id", requestID),
			logger.WithString("correlation_id", correlationID),
			logger.WithString("grpc_method", info.FullMethod))

		return handler(ctx, req)
	}
}

// getFirstMetadataValue gets the first value for a metadata key.
func getFirstMetadataValue(md metadata.MD, key string) string {
	values := md.Get(key)
	if len(values) > 0 {
		return values[0]
	}
	return ""
}

// GetRequestID extracts the request ID from context.
func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey).(string); ok {
		return id
	}
	return ""
}

// GetCorrelationID extracts the correlation ID from context.
func GetCorrelationID(ctx context.Context) string {
	if id, ok := ctx.Value(correlationIDKey).(string); ok {
		return id
	}
	return ""
}

// WithRequestID adds a request ID to the context.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

// WithCorrelationID adds a correlation ID to the context.
func WithCorrelationID(ctx context.Context, correlationID string) context.Context {
	return context.WithValue(ctx, correlationIDKey, correlationID)
}
