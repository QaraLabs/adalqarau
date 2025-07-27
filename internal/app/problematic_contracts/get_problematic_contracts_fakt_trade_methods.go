package problematic_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/problematic_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetProblematicContractsFaktTradeMethods(
	ctx context.Context,
	_ *pb.GetProblematicContractsFaktTradeMethodsRequest,
) (*pb.GetProblematicContractsFaktTradeMethodsResponse, error) {
	const op = "GetProblematicContractsFaktTradeMethods"

	return handlers.HandleFaktTradeMethodsRequest(
		ctx,
		op,
		i.svc.GetAvailableFaktTradeMethods,
		func(faktTradeMethods []string) *pb.GetProblematicContractsFaktTradeMethodsResponse {
			return &pb.GetProblematicContractsFaktTradeMethodsResponse{
				FaktTradeMethods: faktTradeMethods,
			}
		},
		"Нет доступных методов закупок",
	)
}
