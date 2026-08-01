package superdumping

import (
	"context"

	"connectrpc.com/connect"

	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/super_dumping/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.GetFilterOptionsRequest],
) (*connect.Response[pb.GetFilterOptionsResponse], error) {
	const op = "super_dumping.Implementation.GetFilterOptions"

	result, err := handlers.HandleFilterOptionsRequest(
		ctx,
		op,
		impl.svc.GetAvailableYears,
		impl.svc.GetAvailableFaktTradeMethods,
		func(options *pbshared.FilterOptions) *pb.GetFilterOptionsResponse {
			return &pb.GetFilterOptionsResponse{Options: options}
		},
	)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(result), nil
}
