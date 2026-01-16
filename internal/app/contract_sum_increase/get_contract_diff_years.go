package contract_sum_increase

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/contract_sum_increase/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetContractSumIncreaseYears(
	ctx context.Context,
	_ *pb.GetContractSumIncreaseYearsRequest,
) (*pb.GetContractSumIncreaseYearsResponse, error) {
	const op = "GetContractDiffYears"

	return handlers.HandleYearsRequest(
		ctx,
		op,
		i.svc.GetAvailableYears,
		func(years []int32) *pb.GetContractSumIncreaseYearsResponse {
			return &pb.GetContractSumIncreaseYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
}
