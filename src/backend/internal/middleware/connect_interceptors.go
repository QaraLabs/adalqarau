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
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/formatters"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

type ValidateAuthulaJWTFunc func(ctx context.Context, token string) (auth.User, error)
type AcquireE2ERunLeaseFunc func(
	ctx context.Context,
	actorID int32,
	runID string,
	operationKind string,
) (func() error, error)

type connectMessageError string

func (err connectMessageError) Error() string {
	return string(err)
}

// RequestIDConnectInterceptor adds request ID and correlation ID to Connect requests.
func RequestIDConnectInterceptor() connect.UnaryInterceptorFunc {
	const op = "middleware.RequestIDConnectInterceptor"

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

			logger.Debug(ctx, "Request IDs assigned",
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

var _optionalAuthProcedures = map[string]struct{}{
	"/auth.v1.AuthService/SignInWithGoogle":                                                            {},
	"/accelerated_payments.v1.AcceleratedPaymentsService/GetAcceleratedPayments":                       {},
	"/accelerated_payments.v1.AcceleratedPaymentsService/GetAcceleratedPaymentsFaktTradeMethods":       {},
	"/accelerated_payments.v1.AcceleratedPaymentsService/GetAcceleratedPaymentsYears":                  {},
	"/anomalous_prices.v1.AnomalousPricesService/GetAnomalousPrices":                                   {},
	"/anomalous_prices.v1.AnomalousPricesService/GetAnomalousPricesYears":                              {},
	"/contract_fragmentation.v1.ContractFragmentationService/GetContractFragmentations":                {},
	"/contract_fragmentation.v1.ContractFragmentationService/GetContractFragmentationFaktTradeMethods": {},
	"/contract_fragmentation.v1.ContractFragmentationService/GetContractFragmentationYears":            {},
	"/contract_sum_increase.v1.ContractSumIncreaseService/GetContractSumIncreases":                     {},
	"/contract_sum_increase.v1.ContractSumIncreaseService/GetContractSumIncreaseFaktTradeMethods":      {},
	"/contract_sum_increase.v1.ContractSumIncreaseService/GetContractSumIncreaseYears":                 {},
	"/joint_bidders.v1.JointBiddersService/GetJointBidders":                                            {},
	"/joint_bidders.v1.JointBiddersService/GetAvailableYears":                                          {},
	"/minimal_dumping.v1.MinimalDumpingService/GetMinimalDumpingContracts":                             {},
	"/minimal_dumping.v1.MinimalDumpingService/GetMinimalDumpingFaktTradeMethods":                      {},
	"/minimal_dumping.v1.MinimalDumpingService/GetMinimalDumpingYears":                                 {},
	"/partnership_intensity.v1.PartnershipIntensityService/GetPartnershipIntensities":                  {},
	"/super_dumping.v1.SuperDumpingService/GetSuperDumpingContracts":                                   {},
	"/super_dumping.v1.SuperDumpingService/GetSuperDumpingFaktTradeMethods":                            {},
	"/super_dumping.v1.SuperDumpingService/GetSuperDumpingYears":                                       {},
	"/visualization.v1.VisualizationService/GetMarketStats":                                            {},
	"/visualization.v1.VisualizationService/GetTenderCompetition":                                      {},
	"/visualization.v1.VisualizationService/GetIndicatorsByRegion":                                     {},
	"/visualization.v1.VisualizationService/GetIndicatorsByYear":                                       {},
	"/visualization.v1.VisualizationService/GetRegionalTrends":                                         {},
	"/visualization.v1.VisualizationService/GetProcurementByTradeMethod":                               {},
	"/visualization.v1.VisualizationService/GetIndicatorStatusDistribution":                            {},
}

// AuthConnectInterceptor validates Authula JWTs for Connect requests.
func AuthConnectInterceptor(
	validateToken ValidateAuthulaJWTFunc,
) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			procedure := req.Spec().Procedure

			token, tokenErr := requestAccessToken(req.Header())
			if tokenErr != nil {
				return nil, connect.NewError(
					connect.CodeUnauthenticated,
					errors.New("invalid authorization token"),
				)
			}
			if token == "" {
				if _, optional := _optionalAuthProcedures[procedure]; optional {
					return next(handlers.MarkPublicRequest(ctx), req)
				}
				return nil, connect.NewError(
					connect.CodeUnauthenticated,
					fmt.Errorf("unauthenticated: %s", human_error.MsgMissingAuthToken),
				)
			}

			user, err := validateToken(ctx, token)
			if err != nil || user.Username == "" {
				return nil, connect.NewError(
					connect.CodeUnauthenticated,
					fmt.Errorf("unauthenticated: %s", human_error.MsgInvalidOrExpiredToken),
				)
			}

			ctx = context_info.SetContextInfo(ctx, context_info.ContextInfo{
				UserID:   user.ID,
				Username: user.Username,
				Name:     user.Name,
				Regions:  user.Regions,
				Roles:    user.Roles,
				IsE2E:    user.IsE2E,
				E2ERunID: user.E2ERunID,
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

func E2ERunLeaseConnectInterceptor(
	acquire AcquireE2ERunLeaseFunc,
) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if !context_info.IsE2E(ctx) {
				return next(ctx, req)
			}
			info, err := context_info.GetContextInfo(ctx)
			if err != nil || info.E2ERunID == "" || acquire == nil {
				return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("invalid E2E session"))
			}
			release, err := acquire(ctx, info.UserID, info.E2ERunID, req.Spec().Procedure)
			if err != nil {
				return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("inactive E2E run"))
			}
			defer func() {
				if releaseErr := release(); releaseErr != nil {
					logger.Error(ctx, "Failed to release E2E run lease", logger.WithError(releaseErr))
				}
			}()
			return next(ctx, req)
		}
	}
}

