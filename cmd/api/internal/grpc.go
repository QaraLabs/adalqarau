package internal

import (
	"context"
	"fmt"
	"net"
	"os"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/internal/middleware"
	pb_auth "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	pb_contract "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	pb_pair "github.com/DACA-Project/daca-api/internal/pb/customer_supplier_pair/v1"
	pb_dumping "github.com/DACA-Project/daca-api/internal/pb/dumping_contracts/v1"
	pb_minimal_dumping "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
	pb_problematic_contract "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
	pb_telegram "github.com/DACA-Project/daca-api/internal/pb/telegram/v1"
	pb_unload_excel "github.com/DACA-Project/daca-api/internal/pb/unload_excel/v1"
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
	pb_contract.RegisterContractDiffServiceServer(grpcServer, servers.ContractDiff)
	pb_pair.RegisterCustomerSupplierPairServiceServer(grpcServer, servers.Pair)
	pb_problematic_contract.RegisterProblematicContractsServiceServer(
		grpcServer,
		servers.Problematic,
	)
	pb_auth.RegisterAuthServiceServer(grpcServer, servers.Auth)
	pb_unload_excel.RegisterUnloadExcelServiceServer(grpcServer, servers.UnloadExcel)
	pb_dumping.RegisterDumpingContractsServiceServer(grpcServer, servers.Dumping)
	pb_minimal_dumping.RegisterMinimalDumpingContractsServiceServer(
		grpcServer,
		servers.MinimalDumping,
	)
	pb_telegram.RegisterTelegramServiceServer(grpcServer, servers.Telegram)
}
