package internal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/middleware"
	pb_auth "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	pb_contract "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	pb_pair "github.com/DACA-Project/daca-api/internal/pb/customer_supplier_pair/v1"
	pb_dumping "github.com/DACA-Project/daca-api/internal/pb/dumping_contracts/v1"
	pb_problematic_contract "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
	pb_unload_excel "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
	"github.com/DACA-Project/daca-api/internal/service/auth"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const HTTPPort = 7000

func SetupHTTPMux(ctx context.Context, _ *auth.Service) *runtime.ServeMux {
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	err := mux.HandlePath("GET", "/short_hash", ShortHashHandler)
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
		pb_problematic_contract.RegisterProblematicContractsServiceHandlerFromEndpoint,
		pb_auth.RegisterAuthServiceHandlerFromEndpoint,
		pb_unload_excel.RegisterUnloadExcelServiceHandlerFromEndpoint,
		pb_dumping.RegisterDumpingContractsServiceHandlerFromEndpoint,
	}

	for _, register := range services {
		if err := register(ctx, mux, fmt.Sprintf(":%d", GrpcPort), opts); err != nil {
			log.Error().Err(err).Msg("Failed to register gRPC Gateway handler")
			os.Exit(1)
		}
	}
}

func SetupHTTPServer(deps *Dependencies) *http.Server {
	// Create middleware chain: logging -> auth
	loggingMiddleware := middleware.LoggingHTTPMiddleware(deps.Mux)
	authMiddleware := middleware.AuthHTTPInterceptor(loggingMiddleware, deps.AuthSvc)

	// Add CORS headers manually to allow any origin
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers to allow any origin
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "*")
		w.Header().Set("Access-Control-Allow-Headers", "*")
		w.Header().Set("Access-Control-Expose-Headers", "*")

		// Handle preflight OPTIONS requests
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		authMiddleware.ServeHTTP(w, r)
	})

	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", HTTPPort),
		Handler:           handler,
		ReadHeaderTimeout: config.HTTPServerReadHeaderTimeout,
		ReadTimeout:       config.HTTPServerReadTimeout,
		WriteTimeout:      config.HTTPServerWriteTimeout,
		IdleTimeout:       config.HTTPServerIdleTimeout,
	}

	go func() {
		log.Info().Msgf("Starting HTTP server on :%d", HTTPPort)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error().Err(err).Msg("Failed to start HTTP server")
		}
	}()

	return httpServer
}
