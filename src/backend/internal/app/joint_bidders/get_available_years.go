package jointbidders

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.JointBiddersServiceGetFilterOptionsRequest],
) (*connect.Response[pb.JointBiddersServiceGetFilterOptionsResponse], error) {
	const op = "joint_bidders.Implementation.GetFilterOptions"

	years, err := handlers.HandleYearsRequestOrEmpty(ctx, op, impl.svc.GetAvailableYears)
	if err != nil {
		return nil, err
	}
	options, err := handlers.BuildFilterOptions(ctx, op, years, []string{})
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&pb.JointBiddersServiceGetFilterOptionsResponse{Options: options}), nil
}
