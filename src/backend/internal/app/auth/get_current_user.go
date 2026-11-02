package auth

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
)

func (impl *Implementation) GetCurrentUser(
	ctx context.Context,
	_ *connect.Request[pb.GetCurrentUserRequest],
) (*connect.Response[pb.GetCurrentUserResponse], error) {
	const op = "auth.Implementation.GetCurrentUser"

	user, canManageSelf, err := impl.svc.GetCurrentUser(ctx)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonCurrentUserFailed,
			apperror.Internal,
		)
	}

	return connect.NewResponse(&pb.GetCurrentUserResponse{
		User:          toProtoUser(user),
		CanManageSelf: canManageSelf,
	}), nil
}
