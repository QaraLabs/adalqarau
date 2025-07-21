package auth

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) Register(
	ctx context.Context,
	req *pb.RegisterRequest,
) (*pb.RegisterResponse, error) {
	const op = "Register"

	var roles models.UserRoles
	if len(req.GetRoles()) > 0 {
		roles = make(models.UserRoles, len(req.GetRoles()))
		for i, roleID := range req.GetRoles() {
			roles[i] = models.UserRole(roleID)
		}
	}
	// If no roles specified, service will default to user role

	user := models.User{
		Username: req.GetUsername(),
		Password: req.GetPassword(),
		Name:     req.GetName(),
		Regions:  req.GetRegions(),
		Roles:    roles,
	}
	token, err := i.svc.Register(ctx, user)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка регистрации пользователя",
			human_error.Internal,
		)
	}

	roleIDs := make([]pb_shared.UserRole, len(user.Roles))
	for i, role := range user.Roles {
		roleIDs[i] = pb_shared.UserRole(role)
	}

	return &pb.RegisterResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresIn:    token.ExpiresIn,
		User: &pb.User{
			Username:          user.Username,
			Name:              user.Name,
			Roles:             roleIDs,
			Regions:           user.Regions,
			TelegramConnected: false, // Default to false, can be updated later
		},
	}, nil
}
