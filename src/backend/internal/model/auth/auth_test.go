package auth_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/stretchr/testify/assert"
)

func TestUserRole_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		role auth.UserRole
		want string
	}{
		{
			name: "User role",
			role: auth.UserRoleUser,
			want: "user",
		},
		{
			name: "Admin role",
			role: auth.UserRoleAdmin,
			want: "admin",
		},
		{
			name: "Unknown role",
			role: auth.UserRole(999),
			want: "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tt.role.String())
		})
	}
}

func TestUserRole_IsAdmin(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		role auth.UserRole
		want bool
	}{
		{
			name: "Admin role is admin",
			role: auth.UserRoleAdmin,
			want: true,
		},
		{
			name: "User role is not admin",
			role: auth.UserRoleUser,
			want: false,
		},
		{
			name: "Unknown role is not admin",
			role: auth.UserRole(999),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.role.IsAdmin(); got != tt.want {
				t.Errorf("UserRole.IsAdmin() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUserRoleFromString(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		s    string
		want auth.UserRole
	}{
		{
			name: "Parse user role",
			s:    "user",
			want: auth.UserRoleUser,
		},
		{
			name: "Parse admin role",
			s:    "admin",
			want: auth.UserRoleAdmin,
		},
		{
			name: "Unknown string defaults to user",
			s:    "unknown",
			want: auth.UserRoleUser,
		},
		{
			name: "Empty string defaults to user",
			s:    "",
			want: auth.UserRoleUser,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := auth.UserRoleFromString(tt.s); got != tt.want {
				t.Errorf("UserRoleFromString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUserRoles_HasRole(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		roles auth.UserRoles
		role  auth.UserRole
		want  bool
	}{
		{
			name:  "Has user role",
			roles: auth.UserRoles{auth.UserRoleUser},
			role:  auth.UserRoleUser,
			want:  true,
		},
		{
			name:  "Has admin role",
			roles: auth.UserRoles{auth.UserRoleUser, auth.UserRoleAdmin},
			role:  auth.UserRoleAdmin,
			want:  true,
		},
		{
			name:  "Does not have role",
			roles: auth.UserRoles{auth.UserRoleUser},
			role:  auth.UserRoleAdmin,
			want:  false,
		},
		{
			name:  "Empty roles",
			roles: auth.UserRoles{},
			role:  auth.UserRoleUser,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.roles.HasRole(tt.role); got != tt.want {
				t.Errorf("UserRoles.HasRole() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUserRoles_IsViewerOnly(t *testing.T) {
	t.Parallel()

	assert.True(t, auth.UserRoles{auth.UserRoleViewer}.IsViewerOnly())
	assert.True(t, auth.UserRoles{auth.UserRoleViewer, auth.UserRoleViewer}.IsViewerOnly())
	assert.False(t, auth.UserRoles{}.IsViewerOnly())
	assert.False(t, auth.UserRoles{auth.UserRoleAdmin, auth.UserRoleViewer}.IsViewerOnly())
	assert.False(t, auth.UserRoles{auth.UserRoleUser, auth.UserRoleViewer}.IsViewerOnly())
}

func TestUserRoles_IsParticipantOnly(t *testing.T) {
	assert.True(t, auth.UserRoles{auth.UserRoleParticipant}.IsParticipantOnly())
	assert.False(t, auth.UserRoles{auth.UserRoleParticipant, auth.UserRoleUser}.IsParticipantOnly())
	assert.False(t, auth.UserRoles{auth.UserRoleParticipant, auth.UserRoleViewer}.IsParticipantOnly())
	assert.False(t, auth.UserRoles{auth.UserRoleParticipant, auth.UserRoleAdmin}.IsParticipantOnly())
}

func TestUserRoles_Overlaps(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		roles   auth.UserRoles
		allowed auth.UserRoles
		want    bool
	}{
		{
			name:    "same role overlaps",
			roles:   auth.UserRoles{auth.UserRoleUser},
			allowed: auth.UserRoles{auth.UserRoleUser},
			want:    true,
		},
		{
			name:    "one of multiple roles overlaps",
			roles:   auth.UserRoles{auth.UserRoleViewer, auth.UserRoleUser},
			allowed: auth.UserRoles{auth.UserRoleAdmin, auth.UserRoleUser},
			want:    true,
		},
		{
			name:    "different roles do not overlap",
			roles:   auth.UserRoles{auth.UserRoleViewer},
			allowed: auth.UserRoles{auth.UserRoleAdmin},
			want:    false,
		},
		{
			name:    "empty user roles do not overlap",
			roles:   auth.UserRoles{},
			allowed: auth.UserRoles{auth.UserRoleUser},
			want:    false,
		},
		{
			name:    "empty allowed roles do not overlap",
			roles:   auth.UserRoles{auth.UserRoleUser},
			allowed: auth.UserRoles{},
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.roles.Overlaps(tt.allowed); got != tt.want {
				t.Errorf("UserRoles.Overlaps() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUserRoles_IsAdmin(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		roles auth.UserRoles
		want  bool
	}{
		{
			name:  "Has admin role",
			roles: auth.UserRoles{auth.UserRoleUser, auth.UserRoleAdmin},
			want:  true,
		},
		{
			name:  "Only admin role",
			roles: auth.UserRoles{auth.UserRoleAdmin},
			want:  true,
		},
		{
			name:  "Only user role",
			roles: auth.UserRoles{auth.UserRoleUser},
			want:  false,
		},
		{
			name:  "Empty roles",
			roles: auth.UserRoles{},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.roles.IsAdmin(); got != tt.want {
				t.Errorf("UserRoles.IsAdmin() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUserRole_Viewer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		role auth.UserRole
		want string
	}{
		{
			name: "Viewer role",
			role: auth.UserRoleViewer,
			want: "viewer",
		},
		{
			name: "Unknown role is not viewer",
			role: auth.UserRole(999),
			want: "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tt.role.String())
		})
	}
}

func TestUserRole_IsViewer(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		role auth.UserRole
		want bool
	}{
		{
			name: "Viewer role is viewer",
			role: auth.UserRoleViewer,
			want: true,
		},
		{
			name: "User role is not viewer",
			role: auth.UserRoleUser,
			want: false,
		},
		{
			name: "Admin role is not viewer",
			role: auth.UserRoleAdmin,
			want: false,
		},
		{
			name: "Unknown role is not viewer",
			role: auth.UserRole(999),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.role.IsViewer(); got != tt.want {
				t.Errorf("UserRole.IsViewer() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUserRoles_HasViewerRole(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		roles auth.UserRoles
		want  bool
	}{
		{
			name:  "Has viewer role",
			roles: auth.UserRoles{auth.UserRoleViewer},
			want:  true,
		},
		{
			name:  "Has viewer and user roles",
			roles: auth.UserRoles{auth.UserRoleUser, auth.UserRoleViewer},
			want:  true,
		},
		{
			name:  "No viewer role",
			roles: auth.UserRoles{auth.UserRoleUser, auth.UserRoleAdmin},
			want:  false,
		},
		{
			name:  "Empty roles",
			roles: auth.UserRoles{},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.roles.IsViewer(); got != tt.want {
				t.Errorf("UserRoles.HasRole(viewer) = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUserRoles_Strings(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		roles auth.UserRoles
		want  []string
	}{
		{
			name:  "Single role",
			roles: auth.UserRoles{auth.UserRoleUser},
			want:  []string{"user"},
		},
		{
			name:  "Multiple roles",
			roles: auth.UserRoles{auth.UserRoleUser, auth.UserRoleAdmin},
			want:  []string{"user", "admin"},
		},
		{
			name:  "Empty roles",
			roles: auth.UserRoles{},
			want:  []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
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
	t.Parallel()
	user := auth.User{
		ID:       1,
		Username: "testuser",
		Regions:  region.Regions{region.Astana, region.Almaty, region.Shymkent},
		Name:     "Test User",
		Roles:    auth.UserRoles{auth.UserRoleUser, auth.UserRoleAdmin},
	}

	if user.ID != 1 {
		t.Errorf("User.ID = %v, want %v", user.ID, 1)
	}
	if user.Username != "testuser" {
		t.Errorf("User.Username = %v, want %v", user.Username, "testuser")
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
