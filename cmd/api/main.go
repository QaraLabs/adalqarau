package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/DACA-Project/daca-api/config"
	pbContract "github.com/DACA-Project/daca-api/internal/api/contract"
	pbPair "github.com/DACA-Project/daca-api/internal/api/customer_supplier_pair"
	pbProblematicContract "github.com/DACA-Project/daca-api/internal/api/problematic_contract"
	pbSupplierCustomer "github.com/DACA-Project/daca-api/internal/api/supplier_customer"
	contract_impl "github.com/DACA-Project/daca-api/internal/app/contract"
	pair_impl "github.com/DACA-Project/daca-api/internal/app/customer_supplier_pair"
	problematic_impl "github.com/DACA-Project/daca-api/internal/app/problematic_contracts"
	supplier_customer_impl "github.com/DACA-Project/daca-api/internal/app/supplier_customer"
	contract_repo "github.com/DACA-Project/daca-api/internal/repository/contract"
	pair_repo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier_pair"
	problematic_repo "github.com/DACA-Project/daca-api/internal/repository/problematic_contracts"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	pair "github.com/DACA-Project/daca-api/internal/service/customer_supplier_pair"
	problematic "github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	httpPort = 7000
	grpcPort = 7002
)

func init() {
	log.SetFormatter(&log.JSONFormatter{})
	log.SetLevel(log.InfoLevel)
}

func runMigrations(dbConn *sql.DB) {
	migrationsDir := "./migrations"
	if err := goose.Up(dbConn, migrationsDir); err != nil {
		log.WithError(err).Fatal("Failed to run migrations")
	}
	log.Info("Database migrations applied successfully")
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

	contractRepo := contract_repo.NewContractRepository(dbConn)
	pairRepo := pair_repo.NewCustomerSupplierPairRepository(dbConn)
	problematicContractRepo := problematic_repo.NewProblematicContractRepository(dbConn)

	contractSvc := contract.NewContractService(contractRepo)
	pairSvc := pair.NewCustomerSupplierPairService(pairRepo)
	problematicSvc := problematic.NewProblematicContractService(problematicContractRepo)

	contractServiceServer := contract_impl.NewContractServiceServer(contractSvc)
	pairServiceServer := pair_impl.NewCustomerSupplierPairServiceServer(pairSvc)
	problematicContractServiceServer := problematic_impl.NewProblematicContractServiceServer(problematicSvc)
	supplierCustomerServiceServer := supplier_customer_impl.NewSupplierCustomerServiceServer(contractSvc, pairSvc, problematicSvc)

	grpcServer := grpc.NewServer()
	pbContract.RegisterContractServiceServer(grpcServer, contractServiceServer)
	pbPair.RegisterCustomerSupplierPairServiceServer(grpcServer, pairServiceServer)
	pbProblematicContract.RegisterProblematicContractServiceServer(grpcServer, problematicContractServiceServer)
	pbSupplierCustomer.RegisterSupplierCustomerServiceServer(grpcServer, supplierCustomerServiceServer)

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
		pbContract.RegisterContractServiceHandlerFromEndpoint,
		pbPair.RegisterCustomerSupplierPairServiceHandlerFromEndpoint,
		pbProblematicContract.RegisterProblematicContractServiceHandlerFromEndpoint,
		pbSupplierCustomer.RegisterSupplierCustomerServiceHandlerFromEndpoint,
	}

	for _, register := range services {
		if err := register(ctx, mux, fmt.Sprintf(":%d", grpcPort), opts); err != nil {
			log.WithError(err).Fatal("Failed to register gRPC Gateway handler")
		}
	}

	// Define allowed origins
	allowedOrigins := map[string]bool{
		"http://localhost:5173":        true,
		"http://localhost:7001":        true,
		"https://daca.romanv.dev":      true,
		"https://daca-api.romanv.dev/": true,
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

			// Handle preflight requests
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}

	// HTTP Server with CORS Middleware
	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%d", httpPort),
		Handler: corsMiddleware(mux),
	}

	go func() {
		log.Infof("Starting HTTP server on :%d", httpPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.WithError(err).Fatal("Failed to start HTTP server")
		}
	}()

	// Graceful Shutdown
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
