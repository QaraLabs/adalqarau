package contractfragmentation

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.ContractFragmentationServiceGetFilterOptionsRequest],
) (*connect.Response[pb.ContractFragmentationServiceGetFilterOptionsResponse], error) {
	const op = "contract_fragmentation.Implementation.GetFilterOptions"

	options, err := request.HandleFilterOptionsRequest(ctx, op, impl.svc.GetAvailableYears, impl.svc.GetAvailableFaktTradeMethods)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&pb.ContractFragmentationServiceGetFilterOptionsResponse{Options: options}), nil
}
