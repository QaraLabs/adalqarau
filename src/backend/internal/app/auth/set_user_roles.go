package auth

import (
	"context"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/auth/v1"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

// SetUserRoles sets the roles for a specific user (admin only).
func (i *Implementation) SetUserRoles(
	ctx context.Context,
	req *connect.Request[pb.SetUserRolesRequest],
) (*connect.Response[pb.SetUserRolesResponse], error) {
	const op = "SetUserRoles"

	var roles auth.UserRoles
	if len(req.Msg.GetRoles()) > 0 {
		roles = make(auth.UserRoles, len(req.Msg.GetRoles()))
		for idx, roleID := range req.Msg.GetRoles() {
			roles[idx] = auth.UserRole(roleID)
		}
	}

	// Call the service to set user roles
	updatedRoles, err := i.svc.SetUserRoles(ctx, req.Msg.GetUsername(), roles)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Ошибка при установке ролей пользователя",
			human_error.Internal,
		)
	}

	// Convert UserRoles back to an int32 array for protobuf response
	roleIDs := make([]pbshared.UserRole, len(updatedRoles))
	for idx, role := range updatedRoles {
		roleIDs[idx] = pbshared.UserRole(role)
	}

	return connect.NewResponse(&pb.SetUserRolesResponse{
		Roles: roleIDs,
	}), nil
}
