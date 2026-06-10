package auth

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) DeleteUser(
	ctx context.Context,
	req *connect.Request[pb.DeleteUserRequest],
) (*connect.Response[pb.DeleteUserResponse], error) {
	const op = "auth.Implementation.DeleteUser"

	err := impl.svc.DeleteUser(ctx, req.Msg.GetUsername())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка удаления пользователя",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.DeleteUserResponse{
		Message: "Пользователь успешно удален",
	}), nil
}
