package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) SignInWithGoogle(
	ctx context.Context,
	req *connect.Request[pb.SignInWithGoogleRequest],
) (*connect.Response[pb.SignInWithGoogleResponse], error) {
	const op = "auth.Implementation.SignInWithGoogle"

	if impl.googleSignIn == nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			errors.New("google sign-in is unavailable"),
			"Вход через Google недоступен",
			human_error.Internal,
		)
	}
	credential := strings.TrimSpace(req.Msg.GetCredential())
	if credential == "" || len(credential) > 16*1024 {
		return nil, human_error.BadRequest(
			errors.New("invalid google credential"),
			"Неверные данные входа через Google",
		)
	}
	accessToken, refreshToken, err := impl.googleSignIn(ctx, credential)
	if err != nil {
		return nil, human_error.Unauthorized(
			fmt.Errorf("%s: %w", op, err),
			"Не удалось выполнить вход через Google",
		)
	}
	return connect.NewResponse(&pb.SignInWithGoogleResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}), nil
}
