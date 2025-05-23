package problematic_contracts

import (
	"context"

	pb_shared "github.com/DACA-Project/daca-api/internal/api/shared"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *Implementation) GetProblematicContractsYears(
	ctx context.Context,
	_ *emptypb.Empty,
) (*pb_shared.Years, error) {
	years, err := s.svc.GetAvailableYears(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to fetch available years")
		return nil, status.Errorf(codes.Internal, "Failed to fetch available years")
	}

	if len(years) == 0 {
		log.Warn().Msg("No available years found")
		return nil, status.Errorf(codes.NotFound, "No available years found")
	}

	return &pb_shared.Years{
		Years: years,
	}, nil
}
