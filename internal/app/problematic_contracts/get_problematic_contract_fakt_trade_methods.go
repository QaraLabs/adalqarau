package problematic_contracts

import (
	"context"

	pb_shared "github.com/DACA-Project/daca-api/internal/api/shared"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *Implementation) GetProblematicContractsFaktTradeMethods(
	ctx context.Context,
	_ *emptypb.Empty,
) (*pb_shared.FaktTradeMethods, error) {
	faktTradeMethods, err := s.svc.GetAvailableFaktTradeMethods(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to fetch available fakt trade methods")
		return nil, status.Errorf(codes.Internal, "Failed to fetch available fakt trade methods")
	}

	if len(faktTradeMethods) == 0 {
		log.Warn().Msg("No available fakt trade methods found")
		return nil, status.Errorf(codes.NotFound, "No available fakt trade methods found")
	}

	return &pb_shared.FaktTradeMethods{
		FaktTradeMethods: faktTradeMethods,
	}, nil
}
