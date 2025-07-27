package dumping_contracts

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/dumping_contracts/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetDumpingContractsFaktTradeMethods(
	ctx context.Context,
	_ *pb.GetDumpingContractsFaktTradeMethodsRequest,
) (*pb.GetDumpingContractsFaktTradeMethodsResponse, error) {
	const op = "GetDumpingContractsFaktTradeMethods"

	return handlers.HandleFaktTradeMethodsRequest(
		ctx,
		op,
		i.svc.GetAvailableFaktTradeMethods,
		func(faktTradeMethods []string) *pb.GetDumpingContractsFaktTradeMethodsResponse {
			return &pb.GetDumpingContractsFaktTradeMethodsResponse{
				FaktTradeMethods: faktTradeMethods,
			}
		},
		"Нет доступных методов закупок",
	)
}
