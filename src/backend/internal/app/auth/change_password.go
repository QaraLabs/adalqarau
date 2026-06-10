package auth

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) ChangePassword(
	ctx context.Context,
	req *connect.Request[pb.ChangePasswordRequest],
) (*connect.Response[pb.ChangePasswordResponse], error) {
	const op = "auth.Implementation.ChangePassword"

	err := impl.svc.ChangePassword(
		ctx,
		req.Msg.GetUsername(),
		req.Msg.GetCurrentPassword(),
		req.Msg.GetNewPassword(),
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка изменения пароля",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.ChangePasswordResponse{
		Message: "Пароль успешно изменен",
	}), nil
}
