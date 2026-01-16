package super_dumping

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/super_dumping/v1"
	"github.com/DACA-Project/daca-api/internal/tools/handlers"
)

func (i *Implementation) GetSuperDumpingFaktTradeMethods(
	ctx context.Context,
	_ *pb.GetSuperDumpingFaktTradeMethodsRequest,
) (*pb.GetSuperDumpingFaktTradeMethodsResponse, error) {
	const op = "GetDumpingContractsFaktTradeMethods"

	return handlers.HandleFaktTradeMethodsRequest(
		ctx,
		op,
		i.svc.GetAvailableFaktTradeMethods,
		func(faktTradeMethods []string) *pb.GetSuperDumpingFaktTradeMethodsResponse {
			return &pb.GetSuperDumpingFaktTradeMethodsResponse{
				FaktTradeMethods: faktTradeMethods,
			}
		},
		"Нет доступных методов закупок",
	)
}
