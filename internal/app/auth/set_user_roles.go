package auth

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

// SetUserRoles sets the roles for a specific user (admin only).
func (i *Implementation) SetUserRoles(
	ctx context.Context,
	req *pb.SetUserRolesRequest,
) (*pb.SetUserRolesResponse, error) {
	const op = "SetUserRoles"

	var roles models.UserRoles
	if len(req.GetRoles()) > 0 {
		roles = make(models.UserRoles, len(req.GetRoles()))
		for i, roleID := range req.GetRoles() {
			roles[i] = models.UserRole(roleID)
		}
	}

	// Call the service to set user roles
	updatedRoles, err := i.svc.SetUserRoles(ctx, req.GetUsername(), roles)
	if err != nil {
		return &pb.SetUserRolesResponse{
			Success: false,
			Message: err.Error(),
			Roles:   []pb_shared.UserRole{},
		}, human_error.GetHumanErrorOrWrap(op, err, "Ошибка при установке ролей пользователя", human_error.Internal)
	}

	// Convert UserRoles back to int32 array for protobuf response
	roleIDs := make([]pb_shared.UserRole, len(updatedRoles))
	for i, role := range updatedRoles {
		roleIDs[i] = pb_shared.UserRole(role)
	}

	return &pb.SetUserRolesResponse{
		Success: true,
		Message: "User roles updated successfully",
		Roles:   roleIDs,
	}, nil
}
