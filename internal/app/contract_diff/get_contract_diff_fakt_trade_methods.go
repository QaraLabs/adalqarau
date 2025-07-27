package contract_diff

import (
	"context"

	pb_contract_diff "github.com/DACA-Project/daca-api/internal/pb/contract_diff/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetContractDiffFaktTradeMethods(
	ctx context.Context,
	_ *pb_contract_diff.GetContractDiffFaktTradeMethodsRequest,
) (*pb_contract_diff.GetContractDiffFaktTradeMethodsResponse, error) {
	const op = "GetContractDiffFaktTradeMethods"

	return handlers.HandleFaktTradeMethodsRequest(
		ctx,
		op,
		i.svc.GetAvailableFaktTradeMethods,
		func(faktTradeMethods []string) *pb_contract_diff.GetContractDiffFaktTradeMethodsResponse {
			return &pb_contract_diff.GetContractDiffFaktTradeMethodsResponse{
				FaktTradeMethods: faktTradeMethods,
			}
		},
		"Нет доступных методов закупок",
	)
}
