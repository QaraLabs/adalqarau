package auth

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/model/region"

	pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	pbshared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/go-playground/validator/v10"
)

// RegisterRequest validation struct.
type registerRequestValidation struct {
	Username string `validate:"required,min=3,max=50"  json:"username"`
	Password string `validate:"required,min=6"         json:"password"`
	Name     string `validate:"required,min=2,max=100" json:"name"`
}

func (i *Implementation) Register(
	ctx context.Context,
	req *pb.RegisterRequest,
) (*pb.RegisterResponse, error) {
	const op = "Register"

	// Validate basic fields using struct validation
	reqValidation := registerRequestValidation{
		Username: req.GetUsername(),
		Password: req.GetPassword(),
		Name:     req.GetName(),
	}

	validate := validator.New()
	if err := validate.Struct(reqValidation); err != nil {
		return nil, human_error.BadRequest(err, "Ошибка валидации данных регистрации")
	}

	// Validate regions
	for _, pbRegion := range req.GetRegions() {
		reg := region.FromProto(pbRegion)
		if !reg.IsValid() {
			return nil, human_error.BadRequest(nil, "недопустимый регион")
		}
	}

	// Validate roles
	for _, roleID := range req.GetRoles() {
		role := auth.UserRole(roleID)
		if role != auth.UserRoleUser && role != auth.UserRoleAdmin && role != auth.UserRoleViewer {
			return nil, human_error.BadRequest(nil, "недопустимая роль")
		}
	}

	var roles auth.UserRoles
	if len(req.GetRoles()) > 0 {
		roles = make(auth.UserRoles, len(req.GetRoles()))
		for i, roleID := range req.GetRoles() {
			roles[i] = auth.UserRole(roleID)
		}
	}
	// If no roles specified, service will default to user role

	user := auth.User{
		Username: req.GetUsername(),
		Password: req.GetPassword(),
		Name:     req.GetName(),
		Regions:  region.FromProtoSlice(req.GetRegions()),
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

	roleIDs := make([]pbshared.UserRole, len(user.Roles))
	for i, role := range user.Roles {
		roleIDs[i] = pbshared.UserRole(role)
	}

	return &pb.RegisterResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresIn:    token.ExpiresIn,
		User: &pb.User{
			Username:          user.Username,
			Name:              user.Name,
			Roles:             roleIDs,
			Regions:           user.Regions.ToProto(),
			TelegramConnected: false, // Default to false, can be updated later
		},
	}, nil
}
