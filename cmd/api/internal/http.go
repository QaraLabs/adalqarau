package internal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/DACA-Project/daca-api/config"
	pb_auth "github.com/DACA-Project/daca-api/internal/api/auth"
	pb_contract "github.com/DACA-Project/daca-api/internal/api/contract_diff"
	pb_pair "github.com/DACA-Project/daca-api/internal/api/customer_supplier_pair"
	pb_dumping "github.com/DACA-Project/daca-api/internal/api/dumping_contract"
	pb_monitoring "github.com/DACA-Project/daca-api/internal/api/monitoring"
	pb_problematic_contract "github.com/DACA-Project/daca-api/internal/api/problematic_contract"
	pb_unload_excel "github.com/DACA-Project/daca-api/internal/api/unload_excel"
	"github.com/DACA-Project/daca-api/internal/middleware"
	"github.com/DACA-Project/daca-api/internal/service/auth"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/rs/cors"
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
		pb_problematic_contract.RegisterProblematicContractServiceHandlerFromEndpoint,
		pb_monitoring.RegisterMonitoringServiceHandlerFromEndpoint,
		pb_auth.RegisterAuthServiceHandlerFromEndpoint,
		pb_unload_excel.RegisterUnloadExcelServiceHandlerFromEndpoint,
		pb_dumping.RegisterDumpingContractServiceHandlerFromEndpoint,
	}

	for _, register := range services {
		if err := register(ctx, mux, fmt.Sprintf(":%d", GrpcPort), opts); err != nil {
			log.Error().Err(err).Msg("Failed to register gRPC Gateway handler")
			os.Exit(1)
		}
	}
}

func SetupHTTPServer(deps *Dependencies) *http.Server {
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
