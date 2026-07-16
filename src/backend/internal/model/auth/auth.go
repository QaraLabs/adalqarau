package auth

import (
	"strings"

	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	pbauth "github.com/QaraLabs/adalqarau/src/backend/internal/pb/auth/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

const (
	ProviderGoogle = "google"
	ProviderE2E    = "e2e"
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
	return lo.Contains(roles, role)
}

func (roles UserRoles) Overlaps(allowed UserRoles) bool {
	for _, role := range roles {
		if allowed.HasRole(role) {
			return true
		}
	}

	return false
}

// IsAdmin проверяет, есть ли у пользователя роль администратора.
func (roles UserRoles) IsAdmin() bool {
	return roles.HasRole(UserRoleAdmin)
}

func (roles UserRoles) IsViewer() bool {
	return roles.HasRole(UserRoleViewer)
}

func (roles UserRoles) IsViewerOnly() bool {
	if len(roles) == 0 {
		return false
	}
	for _, role := range roles {
		if role != UserRoleViewer {
			return false
		}
	}
	return true
}

// Strings возвращает строковые представления всех ролей.
func (roles UserRoles) Strings() []string {
	return lo.Map(roles, func(r UserRole, _ int) string { return r.String() })
}

// ToProto converts UserRoles to protobuf UserRole slice.
func (roles UserRoles) ToProto() []pbshared.UserRole {
	return lo.Map(roles, func(r UserRole, _ int) pbshared.UserRole { return r.ToProto() })
}

// UserRolesFromProto creates UserRoles from protobuf UserRole slice.
func UserRolesFromProto(pbRoles []pbshared.UserRole) UserRoles {
	return lo.Map(
		pbRoles,
		func(r pbshared.UserRole, _ int) UserRole { return UserRoleFromProto(r) },
	)
}

type User struct {
	ID                int32
	Username          string
	Provider          string
	GoogleSub         string
	GoogleEmail       string
	Regions           region.Regions
	Name              string
	Roles             UserRoles
	TelegramConnected bool
	IsE2E             bool
	E2ERunID          string
}

// ToProto converts User to protobuf User.
func (u *User) ToProto() *pbauth.User {
	return &pbauth.User{
		Username:          u.Username,
		Name:              u.Name,
		Roles:             u.Roles.ToProto(),
		Regions:           u.Regions.ToProto(),
		TelegramConnected: u.TelegramConnected,
		Provider:          u.Provider,
		GoogleEmail:       u.GoogleEmail,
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
		Provider:          pbUser.GetProvider(),
		GoogleEmail:       pbUser.GetGoogleEmail(),
	}
}

func (u *User) NormalizeGoogleIdentity() {
	u.Provider = strings.TrimSpace(u.Provider)
	if u.Provider == "" {
		u.Provider = ProviderGoogle
	}
	u.GoogleSub = strings.TrimSpace(u.GoogleSub)
	u.GoogleEmail = strings.ToLower(strings.TrimSpace(u.GoogleEmail))
	u.Username = strings.ToLower(strings.TrimSpace(u.Username))
	if u.Username == "" {
		u.Username = u.GoogleEmail
	}
	if len(u.Roles) == 0 {
		u.Roles = UserRoles{UserRoleViewer}
	}
}
