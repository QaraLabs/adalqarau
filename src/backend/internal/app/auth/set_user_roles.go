package auth

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
)

func (impl *Implementation) SetUserRoles(
	ctx context.Context,
	req *connect.Request[pb.SetUserRolesRequest],
) (*connect.Response[pb.SetUserRolesResponse], error) {
	const op = "auth.Implementation.SetUserRoles"

	roles := toUserRoles(req.Msg.GetRoles())

	updatedRoles, err := impl.svc.SetUserRoles(ctx, req.Msg.GetUsername(), roles)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonUserRolesUpdateFailed,
			apperror.Internal,
		)
	}

	return connect.NewResponse(&pb.SetUserRolesResponse{
		Roles: toProtoRoles(updatedRoles),
	}), nil
}
