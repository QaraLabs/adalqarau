package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// LoggingInterceptor logs all gRPC requests.
func LoggingInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()

		log.Info().
			Str("method", info.FullMethod).
			Str("type", "grpc").
			Msg("gRPC request started")

		resp, err := handler(ctx, req)

		duration := time.Since(start)

		if err != nil {
			grpcStatus := status.Code(err)
			log.Error().
				Str("method", info.FullMethod).
				Str("type", "grpc").
				Dur("duration", duration).
				Str("status", grpcStatus.String()).
				Err(err).
				Msg("gRPC request completed with error")
		} else {
			log.Info().
				Str("method", info.FullMethod).
				Str("type", "grpc").
				Dur("duration", duration).
				Str("status", codes.OK.String()).
				Msg("gRPC request completed successfully")
		}

		return resp, err
	}
}

// LoggingHTTPMiddleware logs all HTTP requests.
func LoggingHTTPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		log.Info().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Str("query", r.URL.RawQuery).
			Str("remote_addr", r.RemoteAddr).
			Str("user_agent", r.UserAgent()).
			Str("type", "http").
			Msg("HTTP request started")

		// Wrap the ResponseWriter to capture status code
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		duration := time.Since(start)

		log.Info().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Str("query", r.URL.RawQuery).
			Str("remote_addr", r.RemoteAddr).
			Str("user_agent", r.UserAgent()).
			Str("type", "http").
			Int("status_code", wrapped.statusCode).
			Dur("duration", duration).
			Msg("HTTP request completed")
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
