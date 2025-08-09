package contextinfo_test

import (
	"context"
	"testing"

	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/model/region"

	"github.com/DACA-Project/daca-api/internal/tools/contextinfo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetContextInfo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		ctx     context.Context
		want    *contextinfo.ContextInfo
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful context info extraction",
			ctx: contextinfo.SetContextInfo(t.Context(), contextinfo.ContextInfo{
				UserID:   1,
				Username: "testuser",
				Name:     "Test User",
				Regions:  region.Regions{region.Astana, region.Almaty, region.Shymkent},
				Roles:    auth.UserRoles{auth.UserRoleUser},
			}),
			want: &contextinfo.ContextInfo{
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
				ctx = context.WithValue(ctx, contextinfo.UsernameContextKey, "testuser")
				ctx = context.WithValue(ctx, contextinfo.RegionsContextKey, []int32{1, 2})
				return ctx
			}(),
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name: "missing username",
			ctx: func() context.Context {
				ctx := t.Context()
				ctx = context.WithValue(ctx, contextinfo.UserIDContextKey, int32(1))
				ctx = context.WithValue(ctx, contextinfo.RegionsContextKey, []int32{1, 2})
				return ctx
			}(),
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name: "empty username",
			ctx: func() context.Context {
				ctx := t.Context()
				ctx = context.WithValue(ctx, contextinfo.UserIDContextKey, int32(1))
				ctx = context.WithValue(ctx, contextinfo.UsernameContextKey, "")
				ctx = context.WithValue(ctx, contextinfo.RegionsContextKey, []int32{1, 2})
				return ctx
			}(),
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name: "missing regions",
			ctx: func() context.Context {
				ctx := t.Context()
				ctx = context.WithValue(ctx, contextinfo.UserIDContextKey, int32(1))
				ctx = context.WithValue(ctx, contextinfo.UsernameContextKey, "testuser")
				return ctx
			}(),
			want:    nil,
			wantErr: assert.Error,
		},
		{
			name: "missing roles defaults to user role",
			ctx: func() context.Context {
				ctx := t.Context()
				ctx = context.WithValue(ctx, contextinfo.UserIDContextKey, int32(1))
				ctx = context.WithValue(ctx, contextinfo.UsernameContextKey, "testuser")
				ctx = context.WithValue(ctx, contextinfo.RegionsContextKey, []int32{1, 2})
				return ctx
			}(),
			want: &contextinfo.ContextInfo{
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
				ctx = context.WithValue(ctx, contextinfo.UserIDContextKey, int32(1))
				ctx = context.WithValue(ctx, contextinfo.UsernameContextKey, "testuser")
				ctx = context.WithValue(ctx, contextinfo.RegionsContextKey, []int32{1, 2})
				ctx = context.WithValue(
					ctx,
					contextinfo.RolesContextKey,
					auth.UserRoles{auth.UserRoleAdmin},
				)
				return ctx
			}(),
			want: &contextinfo.ContextInfo{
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
			ctx: contextinfo.SetContextInfo(t.Context(), contextinfo.ContextInfo{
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
			want: &contextinfo.ContextInfo{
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

			got, err := contextinfo.GetContextInfo(tt.ctx)

			tt.wantErr(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSetContextInfo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		info contextinfo.ContextInfo
	}{
		{
			name: "set complete context info",
			info: contextinfo.ContextInfo{
				UserID:   1,
				Username: "testuser",
				Name:     "Test User",
				Regions:  region.Regions{region.Astana, region.Almaty, region.Shymkent},
				Roles:    auth.UserRoles{auth.UserRoleUser},
			},
		},
		{
			name: "set admin context info",
			info: contextinfo.ContextInfo{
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
			info: contextinfo.ContextInfo{
				UserID:   3,
				Username: "user3",
				Name:     "",
				Regions:  region.Regions{region.Astana},
				Roles:    auth.UserRoles{auth.UserRoleUser},
			},
		},
		{
			name: "set context with multiple roles",
			info: contextinfo.ContextInfo{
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

			ctx := contextinfo.SetContextInfo(t.Context(), tt.info)

			// Verify the context contains the expected values
			assert.Equal(t, tt.info.UserID, ctx.Value(contextinfo.UserIDContextKey))
			assert.Equal(t, tt.info.Username, ctx.Value(contextinfo.UsernameContextKey))
			assert.Equal(t, tt.info.Name, ctx.Value(contextinfo.NameContextKey))
			assert.Equal(t, tt.info.Regions, ctx.Value(contextinfo.RegionsContextKey))
			assert.Equal(t, tt.info.Roles, ctx.Value(contextinfo.RolesContextKey))

			// Verify we can extract the same info back
			extracted, err := contextinfo.GetContextInfo(ctx)
			require.NoError(t, err)
			assert.Equal(t, &tt.info, extracted)
		})
	}
}
