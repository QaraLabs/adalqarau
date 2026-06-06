package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// LoggingInterceptor logs all gRPC requests.
func LoggingInterceptor() grpc.UnaryServerInterceptor {
	const op = "middleware.LoggingInterceptor"

	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()

		logger.Info(ctx, "gRPC request started",
			slog.String("operation", op),
			slog.String("method", info.FullMethod),
			slog.String("type", "grpc"))

		resp, err := handler(ctx, req)

		duration := time.Since(start)

		if err != nil {
			grpcStatus := status.Code(err)
			logger.Error(ctx, "gRPC request completed with error",
				slog.String("operation", op),
				slog.String("method", info.FullMethod),
				slog.String("type", "grpc"),
				slog.String("duration", duration.String()),
				slog.String("status", grpcStatus.String()),
				logger.WithError(err))
		} else {
			logger.Info(ctx, "gRPC request completed successfully",
				slog.String("operation", op),
				slog.String("method", info.FullMethod),
				slog.String("type", "grpc"),
				slog.String("duration", duration.String()),
				slog.String("status", codes.OK.String()))
		}

		return resp, err
	}
}

// LoggingHTTPMiddleware logs all HTTP requests.
func LoggingHTTPMiddleware(next http.Handler) http.Handler {
	const op = "middleware.LoggingHTTPMiddleware"

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		logger.Info(r.Context(), "HTTP request started",
			slog.String("operation", op),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.String("query", r.URL.RawQuery),
			slog.String("remote_addr", r.RemoteAddr),
			slog.String("user_agent", r.UserAgent()),
			slog.String("type", "http"))

		// Wrap the ResponseWriter to capture status code
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		duration := time.Since(start)

		logger.Info(r.Context(), "HTTP request completed",
			slog.String("operation", op),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.String("query", r.URL.RawQuery),
			slog.String("remote_addr", r.RemoteAddr),
			slog.String("user_agent", r.UserAgent()),
			slog.String("type", "http"),
			slog.Int("status_code", wrapped.statusCode),
			slog.String("duration", duration.String()))
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
