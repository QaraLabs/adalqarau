package minimal_dumping

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/minimal_dumping/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetMinimalDumpingFaktTradeMethods(
	ctx context.Context,
	_ *pb.GetMinimalDumpingFaktTradeMethodsRequest,
) (*pb.GetMinimalDumpingFaktTradeMethodsResponse, error) {
	const op = "GetMinimalDumpingContractsFaktTradeMethods"

	return handlers.HandleFaktTradeMethodsRequest(
		ctx,
		op,
		i.svc.GetAvailableFaktTradeMethods,
		func(faktTradeMethods []string) *pb.GetMinimalDumpingFaktTradeMethodsResponse {
			return &pb.GetMinimalDumpingFaktTradeMethodsResponse{
				FaktTradeMethods: faktTradeMethods,
			}
		},
		"Нет доступных методов закупок",
	)
}
