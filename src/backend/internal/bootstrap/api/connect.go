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

	"github.com/QaraLabs/adalqarau/src/backend/config"
	telegrambotadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/telegrambot"
	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/active_tenders/v1/active_tendersv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/admin/v1/adminv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1/authv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1/company_indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/home/v1/homev1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1/suspicious_contractsv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/telegram/v1/telegramv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1/unload_excelv1connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1/visualizationv1connect"
	telegrambotsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/telegram_bot"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const ConnectPort = 7000

// SetupConnectServer creates and configures the Connect server.
func SetupConnectServer(ctx context.Context, deps *Dependencies) (*http.Server, <-chan error, error) {
	const op = "internal.SetupConnectServer"

	mux := http.NewServeMux()
	var bot *telegrambotsvc.Service
	if deps.Config.Telegram.WebhookUrl != "" || deps.Config.Telegram.WebhookSecret != "" {
		botAPI := telegrambotadapter.NewClient(deps.Config.Telegram.Token)
		bot = telegrambotsvc.New(botAPI, deps.TelegramSvc)
		mux.Handle(
			telegrambotsvc.WebhookPath,
			telegrambotadapter.NewWebhookHandler(deps.Config.Telegram.WebhookSecret, bot),
		)
	}
	latencyPolicies, err := rpcLatencyInventory()
	if err != nil {
		return nil, nil, fmt.Errorf("%s: validate RPC latency inventory: %w", op, err)
	}

	authulaHandler, authulaAuth, err := setupAuthulaHandler(*deps.Config, deps.AuthSvc)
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
		middleware.RequestIDConnectInterceptor(),
		middleware.AuthConnectInterceptor(authulaJWTValidator.ValidateToken),
		middleware.ParticipantAuthorizationConnectInterceptor(),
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
	handler := connectHTTPHandler(*deps.Config, mux)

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
		logger.Info(ctx, "Telegram webhook configured", "op", op)
	}
	logger.Info(ctx, "Starting Connect server", "op", op, "port", listener.Addr().String())
	return server, serveErrors, nil
}

func connectHTTPHandler(
	cfg config.Config,
	next http.Handler,
) http.Handler {
	corsConfig := middleware.ConfigFromEnv(&cfg)
	return middleware.CORSMiddleware(corsConfig)(
		middleware.SecurityHeadersMiddleware(
			middleware.RealIPHTTPMiddleware(middleware.DefaultRealIPConfig())(
				middleware.RequestIDHTTPMiddleware(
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

type vanguardServiceFactory func(*Servers, []connect.HandlerOption) *vanguard.Service

type vanguardServiceRegistration struct {
	name    string
	factory vanguardServiceFactory
}

var _vanguardServiceRegistrations = []vanguardServiceRegistration{
	{name: active_tendersv1connect.ActiveTendersServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(active_tendersv1connect.NewActiveTendersServiceHandler(s.ActiveTenders, opts...))
	}},
	{name: authv1connect.AuthServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(authv1connect.NewAuthServiceHandler(s.Auth, opts...))
	}},
	{name: adminv1connect.AdminServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(adminv1connect.NewAdminServiceHandler(s.Admin, opts...))
	}},
	{name: indicatorsv1connect.AnomalousPricesServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewAnomalousPricesServiceHandler(s.AnomalousPrices, opts...))
	}},
	{name: indicatorsv1connect.AcceleratedPaymentsServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewAcceleratedPaymentsServiceHandler(s.Problematic, opts...))
	}},
	{name: indicatorsv1connect.ContractFragmentationServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewContractFragmentationServiceHandler(s.ContractFragmentation, opts...))
	}},
	{name: indicatorsv1connect.ContractSumIncreaseServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewContractSumIncreaseServiceHandler(s.ContractDiff, opts...))
	}},
	{name: indicatorsv1connect.PartnershipIntensityServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewPartnershipIntensityServiceHandler(s.Pair, opts...))
	}},
	{name: indicatorsv1connect.SuperDumpingServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewSuperDumpingServiceHandler(s.Dumping, opts...))
	}},
	{name: indicatorsv1connect.MinimalDumpingServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewMinimalDumpingServiceHandler(s.MinimalDumping, opts...))
	}},
	{name: indicatorsv1connect.JointBiddersServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewJointBiddersServiceHandler(s.FrequentCobidders, opts...))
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
	{name: indicatorsv1connect.SeasonalYearEndSpikeServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewSeasonalYearEndSpikeServiceHandler(s.SeasonalYearEndSpike, opts...))
	}},
	{name: indicatorsv1connect.DuplicatePlanCostsServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewDuplicatePlanCostsServiceHandler(s.DuplicatePlanCosts, opts...))
	}},
	{name: indicatorsv1connect.UnitQuantityAnomaliesServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewUnitQuantityAnomaliesServiceHandler(s.UnitQuantityAnomalies, opts...))
	}},
	{name: indicatorsv1connect.DirectAwardConcentrationServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewDirectAwardConcentrationServiceHandler(s.DirectAwardConcentration, opts...))
	}},
	{name: indicatorsv1connect.RepeatedNeedServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewRepeatedNeedServiceHandler(s.RepeatedNeed, opts...))
	}},
	{name: indicatorsv1connect.MultiSupplierFragmentationServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewMultiSupplierFragmentationServiceHandler(s.MultiSupplierFragmentation, opts...))
	}},
	{name: indicatorsv1connect.PaymentWithoutActServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewPaymentWithoutActServiceHandler(s.PaymentWithoutAct, opts...))
	}},
	{name: indicatorsv1connect.SharedSupplierContactsServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewSharedSupplierContactsServiceHandler(s.SharedSupplierContacts, opts...))
	}},
	{name: indicatorsv1connect.AnomalousPrepaymentServiceName, factory: func(s *Servers, opts []connect.HandlerOption) *vanguard.Service {
		return vanguard.NewService(indicatorsv1connect.NewAnomalousPrepaymentServiceHandler(s.AnomalousPrepayment, opts...))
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
