package minimaldumping

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.MinimalDumpingServiceGetFilterOptionsRequest],
) (*connect.Response[pb.MinimalDumpingServiceGetFilterOptionsResponse], error) {
	const op = "minimal_dumping.Implementation.GetFilterOptions"

	result, err := handlers.HandleFilterOptionsRequest(
		ctx,
		op,
		impl.svc.GetAvailableYears,
		impl.svc.GetAvailableFaktTradeMethods,
		func(options *pbshared.FilterOptions) *pb.MinimalDumpingServiceGetFilterOptionsResponse {
			return &pb.MinimalDumpingServiceGetFilterOptionsResponse{Options: options}
		},
	)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(result), nil
}
