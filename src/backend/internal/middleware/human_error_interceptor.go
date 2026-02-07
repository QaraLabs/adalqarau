package middleware

import (
	"context"
	"errors"
	"net/http"

	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
	"google.golang.org/grpc"
)

// HumanErrorInterceptor создает gRPC interceptor, который перехватывает все ошибки
// и преобразует их в human_error, если они ими не являются.
func HumanErrorInterceptor() grpc.UnaryServerInterceptor {
	const op = "HumanErrorInterceptor"

	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		resp, err := handler(ctx, req)

		// Если ошибки нет, возвращаем результат как есть
		if err == nil {
			return resp, nil
		}

		// Проверяем, является ли ошибка уже human_error
		var humanErr *human_error.HumanError
		if errors.As(err, &humanErr) {
			// Если это уже human_error, возвращаем как есть
			return resp, err
		}

		// Логируем оригинальную ошибку для отладки
		logger.Error(ctx, "Non-human error caught by interceptor",
			logger.WithError(err),
			logger.WithString("operation", op),
			logger.WithString("method", info.FullMethod))

		// Преобразуем любую не-human_error в Internal error с человекочитаемым сообщением
		wrappedErr := human_error.Internal(err, "Произошла непредвиденная ошибка")
		return resp, wrappedErr
	}
}

// HumanErrorHTTPMiddleware создает HTTP middleware, который перехватывает все ошибки
// и обеспечивает возврат human_error для клиентов.
func HumanErrorHTTPMiddleware(next http.Handler) http.Handler {
	const op = "HumanErrorHTTPMiddleware"

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Создаем обертку для ResponseWriter, чтобы перехватывать ошибки
		wrapper := &humanErrorResponseWriter{
			ResponseWriter: w,
			request:        r,
			operation:      op,
		}

		// Обрабатываем запрос
		next.ServeHTTP(wrapper, r)
	})
}

// humanErrorResponseWriter оборачивает http.ResponseWriter для перехвата ошибок.
type humanErrorResponseWriter struct {
	http.ResponseWriter
	request   *http.Request
	operation string
	written   bool
}

// WriteHeader перехватывает коды ошибок и обеспечивает правильный формат ответа.
func (w *humanErrorResponseWriter) WriteHeader(statusCode int) {
	// Если статус код указывает на ошибку (4xx или 5xx), но ответ еще не записан,
	// и это не human_error response (который уже имеет правильный Content-Type),
	// то создаем стандартный human_error ответ
	if statusCode >= http.StatusBadRequest && !w.written {
		contentType := w.Header().Get("Content-Type")

		// Если Content-Type уже application/json, значит это уже обработанная human_error
		if contentType == "application/json" {
			w.ResponseWriter.WriteHeader(statusCode)
			return
		}

		// Логируем перехваченную ошибку
		logger.Error(w.request.Context(), "Non-human HTTP error intercepted",
			logger.WithString("operation", w.operation),
			logger.WithString("method", w.request.Method),
			logger.WithString("path", w.request.URL.Path),
			logger.WithInt("status_code", statusCode))

		// Создаем human_error и отправляем правильный JSON ответ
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

// Write отслеживает, что ответ был записан.
func (w *humanErrorResponseWriter) Write(data []byte) (int, error) {
	w.written = true
	return w.ResponseWriter.Write(data)
}
