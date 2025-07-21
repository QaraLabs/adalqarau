package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	telegramNotificationTimeout = 10 * time.Second
	httpErrorThreshold          = 400
)

// TelegramNotifier interface for sending error notifications.
type TelegramNotifier interface {
	SendNotificationToAdminChat(ctx context.Context, message string) error
}

// ErrorNotificationInterceptor creates a gRPC interceptor that sends Internal errors to Telegram.
func ErrorNotificationInterceptor(telegramSvc TelegramNotifier) grpc.UnaryServerInterceptor {
	const op = "ErrorNotificationInterceptor"

	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		resp, err := handler(ctx, req)

		// Log all errors
		if err != nil {
			log.Error().
				Err(err).
				Str("operation", op).
				Str("method", info.FullMethod).
				Msg("gRPC error occurred")

			// Check if error is 5xx and send notification
			if shouldNotifyTelegram(err) {
				go func() {
					// Use background context to avoid cancellation
					notifyCtx, cancel := context.WithTimeout(
						context.Background(),
						telegramNotificationTimeout,
					)
					defer cancel()

					message := formatErrorMessage("gRPC", info.FullMethod, err)
					if notifyErr := telegramSvc.SendNotificationToAdminChat(notifyCtx, message); notifyErr != nil {
						log.Error().
							Err(notifyErr).
							Str("operation", op).
							Str("method", info.FullMethod).
							Msg("Failed to send error notification to Telegram")
					} else {
						log.Info().
							Str("operation", op).
							Str("method", info.FullMethod).
							Msg("5xx error notification sent to Telegram")
					}
				}()
			}
		}

		return resp, err
	}
}

// ErrorNotificationHTTPMiddleware creates HTTP middleware that sends Internal errors to Telegram.
func ErrorNotificationHTTPMiddleware(next http.Handler, telegramSvc TelegramNotifier) http.Handler {
	const op = "ErrorNotificationHTTPMiddleware"

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Wrap the ResponseWriter to capture errors
		wrapped := &errorCapturingWriter{
			ResponseWriter: w,
			telegramSvc:    telegramSvc,
			request:        r,
			operation:      op,
		}

		next.ServeHTTP(wrapped, r)

		// Log if an error status was captured
		if wrapped.statusCode >= httpErrorThreshold {
			log.Error().
				Str("operation", op).
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Int("status_code", wrapped.statusCode).
				Msg("HTTP error occurred")
		}
	})
}

type errorCapturingWriter struct {
	http.ResponseWriter
	telegramSvc TelegramNotifier
	request     *http.Request
	operation   string
	errorSent   bool
	statusCode  int
}

func (w *errorCapturingWriter) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)

	// Check if this is a 5xx Server Error
	if statusCode >= 500 && statusCode < 600 && !w.errorSent {
		w.errorSent = true
		go func() {
			// Use background context to avoid cancellation
			notifyCtx, cancel := context.WithTimeout(
				context.Background(),
				telegramNotificationTimeout,
			)
			defer cancel()

			message := formatHTTPErrorMessage(w.request, statusCode)
			if err := w.telegramSvc.SendNotificationToAdminChat(notifyCtx, message); err != nil {
				log.Error().
					Err(err).
					Str("operation", w.operation).
					Str("path", w.request.URL.Path).
					Msg("Failed to send HTTP error notification to Telegram")
			} else {
				log.Info().
					Str("operation", w.operation).
					Str("path", w.request.URL.Path).
					Msg("HTTP 5xx error notification sent to Telegram")
			}
		}()
	}
}

// shouldNotifyTelegram checks if the error should trigger a Telegram notification.
// Returns true for 5xx-equivalent errors (server errors).
func shouldNotifyTelegram(err error) bool {
	// Check if it's a human_error with 5xx-equivalent status
	var humanErr *human_error.HumanError
	if errors.As(err, &humanErr) {
		code := humanErr.GRPCStatus().Code()
		return is5xxEquivalentGRPCCode(code)
	}

	// Check if it's a gRPC 5xx-equivalent error
	if st, ok := status.FromError(err); ok {
		return is5xxEquivalentGRPCCode(st.Code())
	}

	return false
}

// is5xxEquivalentGRPCCode checks if a gRPC code represents a server error (5xx equivalent).
func is5xxEquivalentGRPCCode(code codes.Code) bool {
	switch code {
	case codes.Internal, // 500 Internal Server Error
		codes.Unimplemented, // 501 Not Implemented
		codes.Unavailable,   // 503 Service Unavailable
		codes.DataLoss:      // 500 Internal Server Error (data corruption)
		return true
	case codes.OK,
		codes.Canceled,
		codes.Unknown,
		codes.InvalidArgument,
		codes.DeadlineExceeded,
		codes.NotFound,
		codes.AlreadyExists,
		codes.PermissionDenied,
		codes.ResourceExhausted,
		codes.FailedPrecondition,
		codes.Aborted,
		codes.OutOfRange,
		codes.Unauthenticated:
		return false
	default:
		return false
	}
}

// formatErrorMessage creates a formatted message for Telegram notification.
func formatErrorMessage(protocol, method string, err error) string {
	var sb strings.Builder

	sb.WriteString("🚨 *5XX ERROR DETECTED*\n\n")
	sb.WriteString(fmt.Sprintf("**Protocol:** %s\n", protocol))
	sb.WriteString(fmt.Sprintf("**Method:** `%s`\n", method))
	sb.WriteString(fmt.Sprintf("**Time:** %s\n", time.Now().Format("2006-01-02 15:04:05 MST")))
	sb.WriteString(fmt.Sprintf("**Error:** ```\n%s\n```", err.Error()))

	return sb.String()
}

// formatHTTPErrorMessage creates a formatted message for HTTP errors.
func formatHTTPErrorMessage(r *http.Request, statusCode int) string {
	var sb strings.Builder

	sb.WriteString("🚨 *HTTP 5XX ERROR*\n\n")
	sb.WriteString(fmt.Sprintf("**Method:** %s\n", r.Method))
	sb.WriteString(fmt.Sprintf("**Path:** `%s`\n", r.URL.Path))
	if r.URL.RawQuery != "" {
		sb.WriteString(fmt.Sprintf("**Query:** `%s`\n", r.URL.RawQuery))
	}
	sb.WriteString(fmt.Sprintf("**Status Code:** %d\n", statusCode))
	sb.WriteString(fmt.Sprintf("**User Agent:** %s\n", r.UserAgent()))
	sb.WriteString(fmt.Sprintf("**Remote IP:** %s\n", r.RemoteAddr))
	sb.WriteString(fmt.Sprintf("**Time:** %s", time.Now().Format("2006-01-02 15:04:05 MST")))

	return sb.String()
}
