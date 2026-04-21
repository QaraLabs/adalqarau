package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/formatters"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/error_notification"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	httpErrorThreshold       = 400
	responseBodyCaptureDelay = 100 * time.Millisecond
	unknownUserText          = "Неизвестно"
)

// TelegramNotifier interface for sending error notifications.
type TelegramNotifier interface {
	SendNotificationToAdminChat(ctx context.Context, message string) error
}

// errorNotificationManager manages the error notification system.
type errorNotificationManager struct {
	limiter *error_notification.ErrorLimiter
	config  config.ConfigTelegramErrorNotifications
	enabled bool
}

// newErrorNotificationManager creates a new error notification manager.
func newErrorNotificationManager(
	cfg config.ConfigTelegramErrorNotifications,
) (*errorNotificationManager, error) {
	if !cfg.Enabled {
		return &errorNotificationManager{enabled: false}, nil
	}

	rateLimitWindow, err := time.ParseDuration(cfg.RateLimitWindow)
	if err != nil {
		return nil, fmt.Errorf("invalid rate_limit_window: %w", err)
	}

	deduplicationWindow, err := time.ParseDuration(cfg.DeduplicationWindow)
	if err != nil {
		return nil, fmt.Errorf("invalid deduplication_window: %w", err)
	}

	limiter := error_notification.NewErrorLimiter(
		rateLimitWindow,
		cfg.MaxErrorsPerWindow,
		deduplicationWindow,
		cfg.MaxErrorBodySize,
	)

	return &errorNotificationManager{
		limiter: limiter,
		config:  cfg,
		enabled: true,
	}, nil
}

// shouldSendNotification checks if the notification should be sent and returns the processed message.
func (m *errorNotificationManager) shouldSendNotification(errorMessage string) (bool, string) {
	if !m.enabled {
		return false, errorMessage
	}

	return m.limiter.ShouldSendNotification(errorMessage)
}

// ErrorNotificationInterceptor creates a gRPC interceptor that sends Internal errors to Telegram.
func ErrorNotificationInterceptor(
	telegramSvc TelegramNotifier,
	cfg config.ConfigTelegramErrorNotifications,
) grpc.UnaryServerInterceptor {
	const op = "ErrorNotificationInterceptor"

	notificationManager, managerErr := newErrorNotificationManager(cfg)
	if managerErr != nil {
		logger.Error(context.Background(), "Failed to initialize error notification manager",
			logger.WithError(managerErr),
			logger.WithString("operation", op))
		notificationManager = &errorNotificationManager{enabled: false}
	}

	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		resp, err := handler(ctx, req)
		if err != nil {
			logger.Error(ctx, "gRPC error occurred",
				logger.WithError(err),
				logger.WithString("operation", op),
				logger.WithString("method", info.FullMethod))

			if shouldNotifyTelegram(err) {
				go sendErrorNotification(
					ctx,
					info.FullMethod,
					err,
					op,
					telegramSvc,
					notificationManager,
				)
			}
		}

		return resp, err
	}
}

// ErrorNotificationHTTPMiddleware creates HTTP middleware that sends Internal errors to Telegram.
func ErrorNotificationHTTPMiddleware(
	next http.Handler,
	telegramSvc TelegramNotifier,
	cfg config.ConfigTelegramErrorNotifications,
) http.Handler {
	const op = "ErrorNotificationHTTPMiddleware"

	notificationManager, managerErr := newErrorNotificationManager(cfg)
	if managerErr != nil {
		logger.Error(context.Background(), "Failed to initialize HTTP error notification manager",
			logger.WithError(managerErr),
			logger.WithString("operation", op))
		notificationManager = &errorNotificationManager{enabled: false}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wrapped := &errorCapturingWriter{
			ResponseWriter:      w,
			telegramSvc:         telegramSvc,
			request:             r,
			operation:           op,
			notificationManager: notificationManager,
		}

		next.ServeHTTP(wrapped, r)

		// Log if an error status was captured
		if wrapped.statusCode >= httpErrorThreshold {
			logger.Error(r.Context(), "HTTP error occurred",
				logger.WithString("operation", op),
				logger.WithString("method", r.Method),
				logger.WithString("path", r.URL.Path),
				logger.WithInt("status_code", wrapped.statusCode))
		}
	})
}

type errorCapturingWriter struct {
	http.ResponseWriter
	telegramSvc         TelegramNotifier
	request             *http.Request
	operation           string
	notificationManager *errorNotificationManager
	errorSent           bool
	statusCode          int
	errorBody           []byte
}

func (w *errorCapturingWriter) Write(data []byte) (int, error) {
	if w.statusCode >= 500 && w.statusCode < 600 {
		w.errorBody = append(w.errorBody, data...)
	}
	return w.ResponseWriter.Write(data)
}

func (w *errorCapturingWriter) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)

	if w.shouldSendNotification(statusCode) {
		w.errorSent = true
		go w.sendErrorNotification(statusCode)
	}
}

