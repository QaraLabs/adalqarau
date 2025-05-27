package monitoring

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/monitoring"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (i *Implementation) GetMonitoringInfo(
	ctx context.Context,
	_ *pb.GetMonitoringInfoRequest,
) (*pb.GetMonitoringInfoResponse, error) {
	info, err := i.svc.GetMonitoringInfo(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to fetch monitoring info")
		return nil, status.Errorf(codes.Internal, "Failed to fetch monitoring info")
	}

	return &pb.GetMonitoringInfoResponse{
		Contracts:             int32(info.ContractsCount),
		ContractDiffs:         int32(info.ContractDiffCount),
		CustomerSupplierPairs: int32(info.CustomerSupplierPairsCount),
		ProblematicContracts:  int32(info.ProblematicContractsCount),
		CalculatedAt:          timestamppb.New(info.CalculatedAt),
	}, nil
}
