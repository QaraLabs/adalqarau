package auth

import (
	"context"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/go-playground/validator/v10"
)

type registerRequestValidation struct {
	Username string `validate:"required,min=3,max=50"  json:"username"`
	Password string `validate:"required,min=6"         json:"password"`
	Name     string `validate:"required,min=2,max=100" json:"name"`
}

func (impl *Implementation) Register(
	ctx context.Context,
	req *connect.Request[pb.RegisterRequest],
) (*connect.Response[pb.RegisterResponse], error) {
	const op = "auth.Implementation.Register"

	reqValidation := registerRequestValidation{
		Username: req.Msg.GetUsername(),
		Password: req.Msg.GetPassword(),
		Name:     req.Msg.GetName(),
	}

	validate := validator.New()
	if err := validate.Struct(reqValidation); err != nil {
		return nil, human_error.BadRequest(err, "Ошибка валидации данных регистрации")
	}

	for _, pbRegion := range req.Msg.GetRegions() {
		reg := region.FromProto(pbRegion)
		if !reg.IsValid() {
			return nil, human_error.BadRequest(nil, "недопустимый регион")
		}
	}

	for _, roleID := range req.Msg.GetRoles() {
		role := auth.UserRole(roleID)
		if role != auth.UserRoleUser && role != auth.UserRoleAdmin && role != auth.UserRoleViewer {
			return nil, human_error.BadRequest(nil, "недопустимая роль")
		}
	}

	user := auth.User{
		Username: req.Msg.GetUsername(),
		Password: req.Msg.GetPassword(),
		Name:     req.Msg.GetName(),
		Regions:  region.FromProtoSlice(req.Msg.GetRegions()),
		Roles:    toUserRoles(req.Msg.GetRoles()),
	}
	token, err := impl.svc.Register(ctx, user)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка регистрации пользователя",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.RegisterResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresIn:    token.ExpiresIn,
		User:         toProtoUser(user),
	}), nil
}
