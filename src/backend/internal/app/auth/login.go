package auth

import (
	"context"
	"strings"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/auth/v1"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
	"github.com/go-playground/validator/v10"
)

// LoginRequest validation struct.
type loginRequestValidation struct {
	Username string `validate:"required,min=3" json:"username"`
	Password string `validate:"required,min=6" json:"password"`
}

func (i *Implementation) Login(
	ctx context.Context,
	req *connect.Request[pb.LoginRequest],
) (*connect.Response[pb.LoginResponse], error) {
	const op = "Login"

	// Validate request DTOs at API boundary
	reqValidation := loginRequestValidation{
		Username: req.Msg.GetUsername(),
		Password: req.Msg.GetPassword(),
	}

	validate := validator.New()
	if err := validate.Struct(reqValidation); err != nil {
		return nil, human_error.BadRequest(err, "Ошибка валидации данных входа")
	}

	token, user, err := i.svc.Login(ctx, auth.User{
		Username: req.Msg.GetUsername(),
		Password: req.Msg.GetPassword(),
	}, req.Msg.GetRememberMe())
	if err != nil {
		// Check if this is an authentication failure (invalid credentials or user not found)
		errMsg := err.Error()
		if strings.Contains(errMsg, "invalid credentials") ||
			strings.Contains(errMsg, "user not found") {
			logger.Warn(ctx, "Failed login attempt",
				logger.WithString("username", req.Msg.GetUsername()),
				logger.WithError(err))
			return nil, human_error.Unauthorized(err, "Неверное имя пользователя или пароль")
		}
		// For other errors, return internal error
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Внутренняя ошибка при входе в систему. Обратитесь к администратору.",
			human_error.Internal,
		)
	}

	roleIDs := make([]pbshared.UserRole, len(user.Roles))
	for i, role := range user.Roles {
		roleIDs[i] = pbshared.UserRole(role)
	}

	return connect.NewResponse(&pb.LoginResponse{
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
