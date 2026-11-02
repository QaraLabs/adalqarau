package contractsumincrease

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.ContractSumIncreaseServiceGetFilterOptionsRequest],
) (*connect.Response[pb.ContractSumIncreaseServiceGetFilterOptionsResponse], error) {
	const op = "contract_sum_increase.Implementation.GetFilterOptions"

	options, err := request.HandleFilterOptionsRequest(ctx, op, impl.svc.GetAvailableYears, impl.svc.GetAvailableFaktTradeMethods)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&pb.ContractSumIncreaseServiceGetFilterOptionsResponse{Options: options}), nil
}
