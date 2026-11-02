package api

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/grpchealth"
	"connectrpc.com/grpcreflect"
	"connectrpc.com/vanguard"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	telegrambotadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/telegrambot"
	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
	telegrambotsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram_bot"
)

const ConnectPort = 7000

// SetupConnectServer creates and configures the Connect server.
func SetupConnectServer(ctx context.Context, logger *slog.Logger, deps *Dependencies) (*http.Server, <-chan error, error) {
	const op = "internal.SetupConnectServer"

	mux := http.NewServeMux()
	var bot *telegrambotsvc.Service
	if deps.Config.Telegram.WebhookUrl != "" || deps.Config.Telegram.WebhookSecret != "" {
		botAPI := telegrambotadapter.NewClient(deps.Config.Telegram.Token)
		bot = telegrambotsvc.New(logger, botAPI, deps.TelegramSvc)
		mux.Handle(
			telegrambotsvc.WebhookPath,
			telegrambotadapter.NewWebhookHandler(deps.Config.Telegram.WebhookSecret, bot),
		)
	}
	latencyPolicies, err := rpcLatencyInventory()
	if err != nil {
		return nil, nil, fmt.Errorf("%s: validate RPC latency inventory: %w", op, err)
	}

	authulaHandler, authulaAuth, err := setupAuthulaHandler(logger, *deps.Config, deps.AuthSvc)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: setup authula: %w", op, err)
	}
	authulaJWTValidator, err := NewAuthulaJWTValidator(authulaAuth, deps.AuthSvc)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: setup JWT validation: %w", op, err)
	}
	// Create interceptors chain
	interceptors := connect.WithInterceptors(
		middleware.ServerTimingConnectInterceptor(rpcSLOClassifier(latencyPolicies)),
		middleware.RequestIDConnectInterceptor(logger),
		middleware.AuthConnectInterceptor(authulaJWTValidator.ValidateToken),
		middleware.ParticipantAuthorizationConnectInterceptor(),
		middleware.LoggingConnectInterceptor(logger),
		middleware.AppErrorConnectInterceptor(logger),
		middleware.AdminAuthorizationConnectInterceptor(),
		middleware.ViewerAccessConnectInterceptor(logger),
		middleware.ErrorNotificationConnectInterceptor(
			ctx,
			logger,
			deps.TelegramSvc,
			deps.Config.Telegram.ErrorNotifications,
		),
	)

	// Create vanguard services for REST transcoding
	services := createVanguardServices(deps.RPCMounts, interceptors)

	// Create transcoder for REST support (reads google.api.http annotations)
	transcoder, err := vanguard.NewTranscoder(services)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: create vanguard transcoder: %w", op, err)
	}

	mux.Handle(authulaBasePath+"/", authulaHandler)

	// Register transcoder at root to handle all RPC and REST requests
	mux.Handle("/", transcoder)

	// Register health check
	checker := grpchealth.NewStaticChecker(registeredVanguardServiceNames()...)
	healthPath, healthHandler := grpchealth.NewHandler(checker)
	mux.Handle(healthPath, healthHandler)

	// Register reflection (for grpcurl)
	reflector := grpcreflect.NewStaticReflector(registeredVanguardServiceNames()...)
	reflectV1Path, reflectV1Handler := grpcreflect.NewHandlerV1(reflector)
	mux.Handle(reflectV1Path, reflectV1Handler)
	reflectV1AlphaPath, reflectV1AlphaHandler := grpcreflect.NewHandlerV1Alpha(reflector)
	mux.Handle(reflectV1AlphaPath, reflectV1AlphaHandler)

	// Add custom endpoint for short_hash
	mux.HandleFunc("/short_hash", func(w http.ResponseWriter, r *http.Request) {
		ShortHashHandler(w, r, nil)
	})

	// Add health endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		deps.HealthHandler.HealthHandler(w, r)
	})

	// Apply HTTP middleware chain
	handler := connectHTTPHandler(logger, mux)

	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", ConnectPort),
		Handler:           handler,
		Protocols:         protocols,
		ReadHeaderTimeout: config.HTTPServerReadHeaderTimeout,
		ReadTimeout:       config.HTTPServerReadTimeout,
		WriteTimeout:      config.HTTPServerWriteTimeout,
		IdleTimeout:       config.HTTPServerIdleTimeout,
	}

	listener, serveErrors, err := startHTTPServer(server)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: bind listener: %w", op, err)
	}
	if bot != nil {
		webhookErr := bot.SetWebhook(
			ctx,
			deps.Config.Telegram.WebhookUrl,
			deps.Config.Telegram.WebhookSecret,
		)
		if webhookErr != nil {
			_ = server.Close()
			return nil, nil, fmt.Errorf(
				"%s: configure Telegram webhook: %w",
				op,
				webhookErr,
			)
		}
		logger.InfoContext(ctx, "Telegram webhook configured", "op", op)
	}
	logger.InfoContext(ctx, "Starting Connect server", "op", op, "port", listener.Addr().String())
	return server, serveErrors, nil
}

func connectHTTPHandler(logger *slog.Logger, next http.Handler) http.Handler {
	return middleware.CORSMiddleware(logger, middleware.DefaultCORSConfig())(
		middleware.SecurityHeadersMiddleware(
			middleware.RealIPHTTPMiddleware(logger, middleware.DefaultRealIPConfig())(
				middleware.RequestIDHTTPMiddleware(
					logger,
					middleware.ServerTimingHTTPMiddleware(
						httpSLOClassifier(_nonUnaryLatencyInventory),
					)(next),
				),
			),
		),
	)
}

func startHTTPServer(server *http.Server) (net.Listener, <-chan error, error) {
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return nil, nil, err
	}

	serveErrors := make(chan error, 1)
	go func() {
		serveErrors <- server.Serve(listener)
		close(serveErrors)
	}()
	return listener, serveErrors, nil
}

func createVanguardServices(mounts []mountRPC, opts ...connect.HandlerOption) []*vanguard.Service {
	services := make([]*vanguard.Service, 0, len(mounts))
	for _, mount := range mounts {
		services = append(services, vanguard.NewService(mount(opts...)))
	}
	return services
}

func registeredVanguardServiceNames() []string {
	names := make([]string, 0, len(_vanguardServiceRegistrations))
	for _, registration := range _vanguardServiceRegistrations {
		names = append(names, registration.name)
	}
	return names
}
