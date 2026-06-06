package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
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
func RequestIDHTTPMiddleware(next http.Handler) http.Handler {
	const op = "middleware.RequestIDHTTPMiddleware"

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

		logger.Debug(ctx, "Request IDs assigned",
			slog.String("operation", op),
			slog.String("request_id", requestID),
			slog.String("correlation_id", correlationID))

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequestIDGRPCInterceptor adds request ID and correlation ID to gRPC requests.
func RequestIDGRPCInterceptor() grpc.UnaryServerInterceptor {
	const op = "middleware.RequestIDGRPCInterceptor"

	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			md = metadata.New(nil)
		}

		requestID := getFirstMetadataValue(md, RequestIDHeader)
		if requestID == "" {
			requestID = generateID()
		}

		correlationID := getFirstMetadataValue(md, CorrelationIDHeader)
		if correlationID == "" {
			correlationID = generateID()
		}

		ctx = context.WithValue(ctx, requestIDKey, requestID)
		ctx = context.WithValue(ctx, correlationIDKey, correlationID)

		outgoingMD := metadata.Pairs(
			RequestIDHeader, requestID,
			CorrelationIDHeader, correlationID,
		)
		ctx = metadata.NewOutgoingContext(ctx, outgoingMD)

		logger.Debug(ctx, "Request IDs assigned",
			slog.String("operation", op),
			slog.String("request_id", requestID),
			slog.String("correlation_id", correlationID),
			slog.String("grpc_method", info.FullMethod))

		return handler(ctx, req)
	}
}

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
