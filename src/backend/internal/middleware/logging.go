package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// LoggingInterceptor logs all gRPC requests.
func LoggingInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()

		logger.Info(ctx, "gRPC request started",
			logger.WithString("method", info.FullMethod),
			logger.WithString("type", "grpc"))

		resp, err := handler(ctx, req)

		duration := time.Since(start)

		if err != nil {
			grpcStatus := status.Code(err)
			logger.Error(ctx, "gRPC request completed with error",
				logger.WithString("method", info.FullMethod),
				logger.WithString("type", "grpc"),
				logger.WithString("duration", duration.String()),
				logger.WithString("status", grpcStatus.String()),
				logger.WithError(err))
		} else {
			logger.Info(ctx, "gRPC request completed successfully",
				logger.WithString("method", info.FullMethod),
				logger.WithString("type", "grpc"),
				logger.WithString("duration", duration.String()),
				logger.WithString("status", codes.OK.String()))
		}

		return resp, err
	}
}

// LoggingHTTPMiddleware logs all HTTP requests.
func LoggingHTTPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		logger.Info(r.Context(), "HTTP request started",
			logger.WithString("method", r.Method),
			logger.WithString("path", r.URL.Path),
			logger.WithString("query", r.URL.RawQuery),
			logger.WithString("remote_addr", r.RemoteAddr),
			logger.WithString("user_agent", r.UserAgent()),
			logger.WithString("type", "http"))

		// Wrap the ResponseWriter to capture status code
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		duration := time.Since(start)

		logger.Info(r.Context(), "HTTP request completed",
			logger.WithString("method", r.Method),
			logger.WithString("path", r.URL.Path),
			logger.WithString("query", r.URL.RawQuery),
			logger.WithString("remote_addr", r.RemoteAddr),
			logger.WithString("user_agent", r.UserAgent()),
			logger.WithString("type", "http"),
			logger.WithInt("status_code", wrapped.statusCode),
			logger.WithString("duration", duration.String()))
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
