package api

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"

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
	latencyPolicies, err := rpcLatencyInventory()
	if err != nil {
		return nil, nil, fmt.Errorf("%s: validate RPC latency inventory: %w", op, err)
	}

	authulaHandler, authulaAuth, err := setupAuthulaHandler(*deps.Config)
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
	authulaJWTValidator, err := NewAuthulaJWTValidator(authulaAuth, deps.AuthSvc, e2eSettings)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: setup JWT validation: %w", op, err)
	}
	googleAuthenticator, err := newGoogleAuthenticator(
		authulaAuth,
		deps.AuthSvc,
		os.Getenv("GOOGLE_CLIENT_ID"),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: setup Google sign-in: %w", op, err)
	}
	deps.Servers.Auth.WithGoogleSignIn(googleAuthenticator.SignIn)

	// Create interceptors chain
	interceptors := connect.WithInterceptors(
		middleware.ServerTimingConnectInterceptor(rpcSLOClassifier(latencyPolicies)),
		middleware.RequestIDConnectInterceptor(),
		middleware.AuthConnectInterceptor(authulaJWTValidator.ValidateToken),
		middleware.E2ERunLeaseConnectInterceptor(deps.E2ELeaseManager.Acquire),
		middleware.E2EAuditConnectInterceptor(),
		middleware.LoggingConnectInterceptor(),
		middleware.HumanErrorConnectInterceptor(),
		middleware.AdminAuthorizationConnectInterceptor(),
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
	handler := connectHTTPHandler(*deps.Config, deps.Queries, mux)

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

func connectHTTPHandler(
	cfg config.Config,
	queries middleware.PublicHTTPCacheQueries,
	next http.Handler,
) http.Handler {
	corsConfig := middleware.ConfigFromEnv(&cfg)
	return middleware.CORSMiddleware(corsConfig)(
		middleware.SecurityHeadersMiddleware(
			middleware.RealIPHTTPMiddleware(middleware.DefaultRealIPConfig())(
				middleware.RequestIDHTTPMiddleware(
					middleware.ServerTimingHTTPMiddleware(
						httpSLOClassifier(_nonUnaryLatencyInventory),
					)(middleware.PublicHTTPCacheMiddleware(queries)(next)),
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

type vanguardServiceFactory func(*Servers, []connect.HandlerOption) *vanguard.Service

type vanguardServiceRegistration struct {
	name    string
	factory vanguardServiceFactory
}

var _vanguardServiceRegistrations = []vanguardServiceRegistration{
	{name: authv1connect.AuthServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(authv1connect.NewAuthServiceHandler(s.Auth, opts...))
	}},
	{name: adminv1connect.AdminServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(adminv1connect.NewAdminServiceHandler(s.Admin, opts...))
	}},
	{name: anomalous_pricesv1connect.AnomalousPricesServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(anomalous_pricesv1connect.NewAnomalousPricesServiceHandler(s.AnomalousPrices, opts...))
	}},
	{name: accelerated_paymentsv1connect.AcceleratedPaymentsServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(accelerated_paymentsv1connect.NewAcceleratedPaymentsServiceHandler(s.Problematic, opts...))
	}},
	{name: contract_fragmentationv1connect.ContractFragmentationServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(contract_fragmentationv1connect.NewContractFragmentationServiceHandler(s.ContractFragmentation, opts...))
	}},
	{name: contract_sum_increasev1connect.ContractSumIncreaseServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(contract_sum_increasev1connect.NewContractSumIncreaseServiceHandler(s.ContractDiff, opts...))
	}},
	{name: partnership_intensityv1connect.PartnershipIntensityServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(partnership_intensityv1connect.NewPartnershipIntensityServiceHandler(s.Pair, opts...))
	}},
	{name: super_dumpingv1connect.SuperDumpingServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(super_dumpingv1connect.NewSuperDumpingServiceHandler(s.Dumping, opts...))
	}},
	{name: minimal_dumpingv1connect.MinimalDumpingServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(minimal_dumpingv1connect.NewMinimalDumpingServiceHandler(s.MinimalDumping, opts...))
	}},
	{name: joint_biddersv1connect.JointBiddersServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(joint_biddersv1connect.NewJointBiddersServiceHandler(s.FrequentCobidders, opts...))
	}},
	{name: suspicious_contractsv1connect.SuspiciousContractsServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(suspicious_contractsv1connect.NewSuspiciousContractsServiceHandler(s.SuspiciousContracts, opts...))
	}},
	{name: telegramv1connect.TelegramServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(telegramv1connect.NewTelegramServiceHandler(s.Telegram, opts...))
	}},
	{name: company_indicatorsv1connect.CompanyIndicatorsServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(company_indicatorsv1connect.NewCompanyIndicatorsServiceHandler(s.CompanyIndicators, opts...))
	}},
	{name: visualizationv1connect.VisualizationServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(visualizationv1connect.NewVisualizationServiceHandler(s.Visualization, opts...))
	}},
	{name: homev1connect.HomeServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(homev1connect.NewHomeServiceHandler(s.Home, opts...))
	}},
	{name: unload_excelv1connect.UnloadExcelServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(unload_excelv1connect.NewUnloadExcelServiceHandler(s.UnloadExcel, opts...))
	}},
	{name: risk_indicatorsv1connect.RiskIndicatorsServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(risk_indicatorsv1connect.NewRiskIndicatorsServiceHandler(s.RiskIndicators, opts...))
	}},
}

func createVanguardServices(servers *Servers, opts ...connect.HandlerOption) []*vanguard.Service {
	services := make([]*vanguard.Service, 0, len(_vanguardServiceRegistrations))
	for _, registration := range _vanguardServiceRegistrations {
		services = append(services, registration.factory(servers, opts))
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
