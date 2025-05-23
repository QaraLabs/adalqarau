package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"time"

	"github.com/DACA-Project/daca-api/config"
	adapter "github.com/DACA-Project/daca-api/internal/adapter/s3"
	pb_auth "github.com/DACA-Project/daca-api/internal/api/auth"
	pb_contract "github.com/DACA-Project/daca-api/internal/api/contract_diff"
	pb_pair "github.com/DACA-Project/daca-api/internal/api/customer_supplier_pair"
	pb_dumping "github.com/DACA-Project/daca-api/internal/api/dumping_contract"
	pb_monitoring "github.com/DACA-Project/daca-api/internal/api/monitoring"
	pb_problematic_contract "github.com/DACA-Project/daca-api/internal/api/problematic_contract"
	pb_unload_excel "github.com/DACA-Project/daca-api/internal/api/unload_excel"
	auth_impl "github.com/DACA-Project/daca-api/internal/app/auth"
	contract_diff_impl "github.com/DACA-Project/daca-api/internal/app/contract_diff"
	pair_impl "github.com/DACA-Project/daca-api/internal/app/customer_supplier_pair"
	dumping_impl "github.com/DACA-Project/daca-api/internal/app/dumping_contracts"
	monitoring_impl "github.com/DACA-Project/daca-api/internal/app/monitoring"
	problematic_impl "github.com/DACA-Project/daca-api/internal/app/problematic_contracts"
	unload_excel_impl "github.com/DACA-Project/daca-api/internal/app/unload_excel"
	"github.com/DACA-Project/daca-api/internal/middleware"
	auth_repo "github.com/DACA-Project/daca-api/internal/repository/auth"
	contract_repo "github.com/DACA-Project/daca-api/internal/repository/contract"
	contract_diff_repo "github.com/DACA-Project/daca-api/internal/repository/contract_diff"
	customer_supplier_repo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier"
	pair_repo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier_pair"
	dumping_repo "github.com/DACA-Project/daca-api/internal/repository/dumping_contracts"
	monitoring_repo "github.com/DACA-Project/daca-api/internal/repository/monitoring"
	problematic_repo "github.com/DACA-Project/daca-api/internal/repository/problematic_contracts"
	unload_excel_repo "github.com/DACA-Project/daca-api/internal/repository/unload_excel"
	"github.com/DACA-Project/daca-api/internal/service/auth"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff"
	pair "github.com/DACA-Project/daca-api/internal/service/customer_supplier_pair"
	dumping "github.com/DACA-Project/daca-api/internal/service/dumping_contracts"
	monitoring "github.com/DACA-Project/daca-api/internal/service/monitoring"
	problematic "github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
	"github.com/DACA-Project/daca-api/internal/service/unload_excel"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/rs/cors"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

const (
	httpPort    = 7000
	grpcPort    = 7002
	swaggerPort = 7003
)

const (
	serverShutdownTimeout = 5 * time.Second
)

func shortHashHandler(w http.ResponseWriter, _ *http.Request, _ map[string]string) {
	buildHash := os.Getenv("BUILD_HASH")
	if buildHash == "" {
		buildHash = "development"
	}
	fmt.Fprintln(w, buildHash)
}

func main() {
	cfg := initializeApp()
	pool := setupDatabase(*cfg)
	defer pool.Close()

	deps := setupDependencies(*cfg, pool)
	grpcServer := setupGRPCServer(deps)
	httpServer := setupHTTPServer(deps)

	shutdownServers(grpcServer, httpServer)
}

func runMigrations(dsn string) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Error().Err(err).Msg("Failed to open database connection for migrations")
		return
	}
	defer db.Close()

	migrationsDir := os.Getenv("MIGRATION_PATH")
	if migrationsDir == "" {
		migrationsDir = "./migrations"
	}

	if err = goose.Up(db, migrationsDir); err != nil {
		log.Error().Err(err).Msg("Failed to run migrations")
		return
	}

	log.Info().Msg("Database migrations applied successfully")
}

