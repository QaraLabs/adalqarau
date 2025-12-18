package auth

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) AdminChangePassword(
	ctx context.Context,
	req *pb.AdminChangePasswordRequest,
) (*pb.AdminChangePasswordResponse, error) {
	const op = "AdminChangePassword"

	err := i.svc.AdminChangePassword(
		ctx,
		req.GetUsername(),
		req.GetNewPassword(),
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка изменения пароля",
			human_error.Internal,
		)
	}

	return &pb.AdminChangePasswordResponse{
		Message: "Пароль успешно изменен",
	}, nil
}
