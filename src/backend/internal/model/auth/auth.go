package auth

import (
	"slices"

	"github.com/DACA-Project/daca/src/backend/internal/model/region"
	pbauth "github.com/DACA-Project/daca/src/backend/internal/pb/auth/v1"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
)

// UserRole представляет роль пользователя в системе.
type UserRole int32

const (
	UserRoleUnspecified UserRole = 0
	UserRoleUser        UserRole = 1
	UserRoleAdmin       UserRole = 2
	UserRoleViewer      UserRole = 3
)

// String возвращает строковое представление роли.
func (r UserRole) String() string {
	switch r {
	case UserRoleUnspecified:
		return "unspecified"
	case UserRoleUser:
		return "user"
	case UserRoleAdmin:
		return "admin"
	case UserRoleViewer:
		return "viewer"
	default:
		return "unknown"
	}
}

// IsAdmin проверяет, является ли роль администраторской.
func (r UserRole) IsAdmin() bool {
	return r == UserRoleAdmin
}

func (r UserRole) IsViewer() bool {
	return r == UserRoleViewer
}

// UserRoleFromString создает UserRole из строки.
func UserRoleFromString(s string) UserRole {
	switch s {
	case "user":
		return UserRoleUser
	case "admin":
		return UserRoleAdmin
	case "viewer":
		return UserRoleViewer

	default:
		return UserRoleUser // default to user role.
	}
}

// ToProto converts UserRole to protobuf UserRole.
func (r UserRole) ToProto() pbshared.UserRole {
	switch r {
	case UserRoleUnspecified:
		return pbshared.UserRole_USER_ROLE_UNSPECIFIED
	case UserRoleUser:
		return pbshared.UserRole_USER_ROLE_USER
	case UserRoleAdmin:
		return pbshared.UserRole_USER_ROLE_ADMIN
	case UserRoleViewer:
		return pbshared.UserRole_USER_ROLE_VIEWER
	default:
		return pbshared.UserRole_USER_ROLE_UNSPECIFIED
	}
}

// UserRoleFromProto creates UserRole from protobuf UserRole.
func UserRoleFromProto(pbRole pbshared.UserRole) UserRole {
	switch pbRole {
	case pbshared.UserRole_USER_ROLE_USER:
		return UserRoleUser
	case pbshared.UserRole_USER_ROLE_ADMIN:
		return UserRoleAdmin
	case pbshared.UserRole_USER_ROLE_UNSPECIFIED:
		return UserRoleUser // default to user role
	case pbshared.UserRole_USER_ROLE_VIEWER:
		return UserRoleViewer

	default:
		return UserRoleUser // default to user role
	}
}

// UserRoles представляет набор ролей пользователя.
type UserRoles []UserRole

// HasRole проверяет, есть ли у пользователя указанная роль.
func (roles UserRoles) HasRole(role UserRole) bool {
	return slices.Contains(roles, role)
}

// IsAdmin проверяет, есть ли у пользователя роль администратора.
func (roles UserRoles) IsAdmin() bool {
	return roles.HasRole(UserRoleAdmin)
}

func (roles UserRoles) IsViewer() bool {
	return roles.HasRole(UserRoleViewer)
}

// Strings возвращает строковые представления всех ролей.
func (roles UserRoles) Strings() []string {
	result := make([]string, len(roles))
	for i, role := range roles {
		result[i] = role.String()
	}
	return result
}

// ToProto converts UserRoles to protobuf UserRole slice.
func (roles UserRoles) ToProto() []pbshared.UserRole {
	result := make([]pbshared.UserRole, len(roles))
	for i, role := range roles {
		result[i] = role.ToProto()
	}
	return result
}

// UserRolesFromProto creates UserRoles from protobuf UserRole slice.
func UserRolesFromProto(pbRoles []pbshared.UserRole) UserRoles {
	result := make(UserRoles, len(pbRoles))
	for i, pbRole := range pbRoles {
		result[i] = UserRoleFromProto(pbRole)
	}
	return result
}

type User struct {
	ID                int32
	Username          string
	Password          string
	Regions           region.Regions
	Name              string
	Roles             UserRoles
	TelegramConnected bool
}

// ToProto converts User to protobuf User.
func (u *User) ToProto() *pbauth.User {
	return &pbauth.User{
		Username:          u.Username,
		Name:              u.Name,
		Roles:             u.Roles.ToProto(),
		Regions:           u.Regions.ToProto(),
		TelegramConnected: u.TelegramConnected,
	}
}

// UserFromProto creates User from protobuf User.
func UserFromProto(pbUser *pbauth.User) *User {
	if pbUser == nil {
		return nil
	}
	return &User{
		Username:          pbUser.GetUsername(),
		Name:              pbUser.GetName(),
		Roles:             UserRolesFromProto(pbUser.GetRoles()),
		Regions:           region.FromProtoSlice(pbUser.GetRegions()),
		TelegramConnected: pbUser.GetTelegramConnected(),
	}
}

type Token struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
}

// ToProto converts Token to protobuf LoginResponse.
func (t *Token) ToProto(user *User) *pbauth.LoginResponse {
	var pbUser *pbauth.User
	if user != nil {
		pbUser = user.ToProto()
	}
	return &pbauth.LoginResponse{
		AccessToken:  t.AccessToken,
		RefreshToken: t.RefreshToken,
		ExpiresIn:    t.ExpiresIn,
		User:         pbUser,
	}
}

// TokenFromProto creates Token from protobuf LoginResponse.
func TokenFromProto(pbResponse *pbauth.LoginResponse) (*Token, *User) {
	if pbResponse == nil {
		return nil, nil
	}
	token := &Token{
		AccessToken:  pbResponse.GetAccessToken(),
		RefreshToken: pbResponse.GetRefreshToken(),
		ExpiresIn:    pbResponse.GetExpiresIn(),
	}
	user := UserFromProto(pbResponse.GetUser())
	return token, user
}
