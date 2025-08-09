package auth

import (
	"context"
	"fmt"

	pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
)

func (i *Implementation) ValidateToken(
	ctx context.Context,
	req *pb.ValidateTokenRequest,
) (*pb.ValidateTokenResponse, error) {
	const op = "ValidateToken"

	valid, user, expiresAt, err := i.svc.ValidateToken(ctx, req.GetAccessToken())
	if err != nil {
		// If service already returned a human error, just wrap it with operation name
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	roleIDs := make([]pb_shared.UserRole, len(user.Roles))
	for i, role := range user.Roles {
		roleIDs[i] = pb_shared.UserRole(role)
	}

	return &pb.ValidateTokenResponse{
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
	}, nil
}
