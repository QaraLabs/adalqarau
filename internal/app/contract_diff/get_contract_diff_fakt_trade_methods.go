package contract_diff

import (
	"context"

	pbcontractdiff "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetContractDiffFaktTradeMethods(
	ctx context.Context,
	_ *pbcontractdiff.GetContractDiffFaktTradeMethodsRequest,
) (*pbcontractdiff.GetContractDiffFaktTradeMethodsResponse, error) {
	const op = "GetContractDiffFaktTradeMethods"

	return handlers.HandleFaktTradeMethodsRequest(
		ctx,
		op,
		i.svc.GetAvailableFaktTradeMethods,
		func(faktTradeMethods []string) *pbcontractdiff.GetContractDiffFaktTradeMethodsResponse {
			return &pbcontractdiff.GetContractDiffFaktTradeMethodsResponse{
				FaktTradeMethods: faktTradeMethods,
			}
		},
		"Нет доступных методов закупок",
	)
}
