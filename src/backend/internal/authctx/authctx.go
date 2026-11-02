// Package authctx carries the authenticated principal through a request context.
package authctx

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

type userIDKey struct{}
type usernameKey struct{}
type regionsKey struct{}
type nameKey struct{}
type rolesKey struct{}

type ContextInfo struct {
	UserID   int32
	Username string
	Name     string
	Regions  region.Regions
	Roles    auth.UserRoles
}

func GetContextInfo(ctx context.Context) (*ContextInfo, error) {
	const op = "authctx.GetContextInfo"

	userID, ok := ctx.Value(userIDKey{}).(int32)
	if !ok {
		return nil, fmt.Errorf("%s: user ID not found in context", op)
	}

	username, ok := ctx.Value(usernameKey{}).(string)
	if !ok || username == "" {
		return nil, fmt.Errorf("%s: username not found in context", op)
	}

	name, ok := ctx.Value(nameKey{}).(string)
	if !ok {
		name = ""
	}

	regions, ok := ctx.Value(regionsKey{}).(region.Regions)
	if !ok {
		return nil, fmt.Errorf("%s: regions not found in context", op)
	}

	// A context without roles was not built by authentication, so it grants
	// nothing rather than the default role.
	roles, ok := ctx.Value(rolesKey{}).(auth.UserRoles)
	if !ok {
		return nil, fmt.Errorf("%s: roles not found in context", op)
	}

	return &ContextInfo{
		UserID:   userID,
		Username: username,
		Name:     name,
		Regions:  regions,
		Roles:    roles,
	}, nil
}

func GetRegions(ctx context.Context) (region.Regions, bool) {
	regions, ok := ctx.Value(regionsKey{}).(region.Regions)
	return regions, ok
}

func GetRoles(ctx context.Context) (auth.UserRoles, bool) {
	roles, ok := ctx.Value(rolesKey{}).(auth.UserRoles)
	return roles, ok
}

func SetContextInfo(ctx context.Context, info ContextInfo) context.Context {
	ctx = context.WithValue(ctx, userIDKey{}, info.UserID)
	ctx = context.WithValue(ctx, usernameKey{}, info.Username)
	ctx = context.WithValue(ctx, nameKey{}, info.Name)
	ctx = context.WithValue(ctx, regionsKey{}, info.Regions)
	return context.WithValue(ctx, rolesKey{}, info.Roles)
}
