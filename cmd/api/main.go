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

	"google.golang.org/grpc/reflection"

	"github.com/DACA-Project/daca-api/config"
	pb_auth "github.com/DACA-Project/daca-api/internal/api/auth"
	pb_contract "github.com/DACA-Project/daca-api/internal/api/contract_diff"
	pb_pair "github.com/DACA-Project/daca-api/internal/api/customer_supplier_pair"
	pb_monitoring "github.com/DACA-Project/daca-api/internal/api/monitoring"
	pb_problematic_contract "github.com/DACA-Project/daca-api/internal/api/problematic_contract"
	pb_unload_excel "github.com/DACA-Project/daca-api/internal/api/unload_excel"
	auth_impl "github.com/DACA-Project/daca-api/internal/app/auth"
	contract_diff_impl "github.com/DACA-Project/daca-api/internal/app/contract_diff"
	pair_impl "github.com/DACA-Project/daca-api/internal/app/customer_supplier_pair"
	monitoring_impl "github.com/DACA-Project/daca-api/internal/app/monitoring"
	problematic_impl "github.com/DACA-Project/daca-api/internal/app/problematic_contracts"
	unload_excel_impl "github.com/DACA-Project/daca-api/internal/app/unload_excel"
	"github.com/DACA-Project/daca-api/internal/middleware"
	auth_repo "github.com/DACA-Project/daca-api/internal/repository/auth"
	contract_diff_repo "github.com/DACA-Project/daca-api/internal/repository/contract_diff"
	customer_supplier_repo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier"
	pair_repo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier_pair"
	monitoring_repo "github.com/DACA-Project/daca-api/internal/repository/monitoring"
	problematic_repo "github.com/DACA-Project/daca-api/internal/repository/problematic_contracts"
	unload_excel_repo "github.com/DACA-Project/daca-api/internal/repository/unload_excel"
	"github.com/DACA-Project/daca-api/internal/service/auth"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff"
	pair "github.com/DACA-Project/daca-api/internal/service/customer_supplier_pair"
	monitoring "github.com/DACA-Project/daca-api/internal/service/monitoring"
	problematic "github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
	"github.com/DACA-Project/daca-api/internal/service/unload_excel"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	httpPort    = 7000
	grpcPort    = 7002
	swaggerPort = 7003
)

func init() {
	log.SetFormatter(&log.JSONFormatter{})
	log.SetLevel(log.InfoLevel)
}

func runMigrations(dbConn *sql.DB) {
	migrationsDir := os.Getenv("MIGRATION_PATH")
	if migrationsDir == "" {
		migrationsDir = "./migrations"
	}
	if err := goose.Up(dbConn, migrationsDir); err != nil {
		log.WithError(err).Fatal("Failed to run migrations")
	}
	log.Info("Database migrations applied successfully")
}

