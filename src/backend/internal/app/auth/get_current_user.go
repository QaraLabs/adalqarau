package auth

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetCurrentUser(
	ctx context.Context,
	_ *connect.Request[pb.GetCurrentUserRequest],
) (*connect.Response[pb.GetCurrentUserResponse], error) {
	const op = "auth.Implementation.GetCurrentUser"

	user, canManageSelf, err := impl.svc.GetCurrentUser(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка получения текущего пользователя",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.GetCurrentUserResponse{
		User:          toProtoUser(user),
		CanManageSelf: canManageSelf,
	}), nil
}
