package internal

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/middleware"
	pb_auth "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	pb_contract "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	pb_pair "github.com/DACA-Project/daca-api/internal/pb/customer_supplier_pair/v1"
	pb_dumping "github.com/DACA-Project/daca-api/internal/pb/dumping_contracts/v1"
	pb_minimal_dumping "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
	pb_problematic_contract "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
	pb_telegram "github.com/DACA-Project/daca-api/internal/pb/telegram/v1"
	pb_unload_excel "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
	"github.com/DACA-Project/daca-api/internal/service/auth"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
)

const HTTPPort = 7000

func SetupHTTPMux(ctx context.Context, _ *auth.Service, servers *Servers) *runtime.ServeMux {
	mux := runtime.NewServeMux(
		runtime.WithErrorHandler(human_error.ErrHandler),
	)

	err := mux.HandlePath("GET", "/short_hash", ShortHashHandler)
	if err != nil {
		logger.Error(ctx, "Failed to register short hash handler", logger.WithError(err))
		os.Exit(1)
	}

	registerHTTPServices(ctx, mux, servers)
	return mux
}

func registerHTTPServices(ctx context.Context, mux *runtime.ServeMux, servers *Servers) {
	if err := pb_contract.RegisterContractDiffServiceHandlerServer(ctx, mux, servers.ContractDiff); err != nil {
		logger.Error(
			ctx,
			"Failed to register ContractDiff gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pb_pair.RegisterCustomerSupplierPairServiceHandlerServer(ctx, mux, servers.Pair); err != nil {
		logger.Error(
			ctx,
			"Failed to register CustomerSupplierPair gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pb_problematic_contract.RegisterProblematicContractsServiceHandlerServer(ctx, mux, servers.Problematic); err != nil {
		logger.Error(
			ctx,
			"Failed to register ProblematicContracts gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pb_auth.RegisterAuthServiceHandlerServer(ctx, mux, servers.Auth); err != nil {
		logger.Error(ctx, "Failed to register Auth gRPC Gateway handler", logger.WithError(err))
		os.Exit(1)
	}

	if err := pb_unload_excel.RegisterUnloadExcelServiceHandlerServer(ctx, mux, servers.UnloadExcel); err != nil {
		logger.Error(
			ctx,
			"Failed to register UnloadExcel gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pb_dumping.RegisterDumpingContractsServiceHandlerServer(ctx, mux, servers.Dumping); err != nil {
		logger.Error(
			ctx,
			"Failed to register DumpingContracts gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pb_minimal_dumping.RegisterMinimalDumpingContractsServiceHandlerServer(ctx, mux, servers.MinimalDumping); err != nil {
		logger.Error(
			ctx,
			"Failed to register MinimalDumpingContracts gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pb_telegram.RegisterTelegramServiceHandlerServer(ctx, mux, servers.Telegram); err != nil {
		logger.Error(ctx, "Failed to register Telegram gRPC Gateway handler", logger.WithError(err))
		os.Exit(1)
	}
}

func SetupHTTPServer(ctx context.Context, deps *Dependencies) *http.Server {
	// Health check paths that bypass authentication and middleware
	healthPaths := []string{"/health", "/readiness", "/liveness", "/healthz", "/readyz", "/livez"}

	// Build middleware chain from innermost to outermost
	humanErrorMiddleware := middleware.HumanErrorHTTPMiddleware(deps.Mux)
	errorNotificationMiddleware := middleware.ErrorNotificationHTTPMiddleware(
		humanErrorMiddleware,
		deps.TelegramSvc,
		deps.Config.Telegram.ErrorNotifications,
	)
	loggingMiddleware := middleware.LoggingHTTPMiddleware(errorNotificationMiddleware)
	authMiddleware := middleware.AuthHTTPInterceptor(loggingMiddleware, deps.AuthSvc)

	// Add new middleware layers
	corsMiddleware := middleware.CORSMiddleware(middleware.ConfigFromEnv(deps.Config))
	realIPMiddleware := middleware.RealIPHTTPMiddleware(middleware.DefaultRealIPConfig())
	requestIDMiddleware := middleware.RequestIDHTTPMiddleware

	// Complete middleware chain
	fullMiddleware := corsMiddleware(realIPMiddleware(requestIDMiddleware(authMiddleware)))

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Handle health check endpoints without authentication
		for _, healthPath := range healthPaths {
			if strings.HasPrefix(r.URL.Path, healthPath) {
				switch {
				case strings.HasPrefix(r.URL.Path, "/health") || strings.HasPrefix(r.URL.Path, "/healthz"):
					deps.HealthHandler.HealthHandler(w, r)
				case strings.HasPrefix(r.URL.Path, "/readiness") || strings.HasPrefix(r.URL.Path, "/readyz"):
					deps.HealthHandler.ReadinessHandler(w, r)
				case strings.HasPrefix(r.URL.Path, "/liveness") || strings.HasPrefix(r.URL.Path, "/livez"):
					deps.HealthHandler.LivenessHandler(w, r)
				}
				return
			}
		}

		// For all other endpoints, use full middleware chain
		fullMiddleware.ServeHTTP(w, r)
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
		logger.Infof(ctx, "Starting HTTP server on :%d", HTTPPort)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error(ctx, "Failed to start HTTP server", logger.WithError(err))
		}
	}()

	return httpServer
}
