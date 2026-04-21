package auth

import (
	modelauth "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

func toProtoRoles(roles modelauth.UserRoles) []pbshared.UserRole {
	result := make([]pbshared.UserRole, len(roles))
	for i, role := range roles {
		result[i] = pbshared.UserRole(role)
	}
	return result
}

func toProtoUser(user modelauth.User) *pb.User {
	return &pb.User{
		Username:          user.Username,
		Name:              user.Name,
		Roles:             toProtoRoles(user.Roles),
		Regions:           user.Regions.ToProto(),
		TelegramConnected: user.TelegramConnected,
	}
}

func toUserRoles(roles []pbshared.UserRole) modelauth.UserRoles {
	result := make(modelauth.UserRoles, len(roles))
	for i, role := range roles {
		result[i] = modelauth.UserRole(role)
	}
	return result
}
