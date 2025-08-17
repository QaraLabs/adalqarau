package auth

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/auth"

	pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	pbshared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

// SetUserRoles sets the roles for a specific user (admin only).
func (i *Implementation) SetUserRoles(
	ctx context.Context,
	req *pb.SetUserRolesRequest,
) (*pb.SetUserRolesResponse, error) {
	const op = "SetUserRoles"

	var roles auth.UserRoles
	if len(req.GetRoles()) > 0 {
		roles = make(auth.UserRoles, len(req.GetRoles()))
		for idx, roleID := range req.GetRoles() {
			roles[idx] = auth.UserRole(roleID)
		}
	}

	// Call the service to set user roles
	updatedRoles, err := i.svc.SetUserRoles(ctx, req.GetUsername(), roles)
	if err != nil {
		return &pb.SetUserRolesResponse{
			Roles: []pbshared.UserRole{},
		}, human_error.GetHumanErrorOrWrap(op, err, "Ошибка при установке ролей пользователя", human_error.Internal)
	}

	// Convert UserRoles back to an int32 array for protobuf response
	roleIDs := make([]pbshared.UserRole, len(updatedRoles))
	for idx, role := range updatedRoles {
		roleIDs[idx] = pbshared.UserRole(role)
	}

	return &pb.SetUserRolesResponse{
		Roles: roleIDs,
	}, nil
}
