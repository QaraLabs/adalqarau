package auth

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) DeleteUser(
	ctx context.Context,
	req *pb.DeleteUserRequest,
) (*pb.DeleteUserResponse, error) {
	const op = "DeleteUser"

	err := i.svc.DeleteUser(ctx, req.GetUsername())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка удаления пользователя",
			human_error.Internal,
		)
	}

	return &pb.DeleteUserResponse{
		Message: "Пользователь успешно удален",
	}, nil
}
