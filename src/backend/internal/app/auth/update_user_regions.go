package auth

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) UpdateUserRegions(
	ctx context.Context,
	req *connect.Request[pb.UpdateUserRegionsRequest],
) (*connect.Response[pb.UpdateUserRegionsResponse], error) {
	const op = "auth.Implementation.UpdateUserRegions"

	// Convert protobuf regions to model regions
	regions := region.FromProtoSlice(req.Msg.GetRegions())

	// Call the service layer to update user regions
	updatedRegions, err := impl.svc.UpdateUserRegions(ctx, req.Msg.GetUsername(), regions)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка при обновлении регионов пользователя",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.UpdateUserRegionsResponse{
		Regions: updatedRegions.ToProto(),
	}), nil
}
