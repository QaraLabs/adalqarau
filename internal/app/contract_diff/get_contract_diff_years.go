package contract_diff

import (
	"context"

	pb_contract_diff "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetContractDiffYears(
	ctx context.Context,
	_ *pb_contract_diff.GetContractDiffYearsRequest,
) (*pb_contract_diff.GetContractDiffYearsResponse, error) {
	const op = "GetContractDiffYears"

	return handlers.HandleYearsRequest(
		ctx,
		op,
		i.svc.GetAvailableYears,
		func(years []int32) *pb_contract_diff.GetContractDiffYearsResponse {
			return &pb_contract_diff.GetContractDiffYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
}
