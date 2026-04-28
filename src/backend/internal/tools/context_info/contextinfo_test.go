package context_info

import (
	"context"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetContextInfo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		ctx     context.Context
		want    *ContextInfo
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful context info extraction",
			ctx: SetContextInfo(t.Context(), ContextInfo{
				UserID:   1,
				Username: "testuser",
				Name:     "Test User",
				Regions:  region.Regions{region.Astana, region.Almaty, region.Shymkent},
				Roles:    auth.UserRoles{auth.UserRoleUser},
			}),
			want: &ContextInfo{
				UserID:   1,
				Username: "testuser",
				Name:     "Test User",
				Regions:  region.Regions{region.Astana, region.Almaty, region.Shymkent},
				Roles:    auth.UserRoles{auth.UserRoleUser},
			},
			wantErr: assert.NoError,
		},
		{
			name: "missing user ID",
			ctx: func() context.Context {
				ctx := t.Context()
				ctx = context.WithValue(ctx, usernameKey{}, "testuser")
				ctx = context.WithValue(
					ctx,
					regionsKey{},
					region.Regions{region.Astana, region.Almaty},
				)
				return ctx
			}(),
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name: "missing username",
			ctx: func() context.Context {
				ctx := t.Context()
				ctx = context.WithValue(ctx, userIDKey{}, int32(1))
				ctx = context.WithValue(
					ctx,
					regionsKey{},
					region.Regions{region.Astana, region.Almaty},
				)
				return ctx
			}(),
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name: "empty username",
			ctx: func() context.Context {
				ctx := t.Context()
				ctx = context.WithValue(ctx, userIDKey{}, int32(1))
				ctx = context.WithValue(ctx, usernameKey{}, "")
				ctx = context.WithValue(
					ctx,
					regionsKey{},
					region.Regions{region.Astana, region.Almaty},
				)
				return ctx
			}(),
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name: "missing regions",
			ctx: func() context.Context {
				ctx := t.Context()
				ctx = context.WithValue(ctx, userIDKey{}, int32(1))
				ctx = context.WithValue(ctx, usernameKey{}, "testuser")
				return ctx
			}(),
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name: "missing roles defaults to user role",
			ctx: func() context.Context {
				ctx := t.Context()
				ctx = context.WithValue(ctx, userIDKey{}, int32(1))
				ctx = context.WithValue(ctx, usernameKey{}, "testuser")
				ctx = context.WithValue(
					ctx,
					regionsKey{},
					region.Regions{region.Astana, region.Almaty},
				)
				return ctx
			}(),
			want: &ContextInfo{
				UserID:   1,
				Username: "testuser",
				Name:     "",
				Regions:  region.Regions{region.Astana, region.Almaty},
				Roles:    auth.UserRoles{auth.UserRoleUser},
			},
			wantErr: assert.NoError,
		},
		{
			name: "missing name defaults to empty string",
			ctx: func() context.Context {
				ctx := t.Context()
				ctx = context.WithValue(ctx, userIDKey{}, int32(1))
				ctx = context.WithValue(ctx, usernameKey{}, "testuser")
				ctx = context.WithValue(
					ctx,
					regionsKey{},
					region.Regions{region.Astana, region.Almaty},
				)
				ctx = context.WithValue(
					ctx,
					rolesKey{},
					auth.UserRoles{auth.UserRoleAdmin},
				)
				return ctx
			}(),
			want: &ContextInfo{
				UserID:   1,
				Username: "testuser",
				Name:     "",
				Regions:  region.Regions{region.Astana, region.Almaty},
				Roles:    auth.UserRoles{auth.UserRoleAdmin},
			},
			wantErr: assert.NoError,
		},
		{
			name: "admin role context",
			ctx: SetContextInfo(t.Context(), ContextInfo{
				UserID:   2,
				Username: "admin",
				Name:     "Admin User",
				Regions: region.Regions{
					region.Astana,
					region.Almaty,
					region.Shymkent,
					region.Karaganda,
				},
				Roles: auth.UserRoles{auth.UserRoleAdmin},
			}),
			want: &ContextInfo{
				UserID:   2,
				Username: "admin",
				Name:     "Admin User",
				Regions: region.Regions{
					region.Astana,
					region.Almaty,
					region.Shymkent,
					region.Karaganda,
				},
				Roles: auth.UserRoles{auth.UserRoleAdmin},
			},
			wantErr: assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := GetContextInfo(tt.ctx)

			tt.wantErr(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSetContextInfo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		info ContextInfo
	}{
		{
			name: "set complete context info",
			info: ContextInfo{
				UserID:   1,
				Username: "testuser",
				Name:     "Test User",
				Regions:  region.Regions{region.Astana, region.Almaty, region.Shymkent},
				Roles:    auth.UserRoles{auth.UserRoleUser},
			},
		},
		{
			name: "set admin context info",
			info: ContextInfo{
				UserID:   2,
				Username: "admin",
				Name:     "Administrator",
				Regions: region.Regions{
					region.Astana,
					region.Almaty,
					region.Shymkent,
					region.Karaganda,
					region.Kostanay,
				},
				Roles: auth.UserRoles{auth.UserRoleAdmin},
			},
		},
		{
			name: "set context with empty name",
			info: ContextInfo{
				UserID:   3,
				Username: "user3",
				Name:     "",
				Regions:  region.Regions{region.Astana},
				Roles:    auth.UserRoles{auth.UserRoleUser},
			},
		},
		{
			name: "set context with multiple roles",
			info: ContextInfo{
				UserID:   4,
				Username: "superuser",
				Name:     "Super User",
				Regions:  region.Regions{region.Astana, region.Almaty},
				Roles:    auth.UserRoles{auth.UserRoleUser, auth.UserRoleAdmin},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := SetContextInfo(t.Context(), tt.info)

			// Verify the context contains the expected values
			assert.Equal(t, tt.info.UserID, ctx.Value(userIDKey{}))
			assert.Equal(t, tt.info.Username, ctx.Value(usernameKey{}))
			assert.Equal(t, tt.info.Name, ctx.Value(nameKey{}))
			assert.Equal(t, tt.info.Regions, ctx.Value(regionsKey{}))
			assert.Equal(t, tt.info.Roles, ctx.Value(rolesKey{}))

			// Verify we can extract the same info back
			extracted, err := GetContextInfo(ctx)
			require.NoError(t, err)
			assert.Equal(t, &tt.info, extracted)
		})
	}
}
