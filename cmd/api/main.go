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

	"github.com/RomanVassilchenko/DACA/config"
	pbContract "github.com/RomanVassilchenko/DACA/internal/api/contract"
	pbPair "github.com/RomanVassilchenko/DACA/internal/api/customer_supplier_pair"
	pbProblematicContract "github.com/RomanVassilchenko/DACA/internal/api/problematic_contract"
	pbSupplierCustomer "github.com/RomanVassilchenko/DACA/internal/api/supplier_customer"
	contract_impl "github.com/RomanVassilchenko/DACA/internal/app/contract"
	pair_impl "github.com/RomanVassilchenko/DACA/internal/app/customer_supplier_pair"
	problematic_impl "github.com/RomanVassilchenko/DACA/internal/app/problematic_contracts"
	supplier_customer_impl "github.com/RomanVassilchenko/DACA/internal/app/supplier_customer"
	contract_repo "github.com/RomanVassilchenko/DACA/internal/repository/contract"
	pair_repo "github.com/RomanVassilchenko/DACA/internal/repository/customer_supplier_pair"
	problematic_repo "github.com/RomanVassilchenko/DACA/internal/repository/problematic_contracts"
	"github.com/RomanVassilchenko/DACA/internal/service/contract"
	pair "github.com/RomanVassilchenko/DACA/internal/service/customer_supplier_pair"
	problematic "github.com/RomanVassilchenko/DACA/internal/service/problematic_contracts"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func init() {
	log.SetFormatter(&log.JSONFormatter{})
	log.SetLevel(log.InfoLevel)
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

	if err != nil {
		log.WithError(err).Fatal("Failed to register SupplierCustomerService handler")
	}

	lis, err := net.Listen("tcp", ":7002")
	if err != nil {
		log.WithError(err).Fatal("Failed to listen on port 7002")
	}

	go func() {
		log.Info("Starting gRPC server on :7002")
		if err := grpcServer.Serve(lis); err != nil {
			log.WithError(err).Fatal("Failed to serve gRPC server")
		}
	}()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	err = pbContract.RegisterContractServiceHandlerFromEndpoint(ctx, mux, ":7002", opts)
	if err != nil {
		log.WithError(err).Fatal("Failed to register ContractService handler")
	}

	err = pbPair.RegisterCustomerSupplierPairServiceHandlerFromEndpoint(ctx, mux, ":7002", opts)
	if err != nil {
		log.WithError(err).Fatal("Failed to register CustomerSupplierPairService handler")
	}

	err = pbProblematicContract.RegisterProblematicContractServiceHandlerFromEndpoint(ctx, mux, ":7002", opts)
	if err != nil {
		log.WithError(err).Fatal("Failed to register ProblematicContractService handler")
	}

	err = pbSupplierCustomer.RegisterSupplierCustomerServiceHandlerFromEndpoint(ctx, mux, ":7002", opts)
	if err != nil {
		log.WithError(err).Fatal("Failed to register SupplierCustomerService handler")
	}

	httpServer := &http.Server{
		Addr:    ":7000",
		Handler: enableCORS(mux),
	}

	go func() {
		log.Info("Starting HTTP server on :7000")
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

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
