package contract_diff

import (
	"context"

	pb_contract_diff "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) GetContractDiffFaktTradeMethods(
	ctx context.Context,
	_ *pb_contract_diff.GetContractDiffFaktTradeMethodsRequest,
) (*pb_contract_diff.GetContractDiffFaktTradeMethodsResponse, error) {
	faktTradeMethods, err := i.svc.GetAvailableFaktTradeMethods(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to fetch available fakt trade methods")
		return nil, status.Errorf(codes.Internal, "Failed to fetch available fakt trade methods")
	}

	if len(faktTradeMethods) == 0 {
		log.Warn().Msg("No available fakt trade methods found")
		return nil, status.Errorf(codes.NotFound, "No available fakt trade methods found")
	}

	return &pb_contract_diff.GetContractDiffFaktTradeMethodsResponse{
		FaktTradeMethods: faktTradeMethods,
	}, nil
}
