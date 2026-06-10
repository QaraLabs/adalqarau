package auth

import (
	"context"
	"log/slog"
	"strings"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/go-playground/validator/v10"
)

type loginRequestValidation struct {
	Username string `validate:"required,min=3" json:"username"`
	Password string `validate:"required,min=6" json:"password"`
}

func (impl *Implementation) Login(
	ctx context.Context,
	req *connect.Request[pb.LoginRequest],
) (*connect.Response[pb.LoginResponse], error) {
	const op = "auth.Implementation.Login"

	reqValidation := loginRequestValidation{
		Username: req.Msg.GetUsername(),
		Password: req.Msg.GetPassword(),
	}

	validate := validator.New()
	if err := validate.Struct(reqValidation); err != nil {
		return nil, human_error.BadRequest(err, "Ошибка валидации данных входа")
	}

	token, user, err := impl.svc.Login(ctx, auth.User{
		Username: req.Msg.GetUsername(),
		Password: req.Msg.GetPassword(),
	})
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "invalid credentials") ||
			strings.Contains(errMsg, "user not found") {
			logger.Warn(ctx, "Failed login attempt",
				slog.String("username", req.Msg.GetUsername()),
				logger.WithError(err))
			return nil, human_error.Unauthorized(err, "Неверное имя пользователя или пароль")
		}
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Внутренняя ошибка при входе в систему. Обратитесь к администратору.",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.LoginResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresIn:    token.ExpiresIn,
		User:         toProtoUser(user),
	}), nil
}
