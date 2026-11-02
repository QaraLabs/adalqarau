package middleware

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/formatters"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

type ValidateAuthulaJWTFunc func(ctx context.Context, token string) (auth.User, error)

const unknownUserText = "Неизвестно"

// RequestIDConnectInterceptor adds request ID and correlation ID to Connect requests.
func RequestIDConnectInterceptor(logger *slog.Logger) connect.UnaryInterceptorFunc {
	const op = "middleware.RequestIDConnectInterceptor"

	logging.Required(logger)

	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			requestID := req.Header().Get(RequestIDHeader)
			if requestID == "" {
				requestID = generateID()
			}

			correlationID := req.Header().Get(CorrelationIDHeader)
			if correlationID == "" {
				correlationID = generateID()
			}

			ctx = context.WithValue(ctx, requestIDKey, requestID)
			ctx = context.WithValue(ctx, correlationIDKey, correlationID)

			logger.DebugContext(ctx, "Request IDs assigned",
				slog.String("operation", op),
				slog.String("request_id", requestID),
				slog.String("correlation_id", correlationID),
				slog.String("procedure", req.Spec().Procedure))

			resp, err := next(ctx, req)

			// On error, the handler returns a typed nil wrapped in AnyResponse interface,
			// which passes the nil check but panics on Header() call.
			if resp != nil && err == nil {
				resp.Header().Set(RequestIDHeader, requestID)
				resp.Header().Set(CorrelationIDHeader, correlationID)
			}

			return resp, err
		}
	}
}

var _optionalAuthProcedures = map[string]struct{}{}

// AuthConnectInterceptor validates Authula JWTs for Connect requests.
func AuthConnectInterceptor(
	validateToken ValidateAuthulaJWTFunc,
) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			procedure := req.Spec().Procedure

			token, tokenErr := requestAccessToken(req.Header())
			if tokenErr != nil {
				return nil, newReasonError(connect.CodeUnauthenticated, apperror.ReasonInvalidAuthorizationToken)
			}
			if token == "" {
				if _, optional := _optionalAuthProcedures[procedure]; optional {
					return next(handlers.MarkPublicRequest(ctx), req)
				}
				return nil, newReasonError(connect.CodeUnauthenticated, apperror.ReasonAuthorizationTokenMissing)
			}

			user, err := validateToken(ctx, token)
			if err != nil || user.Username == "" {
				return nil, newReasonError(connect.CodeUnauthenticated, apperror.ReasonInvalidOrExpiredToken)
			}

			ctx = context_info.SetContextInfo(ctx, context_info.ContextInfo{
				UserID:   user.ID,
				Username: user.Username,
				Name:     user.Name,
				Regions:  user.Regions,
				Roles:    user.Roles,
			})

			return next(ctx, req)
		}
	}
}

func requestAccessToken(header http.Header) (string, error) {
	authorization := strings.TrimSpace(header.Get("Authorization"))
	if authorization == "" {
		return "", nil
	}
	parts := strings.SplitN(authorization, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
		return "", fmt.Errorf("invalid authorization header")
	}
	return strings.TrimSpace(parts[1]), nil
}

const adminServiceProcedurePrefix = "/admin.v1.AdminService/"

var participantProcedures = map[string]struct{}{
	"/active_tenders.v1.ActiveTendersService/ListActiveTenders": {},
	"/auth.v1.AuthService/GetCurrentUser":                       {},
}

func participantProcedureAllowed(procedure string) bool {
	_, allowed := participantProcedures[procedure]
	return allowed
}

// ParticipantAuthorizationConnectInterceptor enforces the participant-only
// product boundary server-side, including for direct Connect clients.
func ParticipantAuthorizationConnectInterceptor() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			ctxInfo, err := context_info.GetContextInfo(ctx)
			if err != nil || !ctxInfo.Roles.IsParticipantOnly() {
				return next(ctx, req)
			}
			if !participantProcedureAllowed(req.Spec().Procedure) {
				return nil, connect.NewError(connect.CodePermissionDenied, errors.New("participant role cannot access risk data"))
			}
			return next(ctx, req)
		}
	}
}

func AdminAuthorizationConnectInterceptor() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if !strings.HasPrefix(req.Spec().Procedure, adminServiceProcedurePrefix) {
				return next(ctx, req)
			}

			ctxInfo, err := context_info.GetContextInfo(ctx)
			if err != nil {
				return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("authenticated administrator required"))
			}
			if !ctxInfo.Roles.HasRole(auth.UserRoleAdmin) {
				return nil, connect.NewError(connect.CodePermissionDenied, errors.New("administrator role required"))
			}
			return next(ctx, req)
		}
	}
}

