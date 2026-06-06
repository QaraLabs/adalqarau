package contract_sum_increase

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_sum_increase/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetContractSumIncreaseFaktTradeMethods(
	ctx context.Context,
	_ *connect.Request[pb.GetContractSumIncreaseFaktTradeMethodsRequest],
) (*connect.Response[pb.GetContractSumIncreaseFaktTradeMethodsResponse], error) {
	const op = "contract_sum_increase.Implementation.GetContractSumIncreaseFaktTradeMethods"

	resp, err := handlers.HandleFaktTradeMethodsRequest(
		ctx,
		op,
		impl.svc.GetAvailableFaktTradeMethods,
		func(faktTradeMethods []string) *pb.GetContractSumIncreaseFaktTradeMethodsResponse {
			return &pb.GetContractSumIncreaseFaktTradeMethodsResponse{
				FaktTradeMethods: faktTradeMethods,
			}
		},
		"Нет доступных методов закупок",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
