package contractfragmentation

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/contract_fragmentation/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetContractFragmentationFaktTradeMethods(
	ctx context.Context,
	_ *connect.Request[pb.GetContractFragmentationFaktTradeMethodsRequest],
) (*connect.Response[pb.GetContractFragmentationFaktTradeMethodsResponse], error) {
	const op = "contract_fragmentation.Implementation.GetContractFragmentationFaktTradeMethods"

	resp, err := handlers.HandleFaktTradeMethodsRequestOrEmpty(
		ctx,
		op,
		impl.svc.GetAvailableFaktTradeMethods,
		func(methods []string) *pb.GetContractFragmentationFaktTradeMethodsResponse {
			return &pb.GetContractFragmentationFaktTradeMethodsResponse{FaktTradeMethods: methods}
		},
		"Нет доступных способов закупок",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
