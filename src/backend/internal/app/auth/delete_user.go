package auth

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
)

func (impl *Implementation) DeleteUser(
	ctx context.Context,
	req *connect.Request[pb.DeleteUserRequest],
) (*connect.Response[pb.DeleteUserResponse], error) {
	const op = "auth.Implementation.DeleteUser"

	err := impl.svc.DeleteUser(ctx, req.Msg.GetUsername())
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonUserDeleteFailed,
			apperror.Internal,
		)
	}

	return connect.NewResponse(&pb.DeleteUserResponse{
		Message: "Пользователь успешно удален",
	}), nil
}
