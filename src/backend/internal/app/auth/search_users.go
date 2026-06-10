package auth

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) SearchUsers(
	ctx context.Context,
	req *connect.Request[pb.SearchUsersRequest],
) (*connect.Response[pb.SearchUsersResponse], error) {
	const op = "auth.Implementation.SearchUsers"

	role := auth.UserRole(req.Msg.GetRole())

	users, err := impl.svc.SearchUsers(ctx, req.Msg.GetSearch(), role)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка при поиске пользователей",
			human_error.Internal,
		)
	}

	pbUsers := make([]*pb.User, len(users))
	for idx, user := range users {
		pbUsers[idx] = toProtoUser(user)
	}

	return connect.NewResponse(&pb.SearchUsersResponse{
		Users: pbUsers,
	}), nil
}
