package contract_diff

import (
	"context"

	pb_shared "github.com/DACA-Project/daca-api/internal/api/shared"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *Implementation) GetContractDiffYears(ctx context.Context, _ *emptypb.Empty) (*pb_shared.Years, error) {
	years, err := s.svc.GetAvailableYears(ctx)
	if err != nil {
		log.WithError(err).Error("Failed to fetch available years")
		return nil, status.Errorf(codes.Internal, "Failed to fetch available years")
	}

	if len(years) == 0 {
		log.Warn("No available years found")
		return nil, status.Errorf(codes.NotFound, "No available years found")
	}

	return &pb_shared.Years{
		Years: years,
	}, nil
}