// LoggingConnectInterceptor logs all Connect requests.
func LoggingConnectInterceptor(logger *slog.Logger) connect.UnaryInterceptorFunc {
	const op = "middleware.LoggingConnectInterceptor"

	logging.Required(logger)

	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			start := time.Now()

			logger.InfoContext(ctx, "Connect request started",
				slog.String("operation", op),
				slog.String("procedure", req.Spec().Procedure),
				slog.String("type", "connect"))

			resp, err := next(ctx, req)

			duration := time.Since(start)
			durationMillis := float64(duration.Microseconds()) / 1000

			if err != nil {
				codeStr := "unknown"
				if connectErr, ok := errors.AsType[*connect.Error](err); ok {
					codeStr = connectErr.Code().String()
				}
				logger.ErrorContext(ctx, "Connect request completed with error",
					slog.String("operation", op),
					slog.String("procedure", req.Spec().Procedure),
					slog.String("type", "connect"),
					slog.String("duration", duration.String()),
					slog.Float64("duration_ms", durationMillis),
					slog.String("status", codeStr),
					logging.WithError(err))
			} else {
				logger.InfoContext(ctx, "Connect request completed successfully",
					slog.String("operation", op),
					slog.String("procedure", req.Spec().Procedure),
					slog.String("type", "connect"),
					slog.String("duration", duration.String()),
					slog.Float64("duration_ms", durationMillis),
					slog.String("status", "ok"))
			}

			return resp, err
		}
	}
}

// AppErrorConnectInterceptor turns handler failures into the Connect errors
// clients see. Application errors become their category's code with the reason
// as a detail, and *connect.Error values pass through. Anything else becomes a
// generic internal error, so internal text stays in the server logs.
func AppErrorConnectInterceptor(logger *slog.Logger) connect.UnaryInterceptorFunc {
	const op = "middleware.AppErrorConnectInterceptor"

	logging.Required(logger)

	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			resp, err := next(ctx, req)

			if err == nil {
				return resp, nil
			}

			if appErr, ok := errors.AsType[*apperror.Error](err); ok {
				return resp, newReasonError(categoryCode(appErr.Category()), appErr.Reason())
			}

			if connectErr, ok := errors.AsType[*connect.Error](err); ok {
				return resp, connectErr
			}

			// Client disconnected — not a server error.
			if errors.Is(err, context.Canceled) {
				return resp, newReasonError(connect.CodeCanceled, apperror.ReasonRequestCanceled)
			}

			logger.ErrorContext(ctx, "Unmapped error caught by interceptor",
				logging.WithError(err),
				slog.String("operation", op),
				slog.String("procedure", req.Spec().Procedure))

			return resp, newReasonError(connect.CodeInternal, apperror.ReasonUnexpectedError)
		}
	}
}

// newReasonError builds a client-facing error from public data only: the message
// is the reason spelled as words, and clients localize by the attached detail.
func newReasonError(code connect.Code, reason apperror.Reason) *connect.Error {
	connectErr := connect.NewError(code, errors.New(strings.ReplaceAll(string(reason), "_", " ")))
	// Marshaling a single string field cannot fail, and without the detail clients
	// still get the code and message.
	if detail, err := connect.NewErrorDetail(&pbshared.ErrorDetail{Reason: string(reason)}); err == nil {
		connectErr.AddDetail(detail)
	}
	return connectErr
}

func categoryCode(category apperror.Category) connect.Code {
	switch category {
	case apperror.CategoryUnauthenticated:
		return connect.CodeUnauthenticated
	case apperror.CategoryPermissionDenied:
		return connect.CodePermissionDenied
	case apperror.CategoryNotFound:
		return connect.CodeNotFound
	case apperror.CategoryInvalidArgument:
		return connect.CodeInvalidArgument
	case apperror.CategoryAlreadyExists:
		return connect.CodeAlreadyExists
	default:
		return connect.CodeInternal
	}
}

