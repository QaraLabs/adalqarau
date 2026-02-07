package auth

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/auth/v1"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

func (i *Implementation) RefreshToken(
	ctx context.Context,
	req *connect.Request[pb.RefreshTokenRequest],
) (*connect.Response[pb.RefreshTokenResponse], error) {
	const op = "RefreshToken"

	token, user, err := i.svc.RefreshToken(ctx, req.Msg.GetRefreshToken())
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

	return connect.NewResponse(&pb.RefreshTokenResponse{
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
	}), nil
}
