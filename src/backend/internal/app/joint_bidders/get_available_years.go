package jointbidders

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/joint_bidders/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
)

func (impl *Implementation) GetAvailableYears(
	ctx context.Context,
	_ *connect.Request[pb.GetAvailableYearsRequest],
) (*connect.Response[pb.GetAvailableYearsResponse], error) {
	const op = "joint_bidders.Implementation.GetAvailableYears"

	resp, err := handlers.HandleYearsRequestOrEmpty(
		ctx,
		op,
		impl.svc.GetAvailableYears,
		func(years []int32) *pb.GetAvailableYearsResponse {
			return &pb.GetAvailableYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}
