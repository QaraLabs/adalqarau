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
	pbproblematiccontract "github.com/DACA-Project/daca-api/internal/pb/accelerated_payments/v1"
	pbadmin "github.com/DACA-Project/daca-api/internal/pb/admin/v1"
	pbanomalousprices "github.com/DACA-Project/daca-api/internal/pb/anomalous_prices/v1"
	pbauth "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	pbcompanyindicators "github.com/DACA-Project/daca-api/internal/pb/company_indicators/v1"
	pbcontractfragmentation "github.com/DACA-Project/daca-api/internal/pb/contract_fragmentation/v1"
	pbcontract "github.com/DACA-Project/daca-api/internal/pb/contract_sum_increase/v1"
	pbhome "github.com/DACA-Project/daca-api/internal/pb/home/v1"
	pbfrequentcobidders "github.com/DACA-Project/daca-api/internal/pb/joint_bidders/v1"
	pbminimaldumping "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping/v1"
	pbpair "github.com/DACA-Project/daca-api/internal/pb/partnership_intensity/v1"
	pbdumping "github.com/DACA-Project/daca-api/internal/pb/super_dumping/v1"
	pbtelegram "github.com/DACA-Project/daca-api/internal/pb/telegram/v1"
	pbunloadexcel "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
	pbvisualization "github.com/DACA-Project/daca-api/internal/pb/visualization/v1"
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

//nolint:funlen // Registration function with necessary service initialization
func registerHTTPServices(ctx context.Context, mux *runtime.ServeMux, servers *Servers) {
	if err := pbadmin.RegisterAdminServiceHandlerServer(ctx, mux, servers.Admin); err != nil {
		logger.Error(
			ctx,
			"Failed to register Admin gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pbanomalousprices.RegisterAnomalousPricesServiceHandlerServer(
		ctx,
		mux,
		servers.AnomalousPrices,
	); err != nil {
		logger.Error(
			ctx,
			"Failed to register AnomalousPrices gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pbcontractfragmentation.RegisterContractFragmentationServiceHandlerServer(
		ctx,
		mux,
		servers.ContractFragmentation,
	); err != nil {
		logger.Error(
			ctx,
			"Failed to register ContractFragmentation gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pbcontract.RegisterContractSumIncreaseServiceHandlerServer(ctx, mux, servers.ContractDiff); err != nil {
		logger.Error(
			ctx,
			"Failed to register ContractSumIncrease gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pbpair.RegisterPartnershipIntensityServiceHandlerServer(ctx, mux, servers.Pair); err != nil {
		logger.Error(
			ctx,
			"Failed to register PartnershipIntensity gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pbproblematiccontract.RegisterAcceleratedPaymentsServiceHandlerServer(ctx, mux, servers.Problematic); err != nil {
		logger.Error(
			ctx,
			"Failed to register AcceleratedPayments gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pbauth.RegisterAuthServiceHandlerServer(ctx, mux, servers.Auth); err != nil {
		logger.Error(ctx, "Failed to register Auth gRPC Gateway handler", logger.WithError(err))
		os.Exit(1)
	}

	if err := pbunloadexcel.RegisterUnloadExcelServiceHandlerServer(ctx, mux, servers.UnloadExcel); err != nil {
		logger.Error(
			ctx,
			"Failed to register UnloadExcel gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pbdumping.RegisterSuperDumpingServiceHandlerServer(ctx, mux, servers.Dumping); err != nil {
		logger.Error(
			ctx,
			"Failed to register SuperDumping gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pbminimaldumping.RegisterMinimalDumpingServiceHandlerServer(ctx, mux, servers.MinimalDumping); err != nil {
		logger.Error(
			ctx,
			"Failed to register MinimalDumping gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pbfrequentcobidders.RegisterJointBiddersServiceHandlerServer(ctx, mux, servers.FrequentCobidders); err != nil {
		logger.Error(
			ctx,
			"Failed to register JointBidders gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pbtelegram.RegisterTelegramServiceHandlerServer(ctx, mux, servers.Telegram); err != nil {
		logger.Error(ctx, "Failed to register Telegram gRPC Gateway handler", logger.WithError(err))
		os.Exit(1)
	}

	if err := pbcompanyindicators.RegisterCompanyIndicatorsServiceHandlerServer(
		ctx,
		mux,
		servers.CompanyIndicators,
	); err != nil {
		logger.Error(
			ctx,
			"Failed to register CompanyIndicators gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pbhome.RegisterHomeServiceHandlerServer(ctx, mux, servers.Home); err != nil {
		logger.Error(
			ctx,
			"Failed to register Home gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}

	if err := pbvisualization.RegisterVisualizationServiceHandlerServer(
		ctx,
		mux,
		servers.Visualization,
	); err != nil {
		logger.Error(
			ctx,
			"Failed to register Visualization gRPC Gateway handler",
			logger.WithError(err),
		)
		os.Exit(1)
	}
}

func SetupHTTPServer(ctx context.Context, deps *Dependencies) *http.Server {
	// Health check paths that bypass authentication
	healthPaths := []string{"/health"}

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
	securityHeadersMiddleware := middleware.SecurityHeadersMiddleware
	realIPMiddleware := middleware.RealIPHTTPMiddleware(middleware.DefaultRealIPConfig())
	requestIDMiddleware := middleware.RequestIDHTTPMiddleware
	viewerAccessMiddleware := middleware.ViewerAccessMiddleware

	// Complete middleware chain for authenticated endpoints
	fullMiddleware := corsMiddleware(
		securityHeadersMiddleware(
			realIPMiddleware(requestIDMiddleware(viewerAccessMiddleware(authMiddleware))),
		),
	)

	// Health check middleware chain - only CORS, security headers, RealIP, and RequestID (no auth)
	healthMiddleware := corsMiddleware(
		securityHeadersMiddleware(
			realIPMiddleware(
				requestIDMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					deps.HealthHandler.HealthHandler(w, r)
				})),
			),
		),
	)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Handle health check endpoints with CORS but without authentication
		for _, healthPath := range healthPaths {
			if strings.HasPrefix(r.URL.Path, healthPath) {
				healthMiddleware.ServeHTTP(w, r)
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
