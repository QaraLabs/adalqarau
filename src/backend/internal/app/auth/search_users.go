package auth

import (
	"context"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"
	pb "github.com/DACA-Project/daca/src/backend/internal/pb/auth/v1"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

// SearchUsers returns a filtered list of users (admin only).
func (i *Implementation) SearchUsers(
	ctx context.Context,
	req *connect.Request[pb.SearchUsersRequest],
) (*connect.Response[pb.SearchUsersResponse], error) {
	const op = "SearchUsers"

	// Convert proto role to model role
	role := auth.UserRole(req.Msg.GetRole())

	users, err := i.svc.SearchUsers(ctx, req.Msg.GetSearch(), role)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка при поиске пользователей",
			human_error.Internal,
		)
	}

	// Convert users to proto format
	pbUsers := make([]*pb.User, len(users))
	for idx, user := range users {
		roleIDs := make([]pbshared.UserRole, len(user.Roles))
		for i, role := range user.Roles {
			roleIDs[i] = pbshared.UserRole(role)
		}

		regions := make([]pbshared.Region, len(user.Regions))
		for i, reg := range user.Regions {
			regions[i] = pbshared.Region(reg)
		}

		pbUsers[idx] = &pb.User{
			Username:          user.Username,
			Name:              user.Name,
			Roles:             roleIDs,
			Regions:           regions,
			TelegramConnected: user.TelegramConnected,
		}
	}

	return connect.NewResponse(&pb.SearchUsersResponse{
		Users: pbUsers,
	}), nil
}
