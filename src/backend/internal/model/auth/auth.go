package auth

import (
	"slices"
	"strings"

	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

const ProviderGoogle = "google"

// UserRole представляет роль пользователя в системе.
type UserRole int32

const (
	UserRoleUnspecified UserRole = 0
	UserRoleUser        UserRole = 1
	UserRoleAdmin       UserRole = 2
	UserRoleViewer      UserRole = 3
	UserRoleParticipant UserRole = 4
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
	case UserRoleParticipant:
		return "participant"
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
	case "participant":
		return UserRoleParticipant

	default:
		return UserRoleUser // default to user role.
	}
}

// UserRoles представляет набор ролей пользователя.
type UserRoles []UserRole

// HasRole проверяет, есть ли у пользователя указанная роль.
func (roles UserRoles) HasRole(role UserRole) bool {
	return lo.Contains(roles, role)
}

func (roles UserRoles) Overlaps(allowed UserRoles) bool {
	return slices.ContainsFunc(roles, allowed.HasRole)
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

func (roles UserRoles) IsParticipantOnly() bool {
	return roles.HasRole(UserRoleParticipant) &&
		!roles.Overlaps(UserRoles{UserRoleUser, UserRoleAdmin, UserRoleViewer})
}

// Strings возвращает строковые представления всех ролей.
func (roles UserRoles) Strings() []string {
	return lo.Map(roles, func(r UserRole, _ int) string { return r.String() })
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
