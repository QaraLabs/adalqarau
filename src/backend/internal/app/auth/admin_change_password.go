package auth

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) AdminChangePassword(
	ctx context.Context,
	req *connect.Request[pb.AdminChangePasswordRequest],
) (*connect.Response[pb.AdminChangePasswordResponse], error) {
	const op = "auth.Implementation.AdminChangePassword"

	err := impl.svc.AdminChangePassword(
		ctx,
		req.Msg.GetUsername(),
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

	return connect.NewResponse(&pb.AdminChangePasswordResponse{
		Message: "Пароль успешно изменен",
	}), nil
}
