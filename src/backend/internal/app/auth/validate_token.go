package auth

import (
	"context"
	"fmt"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/auth/v1"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
)

func (i *Implementation) ValidateToken(
	ctx context.Context,
	req *connect.Request[pb.ValidateTokenRequest],
) (*connect.Response[pb.ValidateTokenResponse], error) {
	const op = "ValidateToken"

	valid, user, expiresAt, err := i.svc.ValidateToken(ctx, req.Msg.GetAccessToken())
	if err != nil {
		// If service already returned a human error, just wrap it with operation name
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	roleIDs := make([]pbshared.UserRole, len(user.Roles))
	for idx, role := range user.Roles {
		roleIDs[idx] = pbshared.UserRole(role)
	}

	return connect.NewResponse(&pb.ValidateTokenResponse{
		Valid:     valid,
		Username:  user.Username,
		ExpiresAt: expiresAt,
		User: &pb.User{
			Username:          user.Username,
			Name:              user.Name,
			Roles:             roleIDs,
			Regions:           user.Regions.ToProto(),
			TelegramConnected: user.TelegramConnected,
		},
	}), nil
}
