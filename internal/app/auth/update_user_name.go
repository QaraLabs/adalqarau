package auth

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

// UpdateUserName updates the display name for a specific user (admin only).
func (i *Implementation) UpdateUserName(
	ctx context.Context,
	req *pb.UpdateUserNameRequest,
) (*pb.UpdateUserNameResponse, error) {
	const op = "UpdateUserName"

	updatedName, err := i.svc.UpdateUserName(ctx, req.GetUsername(), req.GetName())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка при обновлении имени пользователя",
			human_error.Internal,
		)
	}

	return &pb.UpdateUserNameResponse{
		Name: updatedName,
	}, nil
}
