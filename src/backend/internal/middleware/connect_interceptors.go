package middleware

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/golang-jwt/jwt/v5"

	"github.com/DACA-Project/daca/src/backend/config"
	"github.com/DACA-Project/daca/src/backend/internal/model/auth"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"
	"github.com/DACA-Project/daca/src/backend/internal/tools/formatters"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
)

// ValidateTokenFunc is the function signature for token validation.
type ValidateTokenFunc func(ctx context.Context, token string) (bool, auth.User, int64, error)

// RequestIDConnectInterceptor adds request ID and correlation ID to Connect requests.
func RequestIDConnectInterceptor() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			// Get or generate request ID
			requestID := req.Header().Get(RequestIDHeader)
			if requestID == "" {
				requestID = generateID()
			}

			// Get or generate correlation ID
			correlationID := req.Header().Get(CorrelationIDHeader)
			if correlationID == "" {
				correlationID = generateID()
			}

			// Add IDs to context
			ctx = context.WithValue(ctx, requestIDKey, requestID)
			ctx = context.WithValue(ctx, correlationIDKey, correlationID)

			// Log the request ID assignment
			logger.Debug(ctx, "Request IDs assigned",
				logger.WithString("request_id", requestID),
				logger.WithString("correlation_id", correlationID),
				logger.WithString("procedure", req.Spec().Procedure))

			resp, err := next(ctx, req)

			// Set response headers if response exists and no error occurred
			// Note: on error, the handler returns a typed nil wrapped in AnyResponse interface,
			// which passes the nil check but panics on Header() call.
			if resp != nil && err == nil {
				resp.Header().Set(RequestIDHeader, requestID)
				resp.Header().Set(CorrelationIDHeader, correlationID)
			}

			return resp, err
		}
	}
}

// AuthConnectInterceptor validates JWT tokens for Connect requests.
func AuthConnectInterceptor(validateToken ValidateTokenFunc) connect.UnaryInterceptorFunc {
	const op = "AuthConnectInterceptor"

	publicProcedures := map[string]bool{
		"/auth.v1.AuthService/Login":         true,
		"/auth.v1.AuthService/RefreshToken":  true,
		"/auth.v1.AuthService/ValidateToken": true,
		"/auth.v1.AuthService/Register":      false,
	}

	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			procedure := req.Spec().Procedure

			// Check if procedure is public
			if publicProcedures[procedure] {
				return next(ctx, req)
			}

			authHeader := req.Header().Get("Authorization")
			if authHeader == "" {
				return nil, human_error.Unauthorized(
					fmt.Errorf("%s: missing authorization header", op),
					"Отсутствует токен авторизации",
				)
			}

			if !strings.HasPrefix(authHeader, "Bearer ") {
				return nil, human_error.Unauthorized(
					fmt.Errorf("%s: invalid authorization format", op),
					"Неверный формат авторизации",
				)
			}

			token := strings.TrimPrefix(authHeader, "Bearer ")

			valid, user, _, err := validateToken(ctx, token)
			if err != nil || !valid || user.Username == "" {
				return nil, human_error.Unauthorized(
					fmt.Errorf("%s: %w", op, err),
					"Неверный или истекший токен",
				)
			}

			// Add user info to the context
			ctx = context.WithValue(ctx, context_info.UserIDContextKey, user.ID)
			ctx = context.WithValue(ctx, context_info.UsernameContextKey, user.Username)
			ctx = context.WithValue(ctx, context_info.RegionsContextKey, user.Regions)
			ctx = context.WithValue(ctx, context_info.NameContextKey, user.Name)
			ctx = context.WithValue(ctx, context_info.RolesContextKey, user.Roles)

			return next(ctx, req)
		}
	}
}

// LoggingConnectInterceptor logs all Connect requests.
func LoggingConnectInterceptor() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			start := time.Now()

			logger.Info(ctx, "Connect request started",
				logger.WithString("procedure", req.Spec().Procedure),
				logger.WithString("type", "connect"))

			resp, err := next(ctx, req)

			duration := time.Since(start)

			if err != nil {
				var connectErr *connect.Error
				codeStr := "unknown"
				if errors.As(err, &connectErr) {
					codeStr = connectErr.Code().String()
				}
				logger.Error(ctx, "Connect request completed with error",
					logger.WithString("procedure", req.Spec().Procedure),
					logger.WithString("type", "connect"),
					logger.WithString("duration", duration.String()),
					logger.WithString("status", codeStr),
					logger.WithError(err))
			} else {
				logger.Info(ctx, "Connect request completed successfully",
					logger.WithString("procedure", req.Spec().Procedure),
					logger.WithString("type", "connect"),
					logger.WithString("duration", duration.String()),
					logger.WithString("status", "ok"))
			}

			return resp, err
		}
	}
}

