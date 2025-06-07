package models_test

import (
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
)

func TestUserRole_String(t *testing.T) {
	tests := []struct {
		name string
		role models.UserRole
		want string
	}{
		{
			name: "User role",
			role: models.UserRoleUser,
			want: "user",
		},
		{
			name: "Admin role",
			role: models.UserRoleAdmin,
			want: "admin",
		},
		{
			name: "Unknown role",
			role: models.UserRole(999),
			want: "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.role.String(); got != tt.want {
				t.Errorf("UserRole.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUserRole_IsAdmin(t *testing.T) {
	tests := []struct {
		name string
		role models.UserRole
		want bool
	}{
		{
			name: "Admin role is admin",
			role: models.UserRoleAdmin,
			want: true,
		},
		{
			name: "User role is not admin",
			role: models.UserRoleUser,
			want: false,
		},
		{
			name: "Unknown role is not admin",
			role: models.UserRole(999),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.role.IsAdmin(); got != tt.want {
				t.Errorf("UserRole.IsAdmin() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUserRoleFromString(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want models.UserRole
	}{
		{
			name: "Parse user role",
			s:    "user",
			want: models.UserRoleUser,
		},
		{
			name: "Parse admin role",
			s:    "admin",
			want: models.UserRoleAdmin,
		},
		{
			name: "Unknown string defaults to user",
			s:    "unknown",
			want: models.UserRoleUser,
		},
		{
			name: "Empty string defaults to user",
			s:    "",
			want: models.UserRoleUser,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := models.UserRoleFromString(tt.s); got != tt.want {
				t.Errorf("UserRoleFromString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUserRoles_HasRole(t *testing.T) {
	tests := []struct {
		name  string
		roles models.UserRoles
		role  models.UserRole
		want  bool
	}{
		{
			name:  "Has user role",
			roles: models.UserRoles{models.UserRoleUser},
			role:  models.UserRoleUser,
			want:  true,
		},
		{
			name:  "Has admin role",
			roles: models.UserRoles{models.UserRoleUser, models.UserRoleAdmin},
			role:  models.UserRoleAdmin,
			want:  true,
		},
		{
			name:  "Does not have role",
			roles: models.UserRoles{models.UserRoleUser},
			role:  models.UserRoleAdmin,
			want:  false,
		},
		{
			name:  "Empty roles",
			roles: models.UserRoles{},
			role:  models.UserRoleUser,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.roles.HasRole(tt.role); got != tt.want {
				t.Errorf("UserRoles.HasRole() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUserRoles_IsAdmin(t *testing.T) {
	tests := []struct {
		name  string
		roles models.UserRoles
		want  bool
	}{
		{
			name:  "Has admin role",
			roles: models.UserRoles{models.UserRoleUser, models.UserRoleAdmin},
			want:  true,
		},
		{
			name:  "Only admin role",
			roles: models.UserRoles{models.UserRoleAdmin},
			want:  true,
		},
		{
			name:  "Only user role",
			roles: models.UserRoles{models.UserRoleUser},
			want:  false,
		},
		{
			name:  "Empty roles",
			roles: models.UserRoles{},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.roles.IsAdmin(); got != tt.want {
				t.Errorf("UserRoles.IsAdmin() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUserRoles_Strings(t *testing.T) {
	tests := []struct {
		name  string
		roles models.UserRoles
		want  []string
	}{
		{
			name:  "Single role",
			roles: models.UserRoles{models.UserRoleUser},
			want:  []string{"user"},
		},
		{
			name:  "Multiple roles",
			roles: models.UserRoles{models.UserRoleUser, models.UserRoleAdmin},
			want:  []string{"user", "admin"},
		},
		{
			name:  "Empty roles",
			roles: models.UserRoles{},
			want:  []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.roles.Strings()
			if len(got) != len(tt.want) {
				t.Errorf("UserRoles.Strings() length = %v, want %v", len(got), len(tt.want))
				return
			}
			for i, v := range got {
				if v != tt.want[i] {
					t.Errorf("UserRoles.Strings()[%d] = %v, want %v", i, v, tt.want[i])
				}
			}
		})
	}
}

func TestUser_Fields(t *testing.T) {
	user := models.User{
		ID:       1,
		Username: "testuser",
		Password: "hashedpassword",
		Regions:  []int32{1, 2, 3},
		Name:     "Test User",
		Roles:    models.UserRoles{models.UserRoleUser, models.UserRoleAdmin},
	}

	if user.ID != 1 {
		t.Errorf("User.ID = %v, want %v", user.ID, 1)
	}
	if user.Username != "testuser" {
		t.Errorf("User.Username = %v, want %v", user.Username, "testuser")
	}
	if user.Password != "hashedpassword" {
		t.Errorf("User.Password = %v, want %v", user.Password, "hashedpassword")
	}
	if len(user.Regions) != 3 {
		t.Errorf("User.Regions length = %v, want %v", len(user.Regions), 3)
	}
	if user.Name != "Test User" {
		t.Errorf("User.Name = %v, want %v", user.Name, "Test User")
	}
	if len(user.Roles) != 2 {
		t.Errorf("User.Roles length = %v, want %v", len(user.Roles), 2)
	}
}

func TestToken_Fields(t *testing.T) {
	token := models.Token{
		AccessToken:  "access_token_value",
		RefreshToken: "refresh_token_value",
		ExpiresIn:    3600,
	}

	if token.AccessToken != "access_token_value" {
		t.Errorf("Token.AccessToken = %v, want %v", token.AccessToken, "access_token_value")
	}
	if token.RefreshToken != "refresh_token_value" {
		t.Errorf("Token.RefreshToken = %v, want %v", token.RefreshToken, "refresh_token_value")
	}
	if token.ExpiresIn != 3600 {
		t.Errorf("Token.ExpiresIn = %v, want %v", token.ExpiresIn, 3600)
	}
}
