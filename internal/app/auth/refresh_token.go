package auth

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	pbshared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) RefreshToken(
	ctx context.Context,
	req *pb.RefreshTokenRequest,
) (*pb.RefreshTokenResponse, error) {
	const op = "RefreshToken"

	token, user, err := i.svc.RefreshToken(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка обновления токена",
			human_error.Internal,
		)
	}

	roleIDs := make([]pbshared.UserRole, len(user.Roles))
	for i, role := range user.Roles {
		roleIDs[i] = pbshared.UserRole(role)
	}

	return &pb.RefreshTokenResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresIn:    token.ExpiresIn,
		User: &pb.User{
			Username:          user.Username,
			Name:              user.Name,
			Roles:             roleIDs,
			Regions:           user.Regions.ToProto(),
			TelegramConnected: user.TelegramConnected,
		},
	}, nil
}
