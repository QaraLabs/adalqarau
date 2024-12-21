package monitoring

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/api/monitoring"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *Implementation) GetMonitoringInfo(ctx context.Context, req *pb.GetMonitoringInfoRequest) (*pb.GetMonitoringInfoResponse, error) {
	info, err := s.svc.GetMonitoringInfo(ctx)
	if err != nil {
		log.WithError(err).Error("Failed to fetch monitoring info")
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