// shouldSendNotification checks if we should send a notification for this status code.
func (w *errorCapturingWriter) shouldSendNotification(statusCode int) bool {
	return statusCode >= http.StatusInternalServerError && !w.errorSent
}

// sendErrorNotification sends the error notification to Telegram.
func (w *errorCapturingWriter) sendErrorNotification(statusCode int) {
	notifyCtx := context.WithoutCancel(w.request.Context())

	// Wait briefly to let Write() capture the response body before reading it.
	time.Sleep(responseBodyCaptureDelay)

	errorMsg := w.extractErrorMessage()

	if isHTTPContextCanceledError(errorMsg) {
		logger.Debug(
			notifyCtx,
			"HTTP 5xx error notification suppressed due to context cancellation",
			logger.WithString("operation", w.operation),
			logger.WithString("path", w.request.URL.Path),
		)
		return
	}

	rawMessage := formatHTTPErrorMessage(w.request, statusCode, errorMsg)

	shouldSend, processedMessage := w.notificationManager.shouldSendNotification(rawMessage)

	if shouldSend {
		if err := w.telegramSvc.SendNotificationToAdminChat(notifyCtx, processedMessage); err != nil {
			logger.Error(notifyCtx, "Failed to send HTTP error notification to Telegram",
				logger.WithError(err),
				logger.WithString("operation", w.operation),
				logger.WithString("path", w.request.URL.Path))
		} else {
			logger.Info(notifyCtx, "HTTP 5xx error notification sent to Telegram",
				logger.WithString("operation", w.operation),
				logger.WithString("path", w.request.URL.Path))
		}
	} else {
		logger.Debug(notifyCtx, "HTTP 5xx error notification suppressed due to rate limiting or deduplication",
			logger.WithString("operation", w.operation),
			logger.WithString("path", w.request.URL.Path))
	}
}

func (w *errorCapturingWriter) extractErrorMessage() string {
	if len(w.errorBody) == 0 {
		return ""
	}

	return string(w.errorBody)
}

// shouldNotifyTelegram checks if the error should trigger a Telegram notification.
// Returns true for 5xx-equivalent errors (server errors).
func shouldNotifyTelegram(err error) bool {
	if isGRPCContextCanceledError(err) {
		return false
	}

	var humanErr *human_error.HumanError
	if errors.As(err, &humanErr) {
		code := humanErr.GRPCStatus().Code()
		return is5xxEquivalentGRPCCode(code)
	}

	if st, ok := status.FromError(err); ok {
		return is5xxEquivalentGRPCCode(st.Code())
	}

	return false
}

// isGRPCContextCanceledError checks if the error is related to context cancellation.
func isGRPCContextCanceledError(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	errMsg := strings.ToLower(err.Error())
	contextCanceledPatterns := []string{
		"closed pool",
		"context canceled",
		"context deadline exceeded",
		"connection reset by peer",
		"broken pipe",
		"use of closed network connection",
	}

	for _, pattern := range contextCanceledPatterns {
		if strings.Contains(errMsg, pattern) {
			return true
		}
	}

	return false
}

// isHTTPContextCanceledError checks if the error message indicates context cancellation.
func isHTTPContextCanceledError(errorMsg string) bool {
	if errorMsg == "" {
		return false
	}

	errMsgLower := strings.ToLower(errorMsg)
	contextCanceledPatterns := []string{
		"closed pool",
		"context canceled",
		"context deadline exceeded",
		"connection reset by peer",
		"broken pipe",
		"use of closed network connection",
	}

	for _, pattern := range contextCanceledPatterns {
		if strings.Contains(errMsgLower, pattern) {
			return true
		}
	}

	return false
}

// is5xxEquivalentGRPCCode checks if a gRPC code represents a server error (5xx equivalent).
func is5xxEquivalentGRPCCode(code codes.Code) bool {
	switch code {
	case codes.Internal,
		codes.Unimplemented,
		codes.Unavailable,
		codes.DataLoss:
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

func getAstanaTime() string {
	return formatters.FormatTimeInKazakhstanTZ(time.Now())
}

// extractUsername extracts username from context or token headers if available.
func extractUsername(ctx context.Context) string {
	if ctx == nil {
		return unknownUserText
	}

	contextInfo, err := context_info.GetContextInfo(ctx)
	if err == nil && contextInfo.Username != "" {
		return contextInfo.Username
	}

	// Fall back to extracting from the JWT in metadata (covers failed-auth requests).
	md, ok := metadata.FromIncomingContext(ctx)
	if ok {
		authHeaders := md.Get("authorization")
		if len(authHeaders) > 0 {
			token := strings.TrimPrefix(authHeaders[0], "Bearer ")
			if username := extractUsernameFromToken(token); username != "" {
				return username
			}
		}
	}

	return unknownUserText
}

// extractUsernameFromToken tries to extract username from JWT token even if expired.
func extractUsernameFromToken(tokenString string) string {
	if tokenString == "" {
		return ""
	}

	// Skip validation intentionally — we only need claims for logging.
	token, _ := jwt.Parse(tokenString, func(_ *jwt.Token) (any, error) {
		return []byte("dummy"), nil
	})

	if token != nil {
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			if username, exists := claims["username"].(string); exists && username != "" {
				return username
			}
		}
	}

	return ""
}

// extractHTTPUsername extracts username from HTTP request context or Authorization header.
func extractHTTPUsername(r *http.Request) string {
	if r == nil {
		return unknownUserText
	}

	contextInfo, err := context_info.GetContextInfo(r.Context())
	if err == nil && contextInfo.Username != "" {
		return contextInfo.Username
	}

	// Fall back to extracting from the JWT in the Authorization header.
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if username := extractUsernameFromToken(token); username != "" {
			return username
		}
	}

	return unknownUserText
}

