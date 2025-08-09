package auth

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) ChangePassword(
	ctx context.Context,
	req *pb.ChangePasswordRequest,
) (*pb.ChangePasswordResponse, error) {
	const op = "ChangePassword"

	err := i.svc.ChangePassword(
		ctx,
		req.GetUsername(),
		req.GetCurrentPassword(),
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

	return &pb.ChangePasswordResponse{
		Message: "Пароль успешно изменен",
	}, nil
}
