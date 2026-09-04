package auth

import (
	modelauth "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

func toProtoRole(role modelauth.UserRole) pbshared.UserRole {
	switch role {
	case modelauth.UserRoleUnspecified:
		return pbshared.UserRole_USER_ROLE_UNSPECIFIED
	case modelauth.UserRoleUser:
		return pbshared.UserRole_USER_ROLE_USER
	case modelauth.UserRoleAdmin:
		return pbshared.UserRole_USER_ROLE_ADMIN
	case modelauth.UserRoleViewer:
		return pbshared.UserRole_USER_ROLE_VIEWER
	case modelauth.UserRoleParticipant:
		return pbshared.UserRole_USER_ROLE_PARTICIPANT
	default:
		return pbshared.UserRole_USER_ROLE_UNSPECIFIED
	}
}

func toUserRole(role pbshared.UserRole) modelauth.UserRole {
	switch role {
	case pbshared.UserRole_USER_ROLE_USER:
		return modelauth.UserRoleUser
	case pbshared.UserRole_USER_ROLE_ADMIN:
		return modelauth.UserRoleAdmin
	case pbshared.UserRole_USER_ROLE_VIEWER:
		return modelauth.UserRoleViewer
	case pbshared.UserRole_USER_ROLE_PARTICIPANT:
		return modelauth.UserRoleParticipant
	case pbshared.UserRole_USER_ROLE_UNSPECIFIED:
		return modelauth.UserRoleUser
	default:
		return modelauth.UserRoleUser
	}
}

func toProtoRoles(roles modelauth.UserRoles) []pbshared.UserRole {
	result := make([]pbshared.UserRole, len(roles))
	for i, role := range roles {
		result[i] = toProtoRole(role)
	}
	return result
}

func toProtoUser(user modelauth.User) *pb.User {
	return &pb.User{
		Username:          user.Username,
		Name:              user.Name,
		Roles:             toProtoRoles(user.Roles),
		Regions:           toProtoRegions(user.Regions),
		TelegramConnected: user.TelegramConnected,
		Provider:          user.Provider,
		GoogleEmail:       user.GoogleEmail,
	}
}

func toUser(user *pb.User) *modelauth.User {
	if user == nil {
		return nil
	}

	return &modelauth.User{
		Username:          user.GetUsername(),
		Name:              user.GetName(),
		Roles:             toUserRoles(user.GetRoles()),
		Regions:           toRegions(user.GetRegions()),
		TelegramConnected: user.GetTelegramConnected(),
		Provider:          user.GetProvider(),
		GoogleEmail:       user.GetGoogleEmail(),
	}
}

func toProtoRegions(regions region.Regions) []pbshared.Region {
	result := make([]pbshared.Region, len(regions))
	for i, item := range regions {
		result[i] = pbshared.Region(item)
	}
	return result
}

func toRegions(regions []pbshared.Region) region.Regions {
	result := make(region.Regions, len(regions))
	for i, item := range regions {
		result[i] = region.Region(item)
	}
	return result
}

func toUserRoles(roles []pbshared.UserRole) modelauth.UserRoles {
	result := make(modelauth.UserRoles, len(roles))
	for i, role := range roles {
		result[i] = toUserRole(role)
	}
	return result
}
