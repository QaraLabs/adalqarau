package internal

import (
	"context"
	"fmt"
	"net"
	"os"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/internal/middleware"
	pbadmin "github.com/DACA-Project/daca-api/internal/pb/admin/v1"
	pbanomalousprices "github.com/DACA-Project/daca-api/internal/pb/anomalous_prices/v1"
	pbauth "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	pbcompanyindicators "github.com/DACA-Project/daca-api/internal/pb/company_indicators/v1"
	pbcontract "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	pbpair "github.com/DACA-Project/daca-api/internal/pb/customer_supplier_pair/v1"
	pbdumping "github.com/DACA-Project/daca-api/internal/pb/dumping_contracts/v1"
	pbfrequentcobidders "github.com/DACA-Project/daca-api/internal/pb/frequent_cobidders/v1"
	pbminimaldumping "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
	pbproblematiccontract "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
	pbtelegram "github.com/DACA-Project/daca-api/internal/pb/telegram/v1"
	pbunloadexcel "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const GrpcPort = 7002

func SetupGRPCServer(ctx context.Context, deps *Dependencies) *grpc.Server {
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			middleware.RequestIDGRPCInterceptor(),
			middleware.HumanErrorInterceptor(),
			middleware.LoggingInterceptor(),
			middleware.AuthInterceptor(deps.AuthSvc.ValidateToken),
			middleware.ErrorNotificationInterceptor(
				deps.TelegramSvc,
				deps.Config.Telegram.ErrorNotifications,
			),
		),
	)

	registerGRPCServices(grpcServer, deps.Servers)
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", GrpcPort))
	if err != nil {
		logger.Error(ctx, "Failed to listen on port", logger.WithError(err))
		os.Exit(1)
	}

	go func() {
		logger.Infof(ctx, "Starting gRPC server on :%d", GrpcPort)
		if err = grpcServer.Serve(lis); err != nil {
			logger.Error(ctx, "Failed to serve gRPC server", logger.WithError(err))
		}
	}()

	return grpcServer
}

func registerGRPCServices(grpcServer *grpc.Server, servers *Servers) {
	pbadmin.RegisterAdminServiceServer(grpcServer, servers.Admin)
	pbanomalousprices.RegisterAnomalousPricesServiceServer(grpcServer, servers.AnomalousPrices)
	pbcontract.RegisterContractDiffServiceServer(grpcServer, servers.ContractDiff)
	pbpair.RegisterCustomerSupplierPairServiceServer(grpcServer, servers.Pair)
	pbproblematiccontract.RegisterProblematicContractsServiceServer(
		grpcServer,
		servers.Problematic,
	)
	pbauth.RegisterAuthServiceServer(grpcServer, servers.Auth)
	pbunloadexcel.RegisterUnloadExcelServiceServer(grpcServer, servers.UnloadExcel)
	pbdumping.RegisterDumpingContractsServiceServer(grpcServer, servers.Dumping)
	pbminimaldumping.RegisterMinimalDumpingContractsServiceServer(
		grpcServer,
		servers.MinimalDumping,
	)
	pbfrequentcobidders.RegisterFrequentCobiddersServiceServer(
		grpcServer,
		servers.FrequentCobidders,
	)
	pbtelegram.RegisterTelegramServiceServer(grpcServer, servers.Telegram)
	pbcompanyindicators.RegisterCompanyIndicatorsServiceServer(
		grpcServer,
		servers.CompanyIndicators,
	)
}
