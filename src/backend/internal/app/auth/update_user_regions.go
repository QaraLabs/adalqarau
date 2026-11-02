package auth

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
)

func (impl *Implementation) UpdateUserRegions(
	ctx context.Context,
	req *connect.Request[pb.UpdateUserRegionsRequest],
) (*connect.Response[pb.UpdateUserRegionsResponse], error) {
	const op = "auth.Implementation.UpdateUserRegions"

	// Convert protobuf regions to model regions
	regions := toRegions(req.Msg.GetRegions())

	// Call the service layer to update user regions
	updatedRegions, err := impl.svc.UpdateUserRegions(ctx, req.Msg.GetUsername(), regions)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonUserRegionsUpdateFailed,
			apperror.Internal,
		)
	}

	return connect.NewResponse(&pb.UpdateUserRegionsResponse{
		Regions: toProtoRegions(updatedRegions),
	}), nil
}
