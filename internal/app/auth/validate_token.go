package auth

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) ValidateToken(
	ctx context.Context,
	req *pb.ValidateTokenRequest,
) (*pb.ValidateTokenResponse, error) {
	const op = "ValidateToken"

	valid, user, expiresAt, err := i.svc.ValidateToken(ctx, req.GetAccessToken())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Неверный токен авторизации",
			human_error.Internal,
		)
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
			Regions:           user.Regions,
			TelegramConnected: user.TelegramConnected,
		},
	}, nil
}
