package jointbidders

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.JointBiddersServiceGetFilterOptionsRequest],
) (*connect.Response[pb.JointBiddersServiceGetFilterOptionsResponse], error) {
	const op = "joint_bidders.Implementation.GetFilterOptions"

	resp, err := handlers.HandleYearsRequestOrEmpty(
		ctx,
		op,
		impl.svc.GetAvailableYears,
		func(years []int32) *pb.JointBiddersServiceGetFilterOptionsResponse {
			return &pb.JointBiddersServiceGetFilterOptionsResponse{Options: &pbshared.FilterOptions{
				Years: years, TradeMethods: []string{}, Months: []int32{}, Regions: []pbshared.Region{},
			}}
		},
		"Нет доступных годов",
	)
	if err != nil {
		return nil, err
	}
	resp.Options, err = handlers.BuildFilterOptions(ctx, op, resp.GetOptions().GetYears(), []string{})
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
