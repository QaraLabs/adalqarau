package superdumping

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.SuperDumpingServiceGetFilterOptionsRequest],
) (*connect.Response[pb.SuperDumpingServiceGetFilterOptionsResponse], error) {
	options, err := request.HandleFilterOptionsRequest(ctx, impl.svc.GetAvailableYears, impl.svc.GetAvailableFaktTradeMethods)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&pb.SuperDumpingServiceGetFilterOptionsResponse{Options: options}), nil
}
