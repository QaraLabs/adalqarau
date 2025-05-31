package tools

import (
	"context"
	"errors"

	"github.com/DACA-Project/daca-api/internal/models"
)

type ContextKey string

const (
	UsernameContextKey ContextKey = "username"
	RegionsContextKey  ContextKey = "regions"
	NameContextKey     ContextKey = "name"
	RolesContextKey    ContextKey = "roles"
)

type ContextInfo struct {
	Username string
	Regions  []int32
	Roles    models.UserRoles
}

func GetContextInfo(ctx context.Context) (*ContextInfo, error) {
	username, ok := ctx.Value(UsernameContextKey).(string)
	if !ok || username == "" {
		return nil, errors.New("username not found in context")
	}

	regions, ok := ctx.Value(RegionsContextKey).([]int32)
	if !ok {
		return nil, errors.New("regions not found in context")
	}

	roles, ok := ctx.Value(RolesContextKey).(models.UserRoles)
	if !ok {
		// Default to user role if not found
		roles = models.UserRoles{models.UserRoleUser}
	}

	return &ContextInfo{
		Username: username,
		Regions:  regions,
		Roles:    roles,
	}, nil
}
