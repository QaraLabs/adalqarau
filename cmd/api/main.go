package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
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

func shortHashHandler(w http.ResponseWriter, r *http.Request, _ map[string]string) {
	buildHash := os.Getenv("BUILD_HASH")
	if buildHash == "" {
		buildHash = "development"
	}
	fmt.Fprintln(w, buildHash)
}

func main() {
	ctx := context.Background()
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	logger.InitLogger(cfg.IsLocal)

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer pool.Close()

	runMigrations(dsn)

	go serveSwaggerUI()

	minioClient, err := adapter.NewMinioClient(&cfg.Minio)
	if err != nil {
		log.Fatal().Err(err).Msg("Error creating minio client")
	}
	s3 := adapter.NewAdapter(minioClient)

	pairRepo := pair_repo.NewCustomerSupplierPairRepository(pool)

	problematicContractRepo := problematic_repo.NewProblematicContractRepository(pool)
	monitoringRepo := monitoring_repo.NewMonitoringRepository(pool)
	contractDiffRepo := contract_diff_repo.NewContractDiffRepository(pool)
	customerSupplierRepo := customer_supplier_repo.NewCustomerSupplierRepository(pool)
	authRepo := auth_repo.NewAuthRepository(pool)
	contractRepo := contract_repo.NewContractRepository(pool)
	unloadExcelRepo := unload_excel_repo.NewUnloadExcelRepository(pool)
	dumpingRepo := dumping_repo.NewDumpingContractsRepository(pool)

	contractDiffSvc := contract_diff.NewContractDiffService(contractDiffRepo, customerSupplierRepo)
	pairSvc := pair.NewCustomerSupplierPairService(pairRepo, customerSupplierRepo)
	problematicSvc := problematic.NewProblematicContractService(problematicContractRepo, customerSupplierRepo)
	monitoringSvc := monitoring.NewMonitoringService(monitoringRepo)
	authSvc := auth.NewAuthService(authRepo, cfg.AuthSecretKey)
	contractSvc := contract.NewContractService(contractRepo)
	unloadExcelSvc := unload_excel.NewUnloadExcelService(unloadExcelRepo, contractDiffSvc, pairSvc, problematicSvc, *contractSvc, s3, cfg.Minio)
	dumpingSvc := dumping.NewDumpingContractsService(dumpingRepo, customerSupplierRepo, cfg.Cron.DumpingPercentageThreshold)

	contractDiffServiceServer := contract_diff_impl.NewContractDiffServiceServer(contractDiffSvc)
	pairServiceServer := pair_impl.NewCustomerSupplierPairServiceServer(pairSvc)
	problematicContractServiceServer := problematic_impl.NewProblematicContractServiceServer(problematicSvc)
	monitoringServiceServer := monitoring_impl.NewMonitoringServiceServer(monitoringSvc)
	authServiceServer := auth_impl.NewAuthServiceServer(authSvc)
	unloadExcelServer := unload_excel_impl.NewUnloadExcelServiceServer(unloadExcelSvc)
	dumpingServiceServer := dumping_impl.NewDumpingContractServiceServer(dumpingSvc)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(middleware.AuthInterceptor(authSvc.ValidateToken)),
	)

	pb_contract.RegisterContractDiffServiceServer(grpcServer, contractDiffServiceServer)
	pb_pair.RegisterCustomerSupplierPairServiceServer(grpcServer, pairServiceServer)
	pb_problematic_contract.RegisterProblematicContractServiceServer(grpcServer, problematicContractServiceServer)
	pb_monitoring.RegisterMonitoringServiceServer(grpcServer, monitoringServiceServer)
	pb_auth.RegisterAuthServiceServer(grpcServer, authServiceServer)
	pb_unload_excel.RegisterUnloadExcelServiceServer(grpcServer, unloadExcelServer)
	pb_dumping.RegisterDumpingContractServiceServer(grpcServer, dumpingServiceServer)

	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", grpcPort))
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to listen on port")
	}

	go func() {
		log.Info().Msgf("Starting gRPC server on :%d", grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatal().Err(err).Msg("Failed to serve gRPC server")
		}
	}()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	services := []func(context.Context, *runtime.ServeMux, string, []grpc.DialOption) error{
		pb_contract.RegisterContractDiffServiceHandlerFromEndpoint,
		pb_pair.RegisterCustomerSupplierPairServiceHandlerFromEndpoint,
		pb_problematic_contract.RegisterProblematicContractServiceHandlerFromEndpoint,
		pb_monitoring.RegisterMonitoringServiceHandlerFromEndpoint,
		pb_auth.RegisterAuthServiceHandlerFromEndpoint,
		pb_unload_excel.RegisterUnloadExcelServiceHandlerFromEndpoint,
		pb_dumping.RegisterDumpingContractServiceHandlerFromEndpoint,
	}

	mux.HandlePath("GET", "/short_hash", shortHashHandler)

	for _, register := range services {
		if err := register(ctx, mux, fmt.Sprintf(":%d", grpcPort), opts); err != nil {
			log.Fatal().Err(err).Msg("Failed to register gRPC Gateway handler")
		}
	}

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{},
		AllowOriginFunc:  func(origin string) bool { return true },
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		ExposedHeaders:   []string{"Content-Length"},
		AllowCredentials: true,
	})

	authMiddleware := middleware.AuthHTTPInterceptor(mux, authSvc)

	handler := c.Handler(authMiddleware)

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%d", httpPort),
		Handler: handler,
	}

	go func() {
		log.Info().Msgf("Starting HTTP server on :%d", httpPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Failed to start HTTP server")
		}
	}()

	cancelApp := make(chan os.Signal, 1)
	signal.Notify(cancelApp, os.Interrupt)
	<-cancelApp

	log.Info().Msg("Shutting down servers...")

	grpcServer.GracefulStop()
	ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()

	if err := httpServer.Shutdown(ctxShutdown); err != nil {
		log.Error().Err(err).Msg("HTTP server Shutdown:")
	}

	log.Info().Msg("Servers exited properly")
}

func runMigrations(dsn string) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to open database connection for migrations")
	}
	defer db.Close()

	migrationsDir := os.Getenv("MIGRATION_PATH")
	if migrationsDir == "" {
		migrationsDir = "./migrations"
	}

	if err := goose.Up(db, migrationsDir); err != nil {
		log.Fatal().Err(err).Msg("Failed to run migrations")
	}

	log.Info().Msg("Database migrations applied successfully")
}

func serveSwaggerUI() {
	swaggerDir := "./api/swagger"

	// Custom handler for serving a custom swagger-initializer.js with enhanced configuration
	http.HandleFunc("/swagger/swagger-initializer.js", func(w http.ResponseWriter, r *http.Request) {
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
	})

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

	// Regular static file serving for other assets
	http.Handle("/swagger/", http.StripPrefix("/swagger/", http.FileServer(http.Dir(swaggerDir))))

	log.Info().Msgf("Swagger server running on :%d", swaggerPort)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", swaggerPort), nil); err != nil {
		log.Fatal().Err(err).Msg("Failed to start Swagger server")
	}
}
