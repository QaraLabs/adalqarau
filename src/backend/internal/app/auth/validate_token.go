package auth

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
)

func (impl *Implementation) ValidateToken(
	ctx context.Context,
	req *connect.Request[pb.ValidateTokenRequest],
) (*connect.Response[pb.ValidateTokenResponse], error) {
	const op = "auth.Implementation.ValidateToken"

	valid, user, expiresAt, err := impl.svc.ValidateToken(ctx, req.Msg.GetAccessToken())
	if err != nil {
		// If service already returned a human error, just wrap it with operation name
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return connect.NewResponse(&pb.ValidateTokenResponse{
		Valid:     valid,
		Username:  user.Username,
		ExpiresAt: expiresAt,
		User:      toProtoUser(user),
	}), nil
}
