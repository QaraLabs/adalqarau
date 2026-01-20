package auth

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) DeleteUser(
	ctx context.Context,
	req *connect.Request[pb.DeleteUserRequest],
) (*connect.Response[pb.DeleteUserResponse], error) {
	const op = "DeleteUser"

	err := i.svc.DeleteUser(ctx, req.Msg.GetUsername())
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
