package auth

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
)

// UpdateUserName updates the display name for a specific user (admin only).
func (impl *Implementation) UpdateUserName(
	ctx context.Context,
	req *connect.Request[pb.UpdateUserNameRequest],
) (*connect.Response[pb.UpdateUserNameResponse], error) {
	const op = "auth.Implementation.UpdateUserName"

	updatedName, err := impl.svc.UpdateUserName(ctx, req.Msg.GetUsername(), req.Msg.GetName())
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonUserNameUpdateFailed,
			apperror.Internal,
		)
	}

	return connect.NewResponse(&pb.UpdateUserNameResponse{
		Name: updatedName,
	}), nil
}
