package minimaldumping

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.MinimalDumpingServiceGetFilterOptionsRequest],
) (*connect.Response[pb.MinimalDumpingServiceGetFilterOptionsResponse], error) {
	options, err := request.HandleFilterOptionsRequest(ctx, impl.svc.GetAvailableYears, impl.svc.GetAvailableFaktTradeMethods)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&pb.MinimalDumpingServiceGetFilterOptionsResponse{Options: options}), nil
}
