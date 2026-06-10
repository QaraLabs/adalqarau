package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"google.golang.org/grpc"
)

// HumanErrorInterceptor creates a gRPC interceptor that converts all errors to human_error if they aren't already.
func HumanErrorInterceptor() grpc.UnaryServerInterceptor {
	const op = "middleware.HumanErrorInterceptor"

	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		resp, err := handler(ctx, req)

		if err == nil {
			return resp, nil
		}

		var humanErr *human_error.HumanError
		if errors.As(err, &humanErr) {
			return resp, err
		}

		logger.Error(ctx, "Non-human error caught by interceptor",
			logger.WithError(err),
			slog.String("operation", op),
			slog.String("method", info.FullMethod))

		wrappedErr := human_error.Internal(err, "Произошла непредвиденная ошибка")
		return resp, wrappedErr
	}
}

// HumanErrorHTTPMiddleware creates HTTP middleware that converts all errors to human_error.
func HumanErrorHTTPMiddleware(next http.Handler) http.Handler {
	const op = "middleware.HumanErrorHTTPMiddleware"

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wrapper := &humanErrorResponseWriter{
			ResponseWriter: w,
			request:        r,
			operation:      op,
		}

		next.ServeHTTP(wrapper, r)
	})
}

type humanErrorResponseWriter struct {
	http.ResponseWriter
	request   *http.Request
	operation string
	written   bool
}

func (w *humanErrorResponseWriter) WriteHeader(statusCode int) {
	if statusCode >= http.StatusBadRequest && !w.written {
		contentType := w.Header().Get("Content-Type")

		// If Content-Type is already application/json, human_error has already formatted the response.
		if contentType == "application/json" {
			w.ResponseWriter.WriteHeader(statusCode)
			return
		}

		logger.Error(w.request.Context(), "Non-human HTTP error intercepted",
			slog.String("operation", w.operation),
			slog.String("method", w.request.Method),
			slog.String("path", w.request.URL.Path),
			slog.Int("status_code", statusCode))

		var err error
		if statusCode >= http.StatusInternalServerError {
			err = human_error.Internal(nil, "Произошла непредвиденная ошибка")
		} else {
			err = human_error.BadRequest(nil, "Произошла непредвиденная ошибка")
		}

		human_error.SetHTTPError(w.ResponseWriter, err)
		w.written = true
		return
	}

	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *humanErrorResponseWriter) Write(data []byte) (int, error) {
	w.written = true
	return w.ResponseWriter.Write(data)
}
