package auth_test

import (
	"testing"

	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/model/region"
	pb_auth "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
	pb_shared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/stretchr/testify/assert"
)

func TestUserRole_ToProto(t *testing.T) {
	tests := []struct {
		name     string
		role     auth.UserRole
		expected pb_shared.UserRole
	}{
		{
			name:     "user role",
			role:     auth.UserRoleUser,
			expected: pb_shared.UserRole_USER_ROLE_USER,
		},
		{
			name:     "admin role",
			role:     auth.UserRoleAdmin,
			expected: pb_shared.UserRole_USER_ROLE_ADMIN,
		},
		{
			name:     "invalid role defaults to unspecified",
			role:     auth.UserRole(999),
			expected: pb_shared.UserRole_USER_ROLE_UNSPECIFIED,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.role.ToProto()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestUserRoleFromProto(t *testing.T) {
	tests := []struct {
		name     string
		pbRole   pb_shared.UserRole
		expected auth.UserRole
	}{
		{
			name:     "user role",
			pbRole:   pb_shared.UserRole_USER_ROLE_USER,
			expected: auth.UserRoleUser,
		},
		{
			name:     "admin role",
			pbRole:   pb_shared.UserRole_USER_ROLE_ADMIN,
			expected: auth.UserRoleAdmin,
		},
		{
			name:     "unspecified defaults to user",
			pbRole:   pb_shared.UserRole_USER_ROLE_UNSPECIFIED,
			expected: auth.UserRoleUser,
		},
		{
			name:     "invalid role defaults to user",
			pbRole:   pb_shared.UserRole(999),
			expected: auth.UserRoleUser,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := auth.UserRoleFromProto(tt.pbRole)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestUserRoles_ToProto(t *testing.T) {
	tests := []struct {
		name     string
		roles    auth.UserRoles
		expected []pb_shared.UserRole
	}{
		{
			name:     "empty roles",
			roles:    auth.UserRoles{},
			expected: []pb_shared.UserRole{},
		},
		{
			name:  "single role",
			roles: auth.UserRoles{auth.UserRoleUser},
			expected: []pb_shared.UserRole{
				pb_shared.UserRole_USER_ROLE_USER,
			},
		},
		{
			name:  "multiple roles",
			roles: auth.UserRoles{auth.UserRoleUser, auth.UserRoleAdmin},
			expected: []pb_shared.UserRole{
				pb_shared.UserRole_USER_ROLE_USER,
				pb_shared.UserRole_USER_ROLE_ADMIN,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.roles.ToProto()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestUserRolesFromProto(t *testing.T) {
	tests := []struct {
		name     string
		pbRoles  []pb_shared.UserRole
		expected auth.UserRoles
	}{
		{
			name:     "empty roles",
			pbRoles:  []pb_shared.UserRole{},
			expected: auth.UserRoles{},
		},
		{
			name: "single role",
			pbRoles: []pb_shared.UserRole{
				pb_shared.UserRole_USER_ROLE_USER,
			},
			expected: auth.UserRoles{auth.UserRoleUser},
		},
		{
			name: "multiple roles",
			pbRoles: []pb_shared.UserRole{
				pb_shared.UserRole_USER_ROLE_USER,
				pb_shared.UserRole_USER_ROLE_ADMIN,
			},
			expected: auth.UserRoles{auth.UserRoleUser, auth.UserRoleAdmin},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := auth.UserRolesFromProto(tt.pbRoles)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestUser_ToProto(t *testing.T) {
	tests := []struct {
		name     string
		user     *auth.User
		expected *pb_auth.User
	}{
		{
			name: "complete user",
			user: &auth.User{
				ID:                1,
				Username:          "testuser",
				Name:              "Test User",
				Roles:             auth.UserRoles{auth.UserRoleUser, auth.UserRoleAdmin},
				Regions:           region.Regions{region.Almaty, region.Astana},
				TelegramConnected: true,
			},
			expected: &pb_auth.User{
				Username: "testuser",
				Name:     "Test User",
				Roles: []pb_shared.UserRole{
					pb_shared.UserRole_USER_ROLE_USER,
					pb_shared.UserRole_USER_ROLE_ADMIN,
				},
				Regions: []pb_shared.Region{
					pb_shared.Region_REGION_ALMATY,
					pb_shared.Region_REGION_ASTANA,
				},
				TelegramConnected: true,
			},
		},
		{
			name: "minimal user",
			user: &auth.User{
				Username: "minimal",
				Name:     "Minimal User",
				Roles:    auth.UserRoles{},
				Regions:  region.Regions{},
			},
			expected: &pb_auth.User{
				Username:          "minimal",
				Name:              "Minimal User",
				Roles:             []pb_shared.UserRole{},
				Regions:           []pb_shared.Region{},
				TelegramConnected: false,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.user.ToProto()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestUserFromProto(t *testing.T) {
	tests := []struct {
		name     string
		pbUser   *pb_auth.User
		expected *auth.User
	}{
		{
			name: "complete user",
			pbUser: &pb_auth.User{
				Username: "testuser",
				Name:     "Test User",
				Roles: []pb_shared.UserRole{
					pb_shared.UserRole_USER_ROLE_USER,
					pb_shared.UserRole_USER_ROLE_ADMIN,
				},
				Regions: []pb_shared.Region{
					pb_shared.Region_REGION_ALMATY,
					pb_shared.Region_REGION_ASTANA,
				},
				TelegramConnected: true,
			},
			expected: &auth.User{
				Username:          "testuser",
				Name:              "Test User",
				Roles:             auth.UserRoles{auth.UserRoleUser, auth.UserRoleAdmin},
				Regions:           region.Regions{region.Almaty, region.Astana},
				TelegramConnected: true,
			},
		},
		{
			name: "minimal user",
			pbUser: &pb_auth.User{
				Username: "minimal",
				Name:     "Minimal User",
				Roles:    []pb_shared.UserRole{},
				Regions:  []pb_shared.Region{},
			},
			expected: &auth.User{
				Username:          "minimal",
				Name:              "Minimal User",
				Roles:             auth.UserRoles{},
				Regions:           region.Regions{},
				TelegramConnected: false,
			},
		},
		{
			name:     "nil user",
			pbUser:   nil,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := auth.UserFromProto(tt.pbUser)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestToken_ToProto(t *testing.T) {
	tests := []struct {
		name     string
		token    *auth.Token
		user     *auth.User
		expected *pb_auth.LoginResponse
	}{
		{
			name: "token with user",
			token: &auth.Token{
				AccessToken:  "access_token_123",
				RefreshToken: "refresh_token_456",
				ExpiresIn:    3600,
			},
			user: &auth.User{
				Username: "testuser",
				Name:     "Test User",
				Roles:    auth.UserRoles{auth.UserRoleUser},
				Regions:  region.Regions{region.Almaty},
			},
			expected: &pb_auth.LoginResponse{
				AccessToken:  "access_token_123",
				RefreshToken: "refresh_token_456",
				ExpiresIn:    3600,
				User: &pb_auth.User{
					Username: "testuser",
					Name:     "Test User",
					Roles: []pb_shared.UserRole{
						pb_shared.UserRole_USER_ROLE_USER,
					},
					Regions: []pb_shared.Region{
						pb_shared.Region_REGION_ALMATY,
					},
				},
			},
		},
		{
			name: "token without user",
			token: &auth.Token{
				AccessToken:  "access_token_123",
				RefreshToken: "refresh_token_456",
				ExpiresIn:    3600,
			},
			user: nil,
			expected: &pb_auth.LoginResponse{
				AccessToken:  "access_token_123",
				RefreshToken: "refresh_token_456",
				ExpiresIn:    3600,
				User:         nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.token.ToProto(tt.user)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestTokenFromProto(t *testing.T) {
	tests := []struct {
		name          string
		pbResponse    *pb_auth.LoginResponse
		expectedToken *auth.Token
		expectedUser  *auth.User
	}{
		{
			name: "complete response",
			pbResponse: &pb_auth.LoginResponse{
				AccessToken:  "access_token_123",
				RefreshToken: "refresh_token_456",
				ExpiresIn:    3600,
				User: &pb_auth.User{
					Username: "testuser",
					Name:     "Test User",
					Roles: []pb_shared.UserRole{
						pb_shared.UserRole_USER_ROLE_USER,
					},
					Regions: []pb_shared.Region{
						pb_shared.Region_REGION_ALMATY,
					},
				},
			},
			expectedToken: &auth.Token{
				AccessToken:  "access_token_123",
				RefreshToken: "refresh_token_456",
				ExpiresIn:    3600,
			},
			expectedUser: &auth.User{
				Username: "testuser",
				Name:     "Test User",
				Roles:    auth.UserRoles{auth.UserRoleUser},
				Regions:  region.Regions{region.Almaty},
			},
		},
		{
			name: "response without user",
			pbResponse: &pb_auth.LoginResponse{
				AccessToken:  "access_token_123",
				RefreshToken: "refresh_token_456",
				ExpiresIn:    3600,
				User:         nil,
			},
			expectedToken: &auth.Token{
				AccessToken:  "access_token_123",
				RefreshToken: "refresh_token_456",
				ExpiresIn:    3600,
			},
			expectedUser: nil,
		},
		{
			name:          "nil response",
			pbResponse:    nil,
			expectedToken: nil,
			expectedUser:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, user := auth.TokenFromProto(tt.pbResponse)
			assert.Equal(t, tt.expectedToken, token)
			assert.Equal(t, tt.expectedUser, user)
		})
	}
}
