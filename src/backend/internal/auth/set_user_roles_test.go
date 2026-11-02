package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_SetUserRoles(t *testing.T) {
	t.Parallel()

	initialRoles := authmodel.UserRoles{authmodel.UserRoleViewer}
	adminContext := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
		Username: "admin",
		Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
		Regions:  region.Regions{region.Astana},
	})

	tests := []struct {
		name      string
		ctx       context.Context
		username  string
		roles     authmodel.UserRoles
		failWrite error
		wantRoles authmodel.UserRoles
		wantErr   assert.ErrorAssertionFunc
	}{
		{
			name:      "successful role assignment by admin",
			ctx:       adminContext,
			username:  "targetuser",
			roles:     authmodel.UserRoles{authmodel.UserRoleUser},
			wantRoles: authmodel.UserRoles{authmodel.UserRoleUser},
			wantErr:   assert.NoError,
		},
		{
			name:     "failed role assignment without admin context",
			ctx:      t.Context(),
			username: "targetuser",
			roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			wantErr:  assert.Error,
		},
		{
			name: "failed role assignment by non-admin user",
			ctx: authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
				Username: "regularuser",
				Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
				Regions:  region.Regions{region.Astana},
			}),
			username: "targetuser",
			roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			wantErr:  assert.Error,
		},
		{
			name:     "failed role assignment with empty username",
			ctx:      adminContext,
			username: "",
			roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			wantErr:  assert.Error,
		},
		{
			name:      "successful role assignment with default user role when roles empty",
			ctx:       adminContext,
			username:  "targetuser",
			roles:     authmodel.UserRoles{},
			wantRoles: authmodel.UserRoles{authmodel.UserRoleUser},
			wantErr:   assert.NoError,
		},
		{
			name:     "failed role assignment when user not found",
			ctx:      adminContext,
			username: "nonexistent",
			roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			wantErr:  assert.Error,
		},
		{
			name:      "failed role assignment when repository fails",
			ctx:       adminContext,
			username:  "targetuser",
			roles:     authmodel.UserRoles{authmodel.UserRoleUser},
			failWrite: errors.New("database error"),
			wantErr:   assert.Error,
		},
		{
			name:      "successful assignment of admin role by admin",
			ctx:       adminContext,
			username:  "targetuser",
			roles:     authmodel.UserRoles{authmodel.UserRoleAdmin},
			wantRoles: authmodel.UserRoles{authmodel.UserRoleAdmin},
			wantErr:   assert.NoError,
		},
		{
			// Admin assigns both user and admin roles to target user
			name:      "successful assignment of multiple roles",
			ctx:       adminContext,
			username:  "targetuser",
			roles:     authmodel.UserRoles{authmodel.UserRoleUser, authmodel.UserRoleAdmin},
			wantRoles: authmodel.UserRoles{authmodel.UserRoleUser, authmodel.UserRoleAdmin},
			wantErr:   assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeRepository(authmodel.User{ID: 5, Username: "targetuser", Roles: initialRoles})
			repo.failWrite = tt.failWrite
			service := newAuthService(t, repo)

			gotRoles, err := service.SetUserRoles(tt.ctx, tt.username, tt.roles)

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantRoles, gotRoles)
			stored, found := repo.user("targetuser")
			require.True(t, found)
			if tt.wantRoles != nil {
				assert.Equal(t, tt.wantRoles, stored.Roles)
			} else {
				assert.Equal(t, initialRoles, stored.Roles, "a failed assignment must not change roles")
			}
		})
	}
}

func TestService_SetUserRolesAllowsSelfManagement(t *testing.T) {
	t.Parallel()

	const adminEmail = "roman.vassilchenko.work@gmail.com"
	tests := []struct {
		name        string
		roles       authmodel.UserRoles
		adminEmail  string
		googleEmail string
	}{
		{
			name:  "admin can change own roles",
			roles: authmodel.UserRoles{authmodel.UserRoleAdmin},
		},
		{
			name:        "configured account can assign own admin role",
			roles:       authmodel.UserRoles{authmodel.UserRoleViewer},
			adminEmail:  adminEmail,
			googleEmail: "Roman.Vassilchenko.Work@GMAIL.COM",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			const userID = int32(7)
			repo := newFakeRepository(authmodel.User{
				ID: userID, Username: "self", GoogleEmail: tt.googleEmail,
			})
			service := newAuthService(t, repo, tt.adminEmail)
			ctx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
				UserID: userID, Username: "self", Roles: tt.roles,
			})

			got, err := service.SetUserRoles(
				ctx,
				"self",
				authmodel.UserRoles{authmodel.UserRoleAdmin},
			)

			assert.NoError(t, err)
			assert.Equal(t, authmodel.UserRoles{authmodel.UserRoleAdmin}, got)
			stored, found := repo.user("self")
			require.True(t, found)
			assert.Equal(t, authmodel.UserRoles{authmodel.UserRoleAdmin}, stored.Roles)
		})
	}
}