func serveSwaggerUI() {
	swaggerDir := "./api/swagger"

	// Custom handler for serving a custom swagger-initializer.js with enhanced configuration
	http.HandleFunc(
		"/swagger/swagger-initializer.js",
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/javascript")

			// Enhanced swagger initializer with better UI options
			initializerJS := `window.onload = function() {
  window.ui = SwaggerUIBundle({
    urls: [
      { url: "/swagger/openapi.yaml", name: "DACA API" }
    ],
    dom_id: '#swagger-ui',
    deepLinking: true,
    displayRequestDuration: true,
    defaultModelsExpandDepth: 3,
    defaultModelExpandDepth: 3,
    filter: true,
    showExtensions: true,
    showCommonExtensions: true,
    tryItOutEnabled: true,
    operationsSorter: "alpha",
    tagsSorter: "alpha",
    persistAuthorization: true,
    presets: [
      SwaggerUIBundle.presets.apis,
      SwaggerUIStandalonePreset
    ],
    plugins: [
      SwaggerUIBundle.plugins.DownloadUrl
    ],
    layout: "StandaloneLayout",
    docExpansion: "list",
    syntaxHighlight: {
      activate: true,
      theme: "agate"
    }
  });
};`

			fmt.Fprint(w, initializerJS)
		},
	)

	// Custom handler for serving a custom index.html with better styling
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Serve default index.html for the root path
		if r.URL.Path != "/" {
			http.FileServer(http.Dir(filepath.Join(swaggerDir, "ui"))).ServeHTTP(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/html")
		indexHTML := `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <title>DACA API Documentation</title>
  <link rel="stylesheet" type="text/css" href="/swagger/ui/swagger-ui.css" />
  <link rel="icon" type="image/png" href="/swagger/ui/favicon-32x32.png" sizes="32x32" />
  <link rel="icon" type="image/png" href="/swagger/ui/favicon-16x16.png" sizes="16x16" />
  <style>
    html { box-sizing: border-box; overflow: -moz-scrollbars-vertical; overflow-y: scroll; }
    *, *:before, *:after { box-sizing: inherit; }
    body { margin: 0; padding: 0; }
    .swagger-ui .topbar { background-color: #1f69c0; }
    .swagger-ui .info h2.title { font-weight: bold; }
    .swagger-ui .scheme-container { background-color: #f2f2f2; box-shadow: 0 1px 2px 0 rgba(0,0,0,.15); }
    .swagger-ui .btn.authorize { background-color: #1f69c0; }
    .swagger-ui .opblock.opblock-get { background: rgba(97,175,254,.1); }
    .swagger-ui .opblock.opblock-post { background: rgba(73,204,144,.1); }
    .swagger-ui .opblock.opblock-put { background: rgba(252,161,48,.1); }
    .swagger-ui .opblock.opblock-delete { background: rgba(249,62,62,.1); }
  </style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="/swagger/ui/swagger-ui-bundle.js"></script>
  <script src="/swagger/ui/swagger-ui-standalone-preset.js"></script>
  <script src="/swagger/swagger-initializer.js"></script>
</body>
</html>`

		fmt.Fprint(w, indexHTML)
	})

	http.Handle("/swagger/", http.StripPrefix("/swagger/", http.FileServer(http.Dir(swaggerDir))))

	log.Info().Msgf("Swagger server running on :%d", swaggerPort)
	swaggerServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", swaggerPort),
		Handler:           nil,
		ReadHeaderTimeout: config.HTTPServerReadHeaderTimeout,
		ReadTimeout:       config.HTTPServerReadTimeout,
		WriteTimeout:      config.HTTPServerWriteTimeout,
		IdleTimeout:       config.HTTPServerIdleTimeout,
	}

	if err := swaggerServer.ListenAndServe(); err != nil {
		log.Error().Err(err).Msg("Failed to start Swagger server")
		return
	}
}

// Dependencies holds all the application dependencies
type Dependencies struct {
	Services *Services
	Servers  *Servers
	AuthSvc  *auth.Service
	Mux      *runtime.ServeMux
	CTX      context.Context
	Cancel   context.CancelFunc
}

type Services struct {
	ContractDiff *contract_diff.Service
	Pair         *pair.Service
	Problematic  *problematic.Service
	Monitoring   *monitoring.Service
	Auth         *auth.Service
	Contract     *contract.Service
	UnloadExcel  *unload_excel.Service
	Dumping      *dumping.Service
}

type Servers struct {
	ContractDiff *contract_diff_impl.Implementation
	Pair         *pair_impl.Implementation
	Problematic  *problematic_impl.Implementation
	Monitoring   *monitoring_impl.Implementation
	Auth         *auth_impl.Implementation
	UnloadExcel  *unload_excel_impl.Implementation
	Dumping      *dumping_impl.Implementation
}

func initializeApp() *config.Config {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Error().Err(err).Msg("Failed to load configuration")
		os.Exit(1)
	}

	logger.InitLogger(cfg.IsLocal)
	go serveSwaggerUI()

	return cfg
}

func setupDatabase(cfg config.Config) *pgxpool.Pool {
	ctx := context.Background()
	hostPort := net.JoinHostPort(cfg.Database.Host, strconv.Itoa(cfg.Database.Port))
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, hostPort, cfg.Database.DBName)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Error().Err(err).Msg("Failed to connect to database")
		os.Exit(1)
	}

	runMigrations(dsn)
	return pool
}

