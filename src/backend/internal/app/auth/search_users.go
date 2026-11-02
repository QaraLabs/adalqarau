package auth

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
)

func (impl *Implementation) SearchUsers(
	ctx context.Context,
	req *connect.Request[pb.SearchUsersRequest],
) (*connect.Response[pb.SearchUsersResponse], error) {
	const op = "auth.Implementation.SearchUsers"

	role := auth.UserRole(req.Msg.GetRole())

	users, err := impl.svc.SearchUsers(ctx, req.Msg.GetSearch(), role)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonUserSearchFailed,
			apperror.Internal,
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
