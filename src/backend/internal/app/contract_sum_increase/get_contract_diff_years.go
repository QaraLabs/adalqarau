package contractsumincrease

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.ContractSumIncreaseServiceGetFilterOptionsRequest],
) (*connect.Response[pb.ContractSumIncreaseServiceGetFilterOptionsResponse], error) {
	const op = "contract_sum_increase.Implementation.GetFilterOptions"

	options, err := handlers.HandleFilterOptionsRequest(ctx, op, impl.svc.GetAvailableYears, impl.svc.GetAvailableFaktTradeMethods)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&pb.ContractSumIncreaseServiceGetFilterOptionsResponse{Options: options}), nil
}