// HumanErrorConnectInterceptor converts errors to human_error if they aren't already.
func HumanErrorConnectInterceptor() connect.UnaryInterceptorFunc {
	const op = "HumanErrorConnectInterceptor"

	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			resp, err := next(ctx, req)

			// If no error, return as is
			if err == nil {
				return resp, nil
			}

			// Check if it's already a human_error
			var humanErr *human_error.HumanError
			if errors.As(err, &humanErr) {
				return resp, connect.NewError(
					humanErr.ConnectCode(),
					errors.New(humanErr.Description()),
				)
			}

			// Check if it's a context canceled error (client disconnected)
			// This should not be treated as a server error
			if errors.Is(err, context.Canceled) {
				return resp, human_error.Cancelled(err, "Запрос отменён")
			}

			// Log the original error for debugging
			logger.Error(ctx, "Non-human error caught by interceptor",
				logger.WithError(err),
				logger.WithString("operation", op),
				logger.WithString("procedure", req.Spec().Procedure))

			// Convert to Internal error with human-readable message
			wrappedErr := human_error.Internal(err, "Произошла непредвиденная ошибка")
			return resp, wrappedErr
		}
	}
}

// ErrorNotificationConnectInterceptor sends Internal errors to Telegram.
func ErrorNotificationConnectInterceptor(
	telegramSvc TelegramNotifier,
	cfg config.ConfigTelegramErrorNotifications,
) connect.UnaryInterceptorFunc {
	const op = "ErrorNotificationConnectInterceptor"

	// Initialize notification manager
	notificationManager, managerErr := newErrorNotificationManager(cfg)
	if managerErr != nil {
		// Log error but continue without notifications
		logger.Error(context.Background(), "Failed to initialize error notification manager",
			logger.WithError(managerErr),
			logger.WithString("operation", op))
		notificationManager = &errorNotificationManager{enabled: false}
	}

	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			resp, err := next(ctx, req)

			// Log all errors
			if err != nil {
				logger.Error(ctx, "Connect error occurred",
					logger.WithError(err),
					logger.WithString("operation", op),
					logger.WithString("procedure", req.Spec().Procedure))

				// Check if error is 5xx and send notification
				if shouldNotifyTelegramConnect(err) {
					go sendConnectErrorNotification(
						ctx,
						req.Spec().Procedure,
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
}

// ViewerAccessConnectInterceptor restricts viewer users to read-only operations.
func ViewerAccessConnectInterceptor() connect.UnaryInterceptorFunc {
	const op = "ViewerAccessConnectInterceptor"

	// Allowed read-only procedures for viewers (GET-equivalent operations)
	viewerAllowedProcedures := map[string]bool{
		// Auth service - read operations
		"/auth.v1.AuthService/ValidateToken": true,
		"/auth.v1.AuthService/GetUsers":      true,
		"/auth.v1.AuthService/SearchUsers":   true,

		// Home service - all are read operations
		"/home.v1.HomeService/GetDashboardStats":  true,
		"/home.v1.HomeService/GetRegionStats":     true,
		"/home.v1.HomeService/GetTopSuppliers":    true,
		"/home.v1.HomeService/GetTopCustomers":    true,
		"/home.v1.HomeService/GetTopContracts":    true,
		"/home.v1.HomeService/GetIndicatorCounts": true,
	}

	// Patterns that indicate read operations
	readPatterns := []string{
		"/Get",
		"/List",
		"/Search",
		"/Find",
		"/Fetch",
		"/Load",
	}

	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			// Get user context info
			ctxInfo, err := context_info.GetContextInfo(ctx)
			if err != nil {
				// No user info in context - might be unauthenticated, let auth interceptor handle it
				return next(ctx, req)
			}

			// Check if user is a viewer
			if !ctxInfo.Roles.IsViewer() {
				// Non-viewers can do anything
				return next(ctx, req)
			}

			procedure := req.Spec().Procedure

			// Check if procedure is explicitly allowed
			if viewerAllowedProcedures[procedure] {
				return next(ctx, req)
			}

			// Check if procedure matches read patterns
			for _, pattern := range readPatterns {
				if strings.Contains(procedure, pattern) {
					return next(ctx, req)
				}
			}

			// Block the request for viewers
			logger.Warn(ctx, "Viewer attempted write operation",
				logger.WithString("operation", op),
				logger.WithString("procedure", procedure))

			return nil, human_error.Forbidden(
				fmt.Errorf("%s: viewer access denied for procedure %s", op, procedure),
				"У вас нет прав на выполнение этой операции",
			)
		}
	}
}

// shouldNotifyTelegramConnect checks if the error should trigger a Telegram notification.
func shouldNotifyTelegramConnect(err error) bool {
	// Don't notify for context cancellation errors (client disconnected)
	if isContextCanceledError(err) {
		return false
	}

	// Check if it's a human_error with 5xx-equivalent status
	var humanErr *human_error.HumanError
	if errors.As(err, &humanErr) {
		code := humanErr.ConnectCode()
		return is5xxEquivalentConnectCode(code)
	}

	// Check if it's a Connect error
	var connectErr *connect.Error
	if errors.As(err, &connectErr) {
		return is5xxEquivalentConnectCode(connectErr.Code())
	}

	return false
}

// isContextCanceledError checks if the error is related to context cancellation.
// This includes direct context errors and database pool errors caused by context cancellation.
func isContextCanceledError(err error) bool {
	if err == nil {
		return false
	}

	// Check for direct context errors
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	// Check error message for context-related errors from database pools
	// pgxpool returns "closed pool" when context is canceled during query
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

// is5xxEquivalentConnectCode checks if a Connect code represents a server error.
func is5xxEquivalentConnectCode(code connect.Code) bool {
	//nolint:exhaustive // We only care about server error codes, all others return false.
	switch code {
	case connect.CodeInternal,
		connect.CodeUnimplemented,
		connect.CodeUnavailable,
		connect.CodeDataLoss:
		return true
	default:
		return false
	}
}

// sendConnectErrorNotification sends error notification to Telegram.
func sendConnectErrorNotification(
	ctx context.Context,
	procedure string,
	err error,
	operation string,
	telegramSvc TelegramNotifier,
	notificationManager *errorNotificationManager,
) {
	// Use context without cancellation
	notifyCtx := context.WithoutCancel(ctx)

	rawMessage := formatConnectErrorMessage(ctx, procedure, err)
	shouldSend, processedMessage := notificationManager.shouldSendNotification(rawMessage)

	if shouldSend {
		if notifyErr := telegramSvc.SendNotificationToAdminChat(notifyCtx, processedMessage); notifyErr != nil {
			logger.Error(notifyCtx, "Failed to send error notification to Telegram",
				logger.WithError(notifyErr),
				logger.WithString("operation", operation),
				logger.WithString("procedure", procedure))
		} else {
			logger.Info(notifyCtx, "5xx error notification sent to Telegram",
				logger.WithString("operation", operation),
				logger.WithString("procedure", procedure))
		}
	} else {
		logger.Debug(notifyCtx, "5xx error notification suppressed due to rate limiting or deduplication",
			logger.WithString("operation", operation),
			logger.WithString("procedure", procedure))
	}
}

// formatConnectErrorMessage creates a formatted message for Connect errors.
func formatConnectErrorMessage(ctx context.Context, procedure string, err error) string {
	var sb strings.Builder

	sb.WriteString("🚨 *ОШИБКА СЕРВЕРА 5XX*\n")
	sb.WriteString("━━━━━━━━━━━━━━━━━━━━━\n\n")
	sb.WriteString("📊 **Детали запроса:**\n")
	sb.WriteString("• **Протокол:** Connect\n")
	sb.WriteString(fmt.Sprintf("• **Процедура:** `%s`\n", procedure))
	sb.WriteString("• **Код статуса:** 5XX (Внутренняя ошибка)\n")

	sb.WriteString(fmt.Sprintf("\n👤 **Пользователь:** %s\n", extractConnectUsername(ctx)))
	sb.WriteString(
		fmt.Sprintf(
			"🕒 **Время (Астана):** %s\n\n",
			formatters.FormatTimeInKazakhstanTZ(time.Now()),
		),
	)

	sb.WriteString("💥 **Сообщение об ошибке:**\n")
	sb.WriteString(fmt.Sprintf("```\n%s\n```", err.Error()))

	return sb.String()
}

// extractConnectUsername extracts username from context.
func extractConnectUsername(ctx context.Context) string {
	if ctx == nil {
		return unknownUserText
	}

	// Try to get from context
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err == nil && contextInfo.Username != "" {
		return contextInfo.Username
	}

	return unknownUserText
}

// ExtractBearerToken extracts the bearer token from Authorization header value.
func ExtractBearerToken(authHeader string) string {
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(authHeader, "Bearer ")
}

// ExtractUsernameFromTokenUnsafe extracts username from JWT without validation.
// Used for logging purposes when the token might be expired.
func ExtractUsernameFromTokenUnsafe(tokenString string) string {
	if tokenString == "" {
		return ""
	}

	// Parse token without validation to extract claims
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
