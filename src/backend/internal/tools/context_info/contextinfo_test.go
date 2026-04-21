package context_info_test

import (
	"context"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"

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
		want    *context_info.ContextInfo
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful context info extraction",
			ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
				UserID:   1,
				Username: "testuser",
				Name:     "Test User",
				Regions:  region.Regions{region.Astana, region.Almaty, region.Shymkent},
				Roles:    auth.UserRoles{auth.UserRoleUser},
			}),
			want: &context_info.ContextInfo{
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
				ctx = context.WithValue(ctx, context_info.UsernameContextKey, "testuser")
				ctx = context.WithValue(ctx, context_info.RegionsContextKey, []int32{1, 2})
				return ctx
			}(),
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name: "missing username",
			ctx: func() context.Context {
				ctx := t.Context()
				ctx = context.WithValue(ctx, context_info.UserIDContextKey, int32(1))
				ctx = context.WithValue(ctx, context_info.RegionsContextKey, []int32{1, 2})
				return ctx
			}(),
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name: "empty username",
			ctx: func() context.Context {
				ctx := t.Context()
				ctx = context.WithValue(ctx, context_info.UserIDContextKey, int32(1))
				ctx = context.WithValue(ctx, context_info.UsernameContextKey, "")
				ctx = context.WithValue(ctx, context_info.RegionsContextKey, []int32{1, 2})
				return ctx
			}(),
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name: "missing regions",
			ctx: func() context.Context {
				ctx := t.Context()
				ctx = context.WithValue(ctx, context_info.UserIDContextKey, int32(1))
				ctx = context.WithValue(ctx, context_info.UsernameContextKey, "testuser")
				return ctx
			}(),
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name: "missing roles defaults to user role",
			ctx: func() context.Context {
				ctx := t.Context()
				ctx = context.WithValue(ctx, context_info.UserIDContextKey, int32(1))
				ctx = context.WithValue(ctx, context_info.UsernameContextKey, "testuser")
				ctx = context.WithValue(ctx, context_info.RegionsContextKey, []int32{1, 2})
				return ctx
			}(),
			want: &context_info.ContextInfo{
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
				ctx = context.WithValue(ctx, context_info.UserIDContextKey, int32(1))
				ctx = context.WithValue(ctx, context_info.UsernameContextKey, "testuser")
				ctx = context.WithValue(ctx, context_info.RegionsContextKey, []int32{1, 2})
				ctx = context.WithValue(
					ctx,
					context_info.RolesContextKey,
					auth.UserRoles{auth.UserRoleAdmin},
				)
				return ctx
			}(),
			want: &context_info.ContextInfo{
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
			ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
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
			want: &context_info.ContextInfo{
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

			got, err := context_info.GetContextInfo(tt.ctx)

			tt.wantErr(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSetContextInfo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		info context_info.ContextInfo
	}{
		{
			name: "set complete context info",
			info: context_info.ContextInfo{
				UserID:   1,
				Username: "testuser",
				Name:     "Test User",
				Regions:  region.Regions{region.Astana, region.Almaty, region.Shymkent},
				Roles:    auth.UserRoles{auth.UserRoleUser},
			},
		},
		{
			name: "set admin context info",
			info: context_info.ContextInfo{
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
			info: context_info.ContextInfo{
				UserID:   3,
				Username: "user3",
				Name:     "",
				Regions:  region.Regions{region.Astana},
				Roles:    auth.UserRoles{auth.UserRoleUser},
			},
		},
		{
			name: "set context with multiple roles",
			info: context_info.ContextInfo{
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

			ctx := context_info.SetContextInfo(t.Context(), tt.info)

			// Verify the context contains the expected values
			assert.Equal(t, tt.info.UserID, ctx.Value(context_info.UserIDContextKey))
			assert.Equal(t, tt.info.Username, ctx.Value(context_info.UsernameContextKey))
			assert.Equal(t, tt.info.Name, ctx.Value(context_info.NameContextKey))
			assert.Equal(t, tt.info.Regions, ctx.Value(context_info.RegionsContextKey))
			assert.Equal(t, tt.info.Roles, ctx.Value(context_info.RolesContextKey))

			// Verify we can extract the same info back
			extracted, err := context_info.GetContextInfo(ctx)
			require.NoError(t, err)
			assert.Equal(t, &tt.info, extracted)
		})
	}
}
