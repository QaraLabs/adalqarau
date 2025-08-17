package contract_diff

import (
	"context"

	pbcontractdiff "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetContractDiffYears(
	ctx context.Context,
	_ *pbcontractdiff.GetContractDiffYearsRequest,
) (*pbcontractdiff.GetContractDiffYearsResponse, error) {
	const op = "GetContractDiffYears"

	return handlers.HandleYearsRequest(
		ctx,
		op,
		i.svc.GetAvailableYears,
		func(years []int32) *pbcontractdiff.GetContractDiffYearsResponse {
			return &pbcontractdiff.GetContractDiffYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
}
