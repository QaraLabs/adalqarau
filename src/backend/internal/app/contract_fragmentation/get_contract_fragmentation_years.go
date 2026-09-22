package contractfragmentation

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.ContractFragmentationServiceGetFilterOptionsRequest],
) (*connect.Response[pb.ContractFragmentationServiceGetFilterOptionsResponse], error) {
	const op = "contract_fragmentation.Implementation.GetFilterOptions"

	options, err := handlers.HandleFilterOptionsRequest(ctx, op, impl.svc.GetAvailableYears, impl.svc.GetAvailableFaktTradeMethods)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&pb.ContractFragmentationServiceGetFilterOptionsResponse{Options: options}), nil
}
