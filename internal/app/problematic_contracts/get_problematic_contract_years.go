package problematic_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) GetProblematicContractsYears(
	ctx context.Context,
	_ *pb.GetProblematicContractsYearsRequest,
) (*pb.GetProblematicContractsYearsResponse, error) {
	years, err := i.svc.GetAvailableYears(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to fetch available years")
		return nil, status.Errorf(codes.Internal, "Failed to fetch available years")
	}

	if len(years) == 0 {
		log.Warn().Msg("No available years found")
		return nil, status.Errorf(codes.NotFound, "No available years found")
	}

	return &pb.GetProblematicContractsYearsResponse{
		Years: years,
	}, nil
}