// ErrorNotificationConnectInterceptor sends Internal errors to Telegram.
func ErrorNotificationConnectInterceptor(
	ctx context.Context,
	logger *slog.Logger,
	telegramSvc TelegramNotifier,
	cfg config.ConfigTelegramErrorNotifications,
) connect.UnaryInterceptorFunc {
	const op = "middleware.ErrorNotificationConnectInterceptor"

	logging.Required(logger)

	notificationManager, managerErr := newErrorNotificationManager(cfg)
	if managerErr != nil {
		logger.ErrorContext(ctx, "Failed to initialize error notification manager",
			logging.WithError(managerErr),
			slog.String("operation", op))
		notificationManager = &errorNotificationManager{enabled: false}
	}

	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			resp, err := next(ctx, req)

			if err != nil {
				logger.ErrorContext(ctx, "Connect error occurred",
					logging.WithError(err),
					slog.String("operation", op),
					slog.String("procedure", req.Spec().Procedure))

				if shouldNotifyTelegramConnect(err) {
					go sendConnectErrorNotification(
						ctx,
						logger,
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
func ViewerAccessConnectInterceptor(logger *slog.Logger) connect.UnaryInterceptorFunc {
	const op = "middleware.ViewerAccessConnectInterceptor"

	logging.Required(logger)

	viewerAllowedProcedures := map[string]bool{
		"/auth.v1.AuthService/GetCurrentUser":    true,
		"/auth.v1.AuthService/GetUsers":          true,
		"/auth.v1.AuthService/SearchUsers":       true,
		"/auth.v1.AuthService/SetUserRoles":      true,
		"/auth.v1.AuthService/UpdateUserName":    true,
		"/auth.v1.AuthService/UpdateUserRegions": true,

		"/home.v1.HomeService/GetDashboardStats":  true,
		"/home.v1.HomeService/GetRegionStats":     true,
		"/home.v1.HomeService/GetTopSuppliers":    true,
		"/home.v1.HomeService/GetTopCustomers":    true,
		"/home.v1.HomeService/GetTopContracts":    true,
		"/home.v1.HomeService/GetIndicatorCounts": true,

		"/company_indicators.v1.CompanyIndicatorsService/GenerateCompanyReport": true,
		"/unload_excel.v1.UnloadExcelService/CancelUnload":                      true,
		"/unload_excel.v1.UnloadExcelService/CreateUnload":                      true,
		"/unload_excel.v1.UnloadExcelService/DownloadUnload":                    true,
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
			ctxInfo, err := context_info.GetContextInfo(ctx)
			if err != nil {
				// No user info — unauthenticated request, let auth interceptor handle it.
				return next(ctx, req)
			}

			if !ctxInfo.Roles.IsViewerOnly() {
				return next(ctx, req)
			}

			procedure := req.Spec().Procedure

			if viewerAllowedProcedures[procedure] {
				return next(ctx, req)
			}

			for _, pattern := range readPatterns {
				if strings.Contains(procedure, pattern) {
					return next(ctx, req)
				}
			}

			logger.WarnContext(ctx, "Viewer attempted write operation",
				slog.String("operation", op),
				slog.String("procedure", procedure))

			return nil, apperror.AccessDenied(
				fmt.Errorf("%s: viewer access denied for procedure %s", op, procedure),
				apperror.ReasonViewerWriteDenied,
			)
		}
	}
}

// shouldNotifyTelegramConnect checks if the error should trigger a Telegram notification.
func shouldNotifyTelegramConnect(err error) bool {
	if isContextCanceledError(err) {
		return false
	}

	if appErr, ok := errors.AsType[*apperror.Error](err); ok {
		return is5xxEquivalentConnectCode(categoryCode(appErr.Category()))
	}

	if connectErr, ok := errors.AsType[*connect.Error](err); ok {
		return is5xxEquivalentConnectCode(connectErr.Code())
	}

	return false
}

// isContextCanceledError checks if the error is related to context cancellation.
// This includes direct context errors and database pool errors caused by context cancellation.
// pgxpool returns "closed pool" when context is canceled during a query.
func isContextCanceledError(err error) bool {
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

// is5xxEquivalentConnectCode checks if a Connect code represents a server error.
func is5xxEquivalentConnectCode(code connect.Code) bool {
	return code == connect.CodeInternal ||
		code == connect.CodeUnimplemented ||
		code == connect.CodeUnavailable ||
		code == connect.CodeDataLoss
}

// sendConnectErrorNotification sends error notification to Telegram.
func sendConnectErrorNotification(
	ctx context.Context,
	logger *slog.Logger,
	procedure string,
	err error,
	operation string,
	telegramSvc TelegramNotifier,
	notificationManager *errorNotificationManager,
) {
	notifyCtx := context.WithoutCancel(ctx)

	rawMessage := formatConnectErrorMessage(ctx, procedure, err)
	shouldSend, processedMessage := notificationManager.shouldSendNotification(rawMessage)

	if shouldSend {
		if notifyErr := telegramSvc.SendNotificationToAdminChat(
			notifyCtx,
			processedMessage,
		); notifyErr != nil {
			logger.ErrorContext(notifyCtx, "Failed to send error notification to Telegram",
				logging.WithError(notifyErr),
				slog.String("operation", operation),
				slog.String("procedure", procedure))
		} else {
			logger.InfoContext(notifyCtx, "5xx error notification sent to Telegram",
				slog.String("operation", operation),
				slog.String("procedure", procedure))
		}
	} else {
		logger.DebugContext(
			notifyCtx,
			"5xx error notification suppressed due to rate limiting or deduplication",
			slog.String("operation", operation),
			slog.String("procedure", procedure),
		)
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

	contextInfo, err := context_info.GetContextInfo(ctx)
	if err == nil && contextInfo.Username != "" {
		return contextInfo.Username
	}

	return unknownUserText
}
