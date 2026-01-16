package contract_sum_increase

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/contract_sum_increase/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetContractSumIncreaseFaktTradeMethods(
	ctx context.Context,
	_ *pb.GetContractSumIncreaseFaktTradeMethodsRequest,
) (*pb.GetContractSumIncreaseFaktTradeMethodsResponse, error) {
	const op = "GetContractDiffFaktTradeMethods"

	return handlers.HandleFaktTradeMethodsRequest(
		ctx,
		op,
		i.svc.GetAvailableFaktTradeMethods,
		func(faktTradeMethods []string) *pb.GetContractSumIncreaseFaktTradeMethodsResponse {
			return &pb.GetContractSumIncreaseFaktTradeMethodsResponse{
				FaktTradeMethods: faktTradeMethods,
			}
		},
		"Нет доступных методов закупок",
	)
}
