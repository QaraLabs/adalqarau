package auth

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetUsers(
	ctx context.Context,
	_ *connect.Request[pb.GetUsersRequest],
) (*connect.Response[pb.GetUsersResponse], error) {
	const op = "auth.Implementation.GetUsers"

	users, err := impl.svc.GetUsers(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка получения списка пользователей",
			human_error.Internal,
		)
	}

	pbUsers := make([]*pb.User, len(users))
	for i, user := range users {
		pbUsers[i] = toProtoUser(user)
	}

	return connect.NewResponse(&pb.GetUsersResponse{
		Users: pbUsers,
	}), nil
}
