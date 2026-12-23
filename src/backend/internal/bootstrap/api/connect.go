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
	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
	"github.com/QaraLabs/adalqarau/src/backend/internal/telegram"
)

const ConnectPort = 7000

// SetupConnectServer creates and configures the Connect server.
func SetupConnectServer(ctx context.Context, logger *slog.Logger, deps *Dependencies) (*http.Server, <-chan error, error) {
	mux := http.NewServeMux()
	var bot *telegram.BotService
	if deps.Config.Telegram.WebhookUrl != "" || deps.Config.Telegram.WebhookSecret != "" {
		botAPI := telegram.NewBotClient(deps.Config.Telegram.Token)
		bot = telegram.NewBotService(logger, botAPI, deps.TelegramSvc)
		mux.Handle(
			telegram.WebhookPath,
			telegram.NewWebhookHandler(deps.Config.Telegram.WebhookSecret, bot),
		)
	}
	latencyPolicies, err := rpcLatencyInventory()
	if err != nil {
		return nil, nil, fmt.Errorf("validate RPC latency inventory: %w", err)
	}

	authulaHandler, authulaAuth, err := setupAuthulaHandler(logger, *deps.Config, deps.AuthSvc)
	if err != nil {
		return nil, nil, fmt.Errorf("setup authula: %w", err)
	}
	authulaJWTValidator, err := NewAuthulaJWTValidator(authulaAuth, deps.AuthSvc)
	if err != nil {
		return nil, nil, fmt.Errorf("setup JWT validation: %w", err)
	}
	// Create interceptors chain
	interceptors := connect.WithInterceptors(
		middleware.ServerTimingConnectInterceptor(rpcSLOClassifier(latencyPolicies)),
		middleware.RequestIDConnectInterceptor(logger),
		middleware.AuthConnectInterceptor(logger, authulaJWTValidator.ValidateToken),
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
	services := createVanguardServices(deps.RPCMounts, interceptors, connect.WithCompressMinBytes(1024))

	// Create transcoder for REST support (reads google.api.http annotations)
	transcoder, err := vanguard.NewTranscoder(services)
	if err != nil {
		return nil, nil, fmt.Errorf("create vanguard transcoder: %w", err)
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
		return nil, nil, fmt.Errorf("bind listener: %w", err)
	}
	if bot != nil {
		webhookErr := bot.SetWebhook(
			ctx,
			deps.Config.Telegram.WebhookUrl,
			deps.Config.Telegram.WebhookSecret,
		)
		if webhookErr != nil {
			_ = server.Close()
			return nil, nil, fmt.Errorf("configure Telegram webhook: %w", webhookErr)
		}
		logger.InfoContext(ctx, "Telegram webhook configured")
	}
	logger.InfoContext(ctx, "Starting Connect server", "port", listener.Addr().String())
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
