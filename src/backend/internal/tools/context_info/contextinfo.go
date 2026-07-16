package contextinfo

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
type e2eKey struct{}
type e2eRunIDKey struct{}

type ContextInfo struct {
	UserID   int32
	Username string
	Name     string
	Regions  region.Regions
	Roles    auth.UserRoles
	IsE2E    bool
	E2ERunID string
}

func GetContextInfo(ctx context.Context) (*ContextInfo, error) {
	const op = "context_info.GetContextInfo"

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

	roles, ok := ctx.Value(rolesKey{}).(auth.UserRoles)
	if !ok {
		roles = auth.UserRoles{auth.UserRoleUser}
	}

	return &ContextInfo{
		UserID:   userID,
		Username: username,
		Name:     name,
		Regions:  regions,
		Roles:    roles,
		IsE2E:    IsE2E(ctx),
		E2ERunID: E2ERunID(ctx),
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

func IsE2E(ctx context.Context) bool {
	isE2E, _ := ctx.Value(e2eKey{}).(bool)
	return isE2E
}

func E2ERunID(ctx context.Context) string {
	runID, _ := ctx.Value(e2eRunIDKey{}).(string)
	return runID
}

func E2ERunIDPtr(ctx context.Context) *string {
	if !IsE2E(ctx) {
		return nil
	}
	runID := E2ERunID(ctx)
	if runID == "" {
		return nil
	}
	return &runID
}

func SetE2EProvenance(ctx context.Context, userID int32, runID string) context.Context {
	ctx = context.WithValue(ctx, userIDKey{}, userID)
	ctx = context.WithValue(ctx, e2eKey{}, true)
	return context.WithValue(ctx, e2eRunIDKey{}, runID)
}

func SetContextInfo(ctx context.Context, info ContextInfo) context.Context {
	ctx = context.WithValue(ctx, userIDKey{}, info.UserID)
	ctx = context.WithValue(ctx, usernameKey{}, info.Username)
	ctx = context.WithValue(ctx, nameKey{}, info.Name)
	ctx = context.WithValue(ctx, regionsKey{}, info.Regions)
	ctx = context.WithValue(ctx, rolesKey{}, info.Roles)
	ctx = context.WithValue(ctx, e2eKey{}, info.IsE2E)
	ctx = context.WithValue(ctx, e2eRunIDKey{}, info.E2ERunID)
	return ctx
}
