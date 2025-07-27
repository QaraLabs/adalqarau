package minimal_dumping_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetMinimalDumpingContractsFaktTradeMethods(
	ctx context.Context,
	_ *pb.GetMinimalDumpingContractsFaktTradeMethodsRequest,
) (*pb.GetMinimalDumpingContractsFaktTradeMethodsResponse, error) {
	const op = "GetMinimalDumpingContractsFaktTradeMethods"

	return handlers.HandleFaktTradeMethodsRequest(
		ctx,
		op,
		i.svc.GetAvailableFaktTradeMethods,
		func(faktTradeMethods []string) *pb.GetMinimalDumpingContractsFaktTradeMethodsResponse {
			return &pb.GetMinimalDumpingContractsFaktTradeMethodsResponse{
				FaktTradeMethods: faktTradeMethods,
			}
		},
		"Нет доступных методов закупок",
	)
}
