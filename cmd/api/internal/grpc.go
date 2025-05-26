package internal

import (
	"fmt"
	"net"
	"os"

	pb_auth "github.com/DACA-Project/daca-api/internal/api/auth"
	pb_contract "github.com/DACA-Project/daca-api/internal/api/contract_diff"
	pb_pair "github.com/DACA-Project/daca-api/internal/api/customer_supplier_pair"
	pb_dumping "github.com/DACA-Project/daca-api/internal/api/dumping_contract"
	pb_monitoring "github.com/DACA-Project/daca-api/internal/api/monitoring"
	pb_problematic_contract "github.com/DACA-Project/daca-api/internal/api/problematic_contract"
	pb_unload_excel "github.com/DACA-Project/daca-api/internal/api/unload_excel"
	"github.com/DACA-Project/daca-api/internal/middleware"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const GrpcPort = 7002

func SetupGRPCServer(deps *Dependencies) *grpc.Server {
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(middleware.AuthInterceptor(deps.AuthSvc.ValidateToken)),
	)

	registerGRPCServices(grpcServer, deps.Servers)
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", GrpcPort))
	if err != nil {
		log.Error().Err(err).Msg("Failed to listen on port")
		os.Exit(1)
	}

	go func() {
		log.Info().Msgf("Starting gRPC server on :%d", GrpcPort)
		if err = grpcServer.Serve(lis); err != nil {
			log.Error().Err(err).Msg("Failed to serve gRPC server")
		}
	}()

	return grpcServer
}

func registerGRPCServices(grpcServer *grpc.Server, servers *Servers) {
	pb_contract.RegisterContractDiffServiceServer(grpcServer, servers.ContractDiff)
	pb_pair.RegisterCustomerSupplierPairServiceServer(grpcServer, servers.Pair)
	pb_problematic_contract.RegisterProblematicContractServiceServer(
		grpcServer,
		servers.Problematic,
	)
	pb_monitoring.RegisterMonitoringServiceServer(grpcServer, servers.Monitoring)
	pb_auth.RegisterAuthServiceServer(grpcServer, servers.Auth)
	pb_unload_excel.RegisterUnloadExcelServiceServer(grpcServer, servers.UnloadExcel)
	pb_dumping.RegisterDumpingContractServiceServer(grpcServer, servers.Dumping)
}