func setupDependencies(cfg config.Config, pool *pgxpool.Pool) *Dependencies {
	minioClient, err := adapter.NewMinioClient(&cfg.Minio)
	if err != nil {
		log.Error().Err(err).Msg("Error creating minio client")
		os.Exit(1)
	}
	s3 := adapter.NewAdapter(minioClient)

	repos := setupRepositories(pool)
	services := setupServices(cfg, repos, s3)
	servers := setupServiceServers(services)

	ctx, cancel := context.WithCancel(context.Background())
	mux := setupHTTPMux(ctx, services.Auth)

	return &Dependencies{
		Services: services,
		Servers:  servers,
		AuthSvc:  services.Auth,
		Mux:      mux,
		CTX:      ctx,
		Cancel:   cancel,
	}
}

func setupRepositories(pool *pgxpool.Pool) struct {
	Pair                *pair_repo.Repository
	ProblematicContract *problematic_repo.Repository
	Monitoring          *monitoring_repo.Repository
	ContractDiff        *contract_diff_repo.Repository
	CustomerSupplier    *customer_supplier_repo.Repository
	Auth                *auth_repo.Repository
	Contract            *contract_repo.Repository
	UnloadExcel         *unload_excel_repo.Repository
	Dumping             *dumping_repo.Repository
} {
	return struct {
		Pair                *pair_repo.Repository
		ProblematicContract *problematic_repo.Repository
		Monitoring          *monitoring_repo.Repository
		ContractDiff        *contract_diff_repo.Repository
		CustomerSupplier    *customer_supplier_repo.Repository
		Auth                *auth_repo.Repository
		Contract            *contract_repo.Repository
		UnloadExcel         *unload_excel_repo.Repository
		Dumping             *dumping_repo.Repository
	}{
		Pair:                pair_repo.NewCustomerSupplierPairRepository(pool),
		ProblematicContract: problematic_repo.NewProblematicContractRepository(pool),
		Monitoring:          monitoring_repo.NewMonitoringRepository(pool),
		ContractDiff:        contract_diff_repo.NewContractDiffRepository(pool),
		CustomerSupplier:    customer_supplier_repo.NewCustomerSupplierRepository(pool),
		Auth:                auth_repo.NewAuthRepository(pool),
		Contract:            contract_repo.NewContractRepository(pool),
		UnloadExcel:         unload_excel_repo.NewUnloadExcelRepository(pool),
		Dumping:             dumping_repo.NewDumpingContractsRepository(pool),
	}
}

func setupServices(cfg config.Config, repos struct {
	Pair                *pair_repo.Repository
	ProblematicContract *problematic_repo.Repository
	Monitoring          *monitoring_repo.Repository
	ContractDiff        *contract_diff_repo.Repository
	CustomerSupplier    *customer_supplier_repo.Repository
	Auth                *auth_repo.Repository
	Contract            *contract_repo.Repository
	UnloadExcel         *unload_excel_repo.Repository
	Dumping             *dumping_repo.Repository
}, s3 *adapter.Adapter) *Services {
	contractDiffSvc := contract_diff.NewContractDiffService(
		repos.ContractDiff,
		repos.CustomerSupplier,
	)
	pairSvc := pair.NewCustomerSupplierPairService(repos.Pair, repos.CustomerSupplier)
	problematicSvc := problematic.NewProblematicContractService(
		repos.ProblematicContract,
		repos.CustomerSupplier,
	)
	monitoringSvc := monitoring.NewMonitoringService(repos.Monitoring)
	authSvc := auth.NewAuthService(repos.Auth, cfg.AuthSecretKey)
	contractSvc := contract.NewContractService(repos.Contract)
	unloadExcelSvc := unload_excel.NewUnloadExcelService(
		repos.UnloadExcel,
		contractDiffSvc,
		pairSvc,
		problematicSvc,
		*contractSvc,
		s3,
		cfg.Minio,
	)
	dumpingSvc := dumping.NewDumpingContractsService(
		repos.Dumping,
		repos.CustomerSupplier,
		cfg.Cron.DumpingPercentageThreshold,
	)

	return &Services{
		ContractDiff: contractDiffSvc,
		Pair:         pairSvc,
		Problematic:  problematicSvc,
		Monitoring:   monitoringSvc,
		Auth:         authSvc,
		Contract:     contractSvc,
		UnloadExcel:  unloadExcelSvc,
		Dumping:      dumpingSvc,
	}
}

func setupServiceServers(services *Services) *Servers {
	return &Servers{
		ContractDiff: contract_diff_impl.NewContractDiffServiceServer(services.ContractDiff),
		Pair:         pair_impl.NewCustomerSupplierPairServiceServer(services.Pair),
		Problematic:  problematic_impl.NewProblematicContractServiceServer(services.Problematic),
		Monitoring:   monitoring_impl.NewMonitoringServiceServer(services.Monitoring),
		Auth:         auth_impl.NewAuthServiceServer(services.Auth),
		UnloadExcel:  unload_excel_impl.NewUnloadExcelServiceServer(services.UnloadExcel),
		Dumping:      dumping_impl.NewDumpingContractServiceServer(services.Dumping),
	}
}