const adminServiceProcedurePrefix = "/admin.v1.AdminService/"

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

func E2EAuditConnectInterceptor() connect.UnaryInterceptorFunc {
	const op = "middleware.E2EAuditConnectInterceptor"

	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			start := time.Now()
			resp, err := next(ctx, req)
			if !context_info.IsE2E(ctx) {
				return resp, err
			}

			ctxInfo, infoErr := context_info.GetContextInfo(ctx)
			if infoErr != nil {
				return resp, err
			}
			outcome := "ok"
			if err != nil {
				outcome = connect.CodeOf(err).String()
			}
			logger.Info(ctx, "E2E principal audit",
				slog.String("operation", op),
				slog.String("event", "e2e_authenticated_request"),
				slog.Int64("principal_id", int64(ctxInfo.UserID)),
				slog.String("procedure", req.Spec().Procedure),
				slog.String("outcome", outcome),
				slog.String("request_id", GetRequestID(ctx)),
				slog.String("correlation_id", GetCorrelationID(ctx)),
				slog.Duration("duration", time.Since(start)),
			)
			return resp, err
		}
	}
}

// LoggingConnectInterceptor logs all Connect requests.
func LoggingConnectInterceptor() connect.UnaryInterceptorFunc {
	const op = "middleware.LoggingConnectInterceptor"

	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			start := time.Now()

			logger.Info(ctx, "Connect request started",
				slog.String("operation", op),
				slog.String("procedure", req.Spec().Procedure),
				slog.String("type", "connect"))

			resp, err := next(ctx, req)

			duration := time.Since(start)
			durationMillis := float64(duration.Microseconds()) / 1000

			if err != nil {
				if context_info.IsE2E(ctx) {
					logger.Error(ctx, "E2E Connect request completed with error",
						slog.String("operation", op),
						slog.String("procedure", req.Spec().Procedure),
						slog.String("type", "connect"),
						slog.String("duration", duration.String()),
						slog.String("status", connect.CodeOf(err).String()))
					return resp, err
				}
				var connectErr *connect.Error
				codeStr := "unknown"
				if errors.As(err, &connectErr) {
					codeStr = connectErr.Code().String()
				}
				logger.Error(ctx, "Connect request completed with error",
					slog.String("operation", op),
					slog.String("procedure", req.Spec().Procedure),
					slog.String("type", "connect"),
					slog.String("duration", duration.String()),
					slog.Float64("duration_ms", durationMillis),
					slog.String("status", codeStr),
					logger.WithError(err))
			} else {
				logger.Info(ctx, "Connect request completed successfully",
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

// HumanErrorConnectInterceptor converts errors to human_error if they aren't already.
func HumanErrorConnectInterceptor() connect.UnaryInterceptorFunc {
	const op = "middleware.HumanErrorConnectInterceptor"

	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			resp, err := next(ctx, req)

			if err == nil {
				return resp, nil
			}

			var humanErr *human_error.HumanError
			if errors.As(err, &humanErr) {
				return resp, connect.NewError(
					humanErr.ConnectCode(),
					connectMessageError(humanErr.Description()),
				)
			}

			var connectErr *connect.Error
			if errors.As(err, &connectErr) {
				return resp, connectErr
			}

			// Client disconnected — not a server error.
			if errors.Is(err, context.Canceled) {
				return resp, connect.NewError(
					connect.CodeCanceled,
					connectMessageError(human_error.MsgRequestCanceled),
				)
			}

			if context_info.IsE2E(ctx) {
				logger.Error(ctx, "E2E non-human error caught by interceptor",
					slog.String("operation", op),
					slog.String("procedure", req.Spec().Procedure))
			} else {
				logger.Error(ctx, "Non-human error caught by interceptor",
					logger.WithError(err),
					slog.String("operation", op),
					slog.String("procedure", req.Spec().Procedure))
			}

			return resp, connect.NewError(
				connect.CodeInternal,
				connectMessageError(human_error.MsgUnexpectedError),
			)
		}
	}
}

// ErrorNotificationConnectInterceptor sends Internal errors to Telegram.
func ErrorNotificationConnectInterceptor(
	telegramSvc TelegramNotifier,
	cfg config.ConfigTelegramErrorNotifications,
) connect.UnaryInterceptorFunc {
	const op = "middleware.ErrorNotificationConnectInterceptor"

	notificationManager, managerErr := newErrorNotificationManager(cfg)
	if managerErr != nil {
		logger.Error(context.Background(), "Failed to initialize error notification manager",
			logger.WithError(managerErr),
			slog.String("operation", op))
		notificationManager = &errorNotificationManager{enabled: false}
	}

	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			resp, err := next(ctx, req)

			if err != nil {
				if context_info.IsE2E(ctx) {
					logger.Error(ctx, "E2E Connect error occurred",
						slog.String("operation", op),
						slog.String("procedure", req.Spec().Procedure),
						slog.String("status", connect.CodeOf(err).String()))
					return resp, err
				}
				logger.Error(ctx, "Connect error occurred",
					logger.WithError(err),
					slog.String("operation", op),
					slog.String("procedure", req.Spec().Procedure))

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
	const op = "middleware.ViewerAccessConnectInterceptor"

	viewerAllowedProcedures := map[string]bool{
		"/auth.v1.AuthService/GetCurrentUser":    true,
		"/auth.v1.AuthService/GetUsers":          true,
		"/auth.v1.AuthService/SearchUsers":       true,
		"/auth.v1.AuthService/UpdateUserRegions": true,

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

			logger.Warn(ctx, "Viewer attempted write operation",
				slog.String("operation", op),
				slog.String("procedure", procedure))

			return nil, human_error.Forbidden(
				fmt.Errorf("%s: viewer access denied for procedure %s", op, procedure),
				human_error.MsgViewerWriteDenied,
			)
		}
	}
}

// shouldNotifyTelegramConnect checks if the error should trigger a Telegram notification.
func shouldNotifyTelegramConnect(err error) bool {
	if isContextCanceledError(err) {
		return false
	}

	var humanErr *human_error.HumanError
	if errors.As(err, &humanErr) {
		code := humanErr.ConnectCode()
		return is5xxEquivalentConnectCode(code)
	}

	var connectErr *connect.Error
	if errors.As(err, &connectErr) {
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
			logger.Error(notifyCtx, "Failed to send error notification to Telegram",
				logger.WithError(notifyErr),
				slog.String("operation", operation),
				slog.String("procedure", procedure))
		} else {
			logger.Info(notifyCtx, "5xx error notification sent to Telegram",
				slog.String("operation", operation),
				slog.String("procedure", procedure))
		}
	} else {
		logger.Debug(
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
