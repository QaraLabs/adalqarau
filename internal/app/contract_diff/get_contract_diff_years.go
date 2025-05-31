package contract_diff

import (
	"context"

	pb_contract_diff "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (i *Implementation) GetContractDiffYears(
	ctx context.Context,
	_ *pb_contract_diff.GetContractDiffYearsRequest,
) (*pb_contract_diff.GetContractDiffYearsResponse, error) {
	years, err := i.svc.GetAvailableYears(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to fetch available years")
		return nil, status.Errorf(codes.Internal, "Failed to fetch available years")
	}

	if len(years) == 0 {
		log.Warn().Msg("No available years found")
		return nil, status.Errorf(codes.NotFound, "No available years found")
	}

	return &pb_contract_diff.GetContractDiffYearsResponse{
		Years: years,
	}, nil
}