// extractRealIP extracts the real client IP from request headers.
func extractRealIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// Take the first IP in the chain (closest client).
		if ips := strings.Split(xff, ","); len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	return r.RemoteAddr
}

func formatGRPCErrorMessage(ctx context.Context, method string, err error) string {
	var sb strings.Builder

	sb.WriteString("🚨 *ОШИБКА СЕРВЕРА 5XX*\n")
	sb.WriteString("━━━━━━━━━━━━━━━━━━━━━\n\n")
	sb.WriteString("📊 **Детали запроса:**\n")
	sb.WriteString("• **Протокол:** gRPC\n")
	sb.WriteString(fmt.Sprintf("• **Метод:** `%s`\n", method))
	sb.WriteString("• **Код статуса:** 5XX (Внутренняя ошибка)\n")

	sb.WriteString(fmt.Sprintf("\n👤 **Пользователь:** %s\n", extractUsername(ctx)))
	sb.WriteString(fmt.Sprintf("🕒 **Время (Астана):** %s\n\n", getAstanaTime()))

	sb.WriteString("💥 **Сообщение об ошибке:**\n")
	sb.WriteString(fmt.Sprintf("```\n%s\n```", err.Error()))

	return sb.String()
}

func formatHTTPErrorMessage(r *http.Request, statusCode int, errorMsg string) string {
	var sb strings.Builder

	sb.WriteString("🚨 *ОШИБКА СЕРВЕРА 5XX*\n")
	sb.WriteString("━━━━━━━━━━━━━━━━━━━━━\n\n")

	sb.WriteString("📊 **Детали запроса:**\n")
	sb.WriteString(fmt.Sprintf("• **Метод:** %s\n", r.Method))
	sb.WriteString(fmt.Sprintf("• **Путь:** `%s`\n", r.URL.Path))
	if r.URL.RawQuery != "" {
		sb.WriteString(fmt.Sprintf("• **Параметры:** `%s`\n", r.URL.RawQuery))
	}
	sb.WriteString(fmt.Sprintf("• **Код статуса:** %d\n", statusCode))

	sb.WriteString("\n🌐 **Информация о клиенте:**\n")
	sb.WriteString(fmt.Sprintf("• **User Agent:** `%s`\n", r.UserAgent()))
	sb.WriteString(fmt.Sprintf("• **IP адрес:** %s\n", extractRealIP(r)))

	sb.WriteString(fmt.Sprintf("\n👤 **Пользователь:** %s\n", extractHTTPUsername(r)))
	sb.WriteString(fmt.Sprintf("🕒 **Время (Астана):** %s\n", getAstanaTime()))

	if errorMsg != "" {
		sb.WriteString(fmt.Sprintf("\n💥 **Сообщение об ошибке:**\n```\n%s\n```", errorMsg))
	}

	return sb.String()
}

// sendErrorNotification sends error notification to Telegram in a separate goroutine.
func sendErrorNotification(
	ctx context.Context,
	method string,
	err error,
	operation string,
	telegramSvc TelegramNotifier,
	notificationManager *errorNotificationManager,
) {
	notifyCtx := context.WithoutCancel(ctx)

	rawMessage := formatGRPCErrorMessage(ctx, method, err)
	shouldSend, processedMessage := notificationManager.shouldSendNotification(rawMessage)

	if shouldSend {
		if notifyErr := telegramSvc.SendNotificationToAdminChat(notifyCtx, processedMessage); notifyErr != nil {
			logger.Error(notifyCtx, "Failed to send error notification to Telegram",
				logger.WithError(notifyErr),
				logger.WithString("operation", operation),
				logger.WithString("method", method))
		} else {
			logger.Info(notifyCtx, "5xx error notification sent to Telegram",
				logger.WithString("operation", operation),
				logger.WithString("method", method))
		}
	} else {
		logger.Debug(notifyCtx, "5xx error notification suppressed due to rate limiting or deduplication",
			logger.WithString("operation", operation),
			logger.WithString("method", method))
	}
}
