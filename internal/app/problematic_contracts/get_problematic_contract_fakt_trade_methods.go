package problematic_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) GetProblematicContractsFaktTradeMethods(
	ctx context.Context,
	_ *pb.GetProblematicContractsFaktTradeMethodsRequest,
) (*pb.GetProblematicContractsFaktTradeMethodsResponse, error) {
	faktTradeMethods, err := i.svc.GetAvailableFaktTradeMethods(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to fetch available fakt trade methods")
		return nil, status.Errorf(codes.Internal, "Failed to fetch available fakt trade methods")
	}

	if len(faktTradeMethods) == 0 {
		log.Warn().Msg("No available fakt trade methods found")
		return nil, status.Errorf(codes.NotFound, "No available fakt trade methods found")
	}

	return &pb.GetProblematicContractsFaktTradeMethodsResponse{
		FaktTradeMethods: faktTradeMethods,
	}, nil
}
