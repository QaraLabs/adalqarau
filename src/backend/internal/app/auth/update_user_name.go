package auth

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

// UpdateUserName updates the display name for a specific user (admin only).
func (impl *Implementation) UpdateUserName(
	ctx context.Context,
	req *connect.Request[pb.UpdateUserNameRequest],
) (*connect.Response[pb.UpdateUserNameResponse], error) {
	const op = "auth.Implementation.UpdateUserName"

	updatedName, err := impl.svc.UpdateUserName(ctx, req.Msg.GetUsername(), req.Msg.GetName())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка при обновлении имени пользователя",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.UpdateUserNameResponse{
		Name: updatedName,
	}), nil
}