func serveSwaggerUI() {
	swaggerDir := "./api/swagger"

	http.Handle("/swagger/", http.StripPrefix("/swagger/", http.FileServer(http.Dir(filepath.Join(swaggerDir, "api")))))

	http.Handle("/", http.FileServer(http.Dir(filepath.Join(swaggerDir, "ui"))))

	log.Infof("Swagger server running on :%d", swaggerPort)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", swaggerPort), nil); err != nil {
		log.WithError(err).Fatal("Failed to start Swagger server")
	}
}

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.WithError(err).Fatal("Failed to load configuration")
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)
	dbConn, err := sql.Open("postgres", dsn)
	if err != nil {
		log.WithError(err).Fatal("Failed to connect to database")
	}
	defer dbConn.Close()

	runMigrations(dbConn)

	go serveSwaggerUI()

	pairRepo := pair_repo.NewCustomerSupplierPairRepository(dbConn)
	problematicContractRepo := problematic_repo.NewProblematicContractRepository(dbConn)
	monitoringRepo := monitoring_repo.NewMonitoringRepository(dbConn)
	contractDiffRepo := contract_diff_repo.NewContractDiffRepository(dbConn)
	customerSupplierRepo := customer_supplier_repo.NewCustomerSupplierRepository(dbConn)
	authRepo := auth_repo.NewAuthRepository(dbConn)
	unloadExcelRepo := unload_excel_repo.NewUnloadExcelRepository(dbConn)

	contractDiffSvc := contract_diff.NewContractDiffService(contractDiffRepo, customerSupplierRepo)
	pairSvc := pair.NewCustomerSupplierPairService(pairRepo, customerSupplierRepo)
	problematicSvc := problematic.NewProblematicContractService(problematicContractRepo, customerSupplierRepo)
	monitoringSvc := monitoring.NewMonitoringService(monitoringRepo)
	authSvc := auth.NewAuthService(authRepo, cfg.AuthSecretKey)
	unloadExcelSvc := unload_excel.NewUnloadExcelService(unloadExcelRepo, nil, nil, nil, nil)

	contractDiffServiceServer := contract_diff_impl.NewContractDiffServiceServer(contractDiffSvc)
	pairServiceServer := pair_impl.NewCustomerSupplierPairServiceServer(pairSvc)
	problematicContractServiceServer := problematic_impl.NewProblematicContractServiceServer(problematicSvc)
	monitoringServiceServer := monitoring_impl.NewMonitoringServiceServer(monitoringSvc)
	authServiceServer := auth_impl.NewAuthServiceServer(authSvc)
	unloadExcelServer := unload_excel_impl.NewUnloadExcelServiceServer(unloadExcelSvc)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(middleware.AuthInterceptor(authSvc.ValidateToken)),
	)

	pb_contract.RegisterContractDiffServiceServer(grpcServer, contractDiffServiceServer)
	pb_pair.RegisterCustomerSupplierPairServiceServer(grpcServer, pairServiceServer)
	pb_problematic_contract.RegisterProblematicContractServiceServer(grpcServer, problematicContractServiceServer)
	pb_monitoring.RegisterMonitoringServiceServer(grpcServer, monitoringServiceServer)
	pb_auth.RegisterAuthServiceServer(grpcServer, authServiceServer)
	pb_unload_excel.RegisterUnloadExcelServiceServer(grpcServer, unloadExcelServer)

	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", grpcPort))
	if err != nil {
		log.WithError(err).Fatal("Failed to listen on port")
	}

	go func() {
		log.Infof("Starting gRPC server on :%d", grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.WithError(err).Fatal("Failed to serve gRPC server")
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
	}

	for _, register := range services {
		if err := register(ctx, mux, fmt.Sprintf(":%d", grpcPort), opts); err != nil {
			log.WithError(err).Fatal("Failed to register gRPC Gateway handler")
		}
	}

	allowedOrigins := map[string]bool{
		"http://localhost:5173":           true,
		"http://localhost:4173":           true,
		"http://localhost:7001":           true,
		"https://daca-old.romanv.dev":     true,
		"https://daca.romanv.dev":         true,
		"https://daca-api.romanv.dev/":    true,
		"https://swagger.daca.romanv.dev": true,
		"https://main.daca-fe.pages.dev":  true,
		"https://daca-fe.pages.dev":       true,
		"https://*.daca-fe.pages.dev":     true,
	}

	corsMiddleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if allowedOrigins[origin] {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
				w.Header().Set("Access-Control-Expose-Headers", "Content-Length")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}

	authMiddleware := middleware.AuthHTTPInterceptor(corsMiddleware(mux), authSvc)
	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%d", httpPort),
		Handler: authMiddleware,
	}

	go func() {
		log.Infof("Starting HTTP server on :%d", httpPort)
		muxWithCustomHandlers := http.NewServeMux()

		muxWithCustomHandlers.Handle("/", corsMiddleware(mux))

		muxWithCustomHandlers.HandleFunc("/v1/customer_supplier_pair/download", func(w http.ResponseWriter, r *http.Request) {
			pair_impl.HandleDownloadCustomerSupplierPairs(w, r, grpcPort)
		})
		muxWithCustomHandlers.HandleFunc("/v1/contract_diff/download", func(w http.ResponseWriter, r *http.Request) {
			contract_diff_impl.HandleDownloadContractDiffs(w, r, grpcPort)
		})

		muxWithCustomHandlers.HandleFunc("/v1/problematic_contract/download", func(w http.ResponseWriter, r *http.Request) {
			problematic_impl.HandleDownloadProblematicContract(w, r, grpcPort)
		})

		httpServer := &http.Server{
			Addr:    fmt.Sprintf(":%d", httpPort),
			Handler: muxWithCustomHandlers,
		}

		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.WithError(err).Fatal("Failed to start HTTP server")
		}
	}()

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c

	log.Info("Shutting down servers...")

	grpcServer.GracefulStop()
	ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()

	if err := httpServer.Shutdown(ctxShutdown); err != nil {
		log.WithError(err).Error("HTTP server Shutdown:")
	}

	log.Info("Servers exited properly")
}
