package api

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/grpchealth"
	"connectrpc.com/grpcreflect"
	"connectrpc.com/vanguard"
	"github.com/jackc/pgx/v5"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/accelerated_payments/v1/accelerated_paymentsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1/adminv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/anomalous_prices/v1/anomalous_pricesv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1/authv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1/company_indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_fragmentation/v1/contract_fragmentationv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_sum_increase/v1/contract_sum_increasev1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/home/v1/homev1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/joint_bidders/v1/joint_biddersv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/minimal_dumping/v1/minimal_dumpingv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/partnership_intensity/v1/partnership_intensityv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/risk_indicators/v1/risk_indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/super_dumping/v1/super_dumpingv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1/suspicious_contractsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/telegram/v1/telegramv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1/unload_excelv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1/visualizationv1connect"
	authsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const ConnectPort = 7000

// SetupConnectServer creates and configures the Connect server.
func SetupConnectServer(ctx context.Context, deps *Dependencies) (*http.Server, <-chan error, error) {
	const op = "internal.SetupConnectServer"

	mux := http.NewServeMux()

	authulaHandler, authulaAuth, err := setupAuthulaHandler(*deps.Config, deps.AuthSvc)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: setup authula: %w", op, err)
	}
	e2eSettings, err := deps.Config.E2ESettings()
	if err != nil {
		return nil, nil, fmt.Errorf("%s: e2e password auth config: %w", op, err)
	}
	if e2eSettings.Enabled {
		principal, principalErr := deps.AuthSvc.ValidateE2EPrincipal(ctx, e2eSettings.PrincipalID)
		if principalErr != nil {
			return nil, nil, fmt.Errorf("%s: validate e2e principal: %w", op, principalErr)
		}
		authulaUser, userErr := authulaAuth.CoreServices().UserService.GetByID(ctx, principal.AuthulaUserID)
		if userErr != nil || authulaUser == nil || authulaUser.ID != principal.AuthulaUserID ||
			!authsvc.IsMarkedE2EAuthulaMetadata(authulaUser.Metadata) {
			return nil, nil, fmt.Errorf("%s: validate e2e authula binding", op)
		}
	}
	authulaSessionValidator := NewAuthulaSessionValidator(authulaAuth, deps.AuthSvc, e2eSettings)

	// Create interceptors chain
	interceptors := connect.WithInterceptors(
		middleware.RequestIDConnectInterceptor(),
		middleware.AuthConnectInterceptor(authulaSessionValidator.ValidateCookieHeader),
		middleware.E2ERunLeaseConnectInterceptor(deps.E2ELeaseManager.Acquire),
		middleware.E2EAuditConnectInterceptor(),
		middleware.LoggingConnectInterceptor(),
		middleware.HumanErrorConnectInterceptor(),
		middleware.ViewerAccessConnectInterceptor(),
		middleware.ErrorNotificationConnectInterceptor(
			deps.TelegramSvc,
			deps.Config.Telegram.ErrorNotifications,
		),
	)

	// Create vanguard services for REST transcoding
	services := createVanguardServices(deps.Servers, interceptors)

	// Create transcoder for REST support (reads google.api.http annotations)
	transcoder, err := vanguard.NewTranscoder(services)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: create vanguard transcoder: %w", op, err)
	}

	if e2eSettings.Enabled {
		e2eHandler, handlerErr := newE2ESignInHandler(
			authulaAuth,
			deps.AuthSvc,
			deps.Pool,
			func(tx pgx.Tx) e2eQueries { return deps.QueriesForTx(tx) },
			e2eSettings,
			envOrDefault("AUTHULA_SECRET", deps.Config.AuthSecretKey),
		)
		if handlerErr != nil {
			return nil, nil, fmt.Errorf("%s: setup e2e sign-in: %w", op, handlerErr)
		}
		mux.Handle(e2eSignInPath, e2eHandler)
	}
	mux.Handle(authulaBasePath+"/", authulaHandler)

	// Register transcoder at root to handle all RPC and REST requests
	mux.Handle("/", transcoder)

	// Register health check
	checker := grpchealth.NewStaticChecker(
		authv1connect.AuthServiceName,
		adminv1connect.AdminServiceName,
		anomalous_pricesv1connect.AnomalousPricesServiceName,
		accelerated_paymentsv1connect.AcceleratedPaymentsServiceName,
		contract_fragmentationv1connect.ContractFragmentationServiceName,
		contract_sum_increasev1connect.ContractSumIncreaseServiceName,
		partnership_intensityv1connect.PartnershipIntensityServiceName,
		super_dumpingv1connect.SuperDumpingServiceName,
		minimal_dumpingv1connect.MinimalDumpingServiceName,
		suspicious_contractsv1connect.SuspiciousContractsServiceName,
		joint_biddersv1connect.JointBiddersServiceName,
		telegramv1connect.TelegramServiceName,
		company_indicatorsv1connect.CompanyIndicatorsServiceName,
		visualizationv1connect.VisualizationServiceName,
		homev1connect.HomeServiceName,
		unload_excelv1connect.UnloadExcelServiceName,
		risk_indicatorsv1connect.RiskIndicatorsServiceName,
	)
	healthPath, healthHandler := grpchealth.NewHandler(checker)
	mux.Handle(healthPath, healthHandler)

	// Register reflection (for grpcurl)
	reflector := grpcreflect.NewStaticReflector(
		authv1connect.AuthServiceName,
		adminv1connect.AdminServiceName,
		anomalous_pricesv1connect.AnomalousPricesServiceName,
		accelerated_paymentsv1connect.AcceleratedPaymentsServiceName,
		contract_fragmentationv1connect.ContractFragmentationServiceName,
		contract_sum_increasev1connect.ContractSumIncreaseServiceName,
		partnership_intensityv1connect.PartnershipIntensityServiceName,
		super_dumpingv1connect.SuperDumpingServiceName,
		minimal_dumpingv1connect.MinimalDumpingServiceName,
		suspicious_contractsv1connect.SuspiciousContractsServiceName,
		joint_biddersv1connect.JointBiddersServiceName,
		telegramv1connect.TelegramServiceName,
		company_indicatorsv1connect.CompanyIndicatorsServiceName,
		visualizationv1connect.VisualizationServiceName,
		homev1connect.HomeServiceName,
		unload_excelv1connect.UnloadExcelServiceName,
		risk_indicatorsv1connect.RiskIndicatorsServiceName,
	)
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
	corsConfig := middleware.ConfigFromEnv(deps.Config)
	handler := middleware.CORSMiddleware(corsConfig)(
		middleware.SecurityHeadersMiddleware(
			middleware.RealIPHTTPMiddleware(middleware.DefaultRealIPConfig())(
				middleware.RequestIDHTTPMiddleware(
					middleware.PublicHTTPCacheMiddleware(deps.Queries)(mux),
				),
			),
		),
	)

	// H2C handler for gRPC support without TLS
	h2cHandler := h2c.NewHandler(handler, &http2.Server{})

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", ConnectPort),
		Handler:           h2cHandler,
		ReadHeaderTimeout: config.HTTPServerReadHeaderTimeout,
		ReadTimeout:       config.HTTPServerReadTimeout,
		WriteTimeout:      config.HTTPServerWriteTimeout,
		IdleTimeout:       config.HTTPServerIdleTimeout,
	}

	listener, serveErrors, err := startHTTPServer(server)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: bind listener: %w", op, err)
	}
	logger.Info(ctx, "Starting Connect server", "op", op, "port", listener.Addr().String())
	return server, serveErrors, nil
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

