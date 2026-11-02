package jointbidders

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.JointBiddersServiceGetFilterOptionsRequest],
) (*connect.Response[pb.JointBiddersServiceGetFilterOptionsResponse], error) {
	years, err := request.HandleYearsRequestOrEmpty(ctx, impl.svc.GetAvailableYears)
	if err != nil {
		return nil, err
	}
	options, err := request.BuildFilterOptions(ctx, years, []string{})
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&pb.JointBiddersServiceGetFilterOptionsResponse{Options: options}), nil
}
