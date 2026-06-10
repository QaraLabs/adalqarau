package auth

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) SetUserRoles(
	ctx context.Context,
	req *connect.Request[pb.SetUserRolesRequest],
) (*connect.Response[pb.SetUserRolesResponse], error) {
	const op = "auth.Implementation.SetUserRoles"

	roles := toUserRoles(req.Msg.GetRoles())

	updatedRoles, err := impl.svc.SetUserRoles(ctx, req.Msg.GetUsername(), roles)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка при установке ролей пользователя",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.SetUserRolesResponse{
		Roles: toProtoRoles(updatedRoles),
	}), nil
}