// createVanguardServices creates vanguard services for all handlers.
// Vanguard provides REST transcoding using google.api.http annotations from proto files.
func createVanguardServices(servers *Servers, opts ...connect.HandlerOption) []*vanguard.Service {
	return []*vanguard.Service{
		// Auth service
		vanguard.NewService(
			authv1connect.NewAuthServiceHandler(servers.Auth, opts...),
		),
		// Admin service
		vanguard.NewService(
			adminv1connect.NewAdminServiceHandler(servers.Admin, opts...),
		),
		// Anomalous prices service
		vanguard.NewService(
			anomalous_pricesv1connect.NewAnomalousPricesServiceHandler(
				servers.AnomalousPrices,
				opts...),
		),
		// Accelerated payments service
		vanguard.NewService(
			accelerated_paymentsv1connect.NewAcceleratedPaymentsServiceHandler(
				servers.Problematic,
				opts...),
		),
		// Contract fragmentation service
		vanguard.NewService(
			contract_fragmentationv1connect.NewContractFragmentationServiceHandler(
				servers.ContractFragmentation,
				opts...),
		),
		// Contract sum increase service
		vanguard.NewService(
			contract_sum_increasev1connect.NewContractSumIncreaseServiceHandler(
				servers.ContractDiff,
				opts...),
		),
		// Partnership intensity service
		vanguard.NewService(
			partnership_intensityv1connect.NewPartnershipIntensityServiceHandler(
				servers.Pair,
				opts...),
		),
		// Super dumping service
		vanguard.NewService(
			super_dumpingv1connect.NewSuperDumpingServiceHandler(servers.Dumping, opts...),
		),
		// Minimal dumping service
		vanguard.NewService(
			minimal_dumpingv1connect.NewMinimalDumpingServiceHandler(
				servers.MinimalDumping,
				opts...),
		),
		// Joint bidders service
		vanguard.NewService(
			joint_biddersv1connect.NewJointBiddersServiceHandler(
				servers.FrequentCobidders,
				opts...),
		),
		// Suspicious contracts service
		vanguard.NewService(
			suspicious_contractsv1connect.NewSuspiciousContractsServiceHandler(
				servers.SuspiciousContracts,
				opts...),
		),
		// Telegram service
		vanguard.NewService(
			telegramv1connect.NewTelegramServiceHandler(servers.Telegram, opts...),
		),
		// Company indicators service
		vanguard.NewService(
			company_indicatorsv1connect.NewCompanyIndicatorsServiceHandler(
				servers.CompanyIndicators,
				opts...),
		),
		// Visualization service
		vanguard.NewService(
			visualizationv1connect.NewVisualizationServiceHandler(servers.Visualization, opts...),
		),
		// Home service
		vanguard.NewService(
			homev1connect.NewHomeServiceHandler(servers.Home, opts...),
		),
		// Unload excel service
		vanguard.NewService(
			unload_excelv1connect.NewUnloadExcelServiceHandler(servers.UnloadExcel, opts...),
		),
		vanguard.NewService(
			risk_indicatorsv1connect.NewRiskIndicatorsServiceHandler(
				servers.RiskIndicators,
				opts...,
			),
		),
	}
}
