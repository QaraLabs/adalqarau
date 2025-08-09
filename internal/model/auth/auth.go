package auth

import (
	"github.com/DACA-Project/daca-api/internal/model/region"
)

// UserRole представляет роль пользователя в системе.
type UserRole int32

const (
	UserRoleUser  UserRole = 1
	UserRoleAdmin UserRole = 2
)

// String возвращает строковое представление роли.
func (r UserRole) String() string {
	switch r {
	case UserRoleUser:
		return "user"
	case UserRoleAdmin:
		return "admin"
	default:
		return "unknown"
	}
}

// IsAdmin проверяет, является ли роль администраторской.
func (r UserRole) IsAdmin() bool {
	return r == UserRoleAdmin
}

// UserRoleFromString создает UserRole из строки.
func UserRoleFromString(s string) UserRole {
	switch s {
	case "user":
		return UserRoleUser
	case "admin":
		return UserRoleAdmin
	default:
		return UserRoleUser // default to user role.
	}
}

// UserRoles представляет набор ролей пользователя.
type UserRoles []UserRole

// HasRole проверяет, есть ли у пользователя указанная роль.
func (roles UserRoles) HasRole(role UserRole) bool {
	for _, r := range roles {
		if r == role {
			return true
		}
	}
	return false
}

// IsAdmin проверяет, есть ли у пользователя роль администратора.
func (roles UserRoles) IsAdmin() bool {
	return roles.HasRole(UserRoleAdmin)
}

// Strings возвращает строковые представления всех ролей.
func (roles UserRoles) Strings() []string {
	result := make([]string, len(roles))
	for i, role := range roles {
		result[i] = role.String()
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

type Token struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
}