func setupGRPCServer(deps *Dependencies) *grpc.Server {
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(middleware.AuthInterceptor(deps.AuthSvc.ValidateToken)),
	)

	registerGRPCServices(grpcServer, deps.Servers)
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", grpcPort))
	if err != nil {
		log.Error().Err(err).Msg("Failed to listen on port")
		os.Exit(1)
	}

	go func() {
		log.Info().Msgf("Starting gRPC server on :%d", grpcPort)
		if err = grpcServer.Serve(lis); err != nil {
			log.Error().Err(err).Msg("Failed to serve gRPC server")
		}
	}()

	return grpcServer
}

func registerGRPCServices(grpcServer *grpc.Server, servers *Servers) {
	pb_contract.RegisterContractDiffServiceServer(grpcServer, servers.ContractDiff)
	pb_pair.RegisterCustomerSupplierPairServiceServer(grpcServer, servers.Pair)
	pb_problematic_contract.RegisterProblematicContractServiceServer(
		grpcServer,
		servers.Problematic,
	)
	pb_monitoring.RegisterMonitoringServiceServer(grpcServer, servers.Monitoring)
	pb_auth.RegisterAuthServiceServer(grpcServer, servers.Auth)
	pb_unload_excel.RegisterUnloadExcelServiceServer(grpcServer, servers.UnloadExcel)
	pb_dumping.RegisterDumpingContractServiceServer(grpcServer, servers.Dumping)
}

func setupHTTPMux(ctx context.Context, authSvc *auth.Service) *runtime.ServeMux {
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	err := mux.HandlePath("GET", "/short_hash", shortHashHandler)
	if err != nil {
		log.Error().Err(err).Msg("Failed to register short hash handler")
		os.Exit(1)
	}

	registerHTTPServices(ctx, mux, opts)
	return mux
}

func registerHTTPServices(ctx context.Context, mux *runtime.ServeMux, opts []grpc.DialOption) {
	services := []func(context.Context, *runtime.ServeMux, string, []grpc.DialOption) error{
		pb_contract.RegisterContractDiffServiceHandlerFromEndpoint,
		pb_pair.RegisterCustomerSupplierPairServiceHandlerFromEndpoint,
		pb_problematic_contract.RegisterProblematicContractServiceHandlerFromEndpoint,
		pb_monitoring.RegisterMonitoringServiceHandlerFromEndpoint,
		pb_auth.RegisterAuthServiceHandlerFromEndpoint,
		pb_unload_excel.RegisterUnloadExcelServiceHandlerFromEndpoint,
		pb_dumping.RegisterDumpingContractServiceHandlerFromEndpoint,
	}

	for _, register := range services {
		if err := register(ctx, mux, fmt.Sprintf(":%d", grpcPort), opts); err != nil {
			log.Error().Err(err).Msg("Failed to register gRPC Gateway handler")
			os.Exit(1)
		}
	}
}

func setupHTTPServer(deps *Dependencies) *http.Server {
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{},
		AllowOriginFunc:  func(_ string) bool { return true },
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		ExposedHeaders:   []string{"Content-Length"},
		AllowCredentials: true,
	})

	authMiddleware := middleware.AuthHTTPInterceptor(deps.Mux, deps.AuthSvc)
	handler := c.Handler(authMiddleware)

	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", httpPort),
		Handler:           handler,
		ReadHeaderTimeout: config.HTTPServerReadHeaderTimeout,
		ReadTimeout:       config.HTTPServerReadTimeout,
		WriteTimeout:      config.HTTPServerWriteTimeout,
		IdleTimeout:       config.HTTPServerIdleTimeout,
	}

	go func() {
		log.Info().Msgf("Starting HTTP server on :%d", httpPort)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error().Err(err).Msg("Failed to start HTTP server")
		}
	}()

	return httpServer
}

func shutdownServers(grpcServer *grpc.Server, httpServer *http.Server) {
	cancelApp := make(chan os.Signal, 1)
	signal.Notify(cancelApp, os.Interrupt)
	<-cancelApp

	log.Info().Msg("Shutting down servers...")

	grpcServer.GracefulStop()
	ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), serverShutdownTimeout)
	defer cancelShutdown()

	if err := httpServer.Shutdown(ctxShutdown); err != nil {
		log.Error().Err(err).Msg("HTTP server Shutdown:")
	}

	log.Info().Msg("Servers exited properly")
}
