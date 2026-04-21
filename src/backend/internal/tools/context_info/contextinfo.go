package context_info

import (
	"context"
	"errors"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

type ContextKey string

const (
	UserIDContextKey   ContextKey = "user_id"
	UsernameContextKey ContextKey = "username"
	RegionsContextKey  ContextKey = "regions"
	NameContextKey     ContextKey = "name"
	RolesContextKey    ContextKey = "roles"
)

type ContextInfo struct {
	UserID   int32
	Username string
	Name     string
	Regions  region.Regions
	Roles    auth.UserRoles
}

func GetContextInfo(ctx context.Context) (*ContextInfo, error) {
	userID, ok := ctx.Value(UserIDContextKey).(int32)
	if !ok {
		return nil, errors.New("user ID not found in context")
	}

	username, ok := ctx.Value(UsernameContextKey).(string)
	if !ok || username == "" {
		return nil, errors.New("username not found in context")
	}

	name, ok := ctx.Value(NameContextKey).(string)
	if !ok {
		name = ""
	}

	var regions region.Regions
	if regionsValue := ctx.Value(RegionsContextKey); regionsValue != nil {
		switch r := regionsValue.(type) {
		case region.Regions:
			regions = r
		case []int32:
			regions = region.FromInt32s(r)
		default:
			return nil, errors.New("regions not found in context")
		}
	} else {
		return nil, errors.New("regions not found in context")
	}

	roles, ok := ctx.Value(RolesContextKey).(auth.UserRoles)
	if !ok {
		// Default to user role if not found
		roles = auth.UserRoles{auth.UserRoleUser}
	}

	return &ContextInfo{
		UserID:   userID,
		Username: username,
		Name:     name,
		Regions:  regions,
		Roles:    roles,
	}, nil
}

func SetContextInfo(ctx context.Context, info ContextInfo) context.Context {
	ctx = context.WithValue(ctx, UserIDContextKey, info.UserID)
	ctx = context.WithValue(ctx, UsernameContextKey, info.Username)
	ctx = context.WithValue(ctx, NameContextKey, info.Name)
	ctx = context.WithValue(ctx, RegionsContextKey, info.Regions)
	ctx = context.WithValue(ctx, RolesContextKey, info.Roles)
	return ctx
}
