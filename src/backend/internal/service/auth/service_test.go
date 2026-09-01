package auth

import (
	"context"
	"testing"

	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/assert"
)

func TestServiceCanManageUser(t *testing.T) {
	t.Parallel()

	const adminEmail = "roman.vassilchenko.work@gmail.com"
	tests := []struct {
		name   string
		roles  authmodel.UserRoles
		userID int32
		target authmodel.User
		want   bool
	}{
		{
			name: "admin can manage self",
			roles: authmodel.UserRoles{
				authmodel.UserRoleAdmin,
			},
			userID: 7,
			target: authmodel.User{ID: 7},
			want:   true,
		},
		{
			name: "admin can manage another user",
			roles: authmodel.UserRoles{
				authmodel.UserRoleAdmin,
			},
			userID: 7,
			target: authmodel.User{ID: 8},
			want:   true,
		},
		{
			name:   "configured email can manage self case insensitively",
			roles:  authmodel.UserRoles{authmodel.UserRoleViewer},
			userID: 7,
			target: authmodel.User{ID: 7, GoogleEmail: "Roman.Vassilchenko.Work@GMAIL.COM"},
			want:   true,
		},
		{
			name:   "configured email cannot manage another user",
			roles:  authmodel.UserRoles{authmodel.UserRoleViewer},
			userID: 7,
			target: authmodel.User{ID: 8, GoogleEmail: adminEmail},
		},
		{
			name:   "other user cannot manage self",
			roles:  authmodel.UserRoles{authmodel.UserRoleUser},
			userID: 7,
			target: authmodel.User{ID: 7, GoogleEmail: "other@example.com"},
		},
	}

	service := &Service{adminEmail: adminEmail}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := context_info.SetContextInfo(context.Background(), context_info.ContextInfo{
				UserID:   tt.userID,
				Username: "actor",
				Roles:    tt.roles,
			})
			assert.Equal(t, tt.want, service.canManageUser(ctx, tt.target))
		})
	}
}
