package auth

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
)

func (impl *Implementation) GetUsers(
	ctx context.Context,
	_ *connect.Request[pb.GetUsersRequest],
) (*connect.Response[pb.GetUsersResponse], error) {
	const op = "auth.Implementation.GetUsers"

	users, err := impl.svc.GetUsers(ctx)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonUserListFailed,
			apperror.Internal,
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
