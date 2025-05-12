package tools

import (
	"context"
	"errors"
)

type ContextKey string

const (
	UsernameContextKey ContextKey = "username"
	RegionsContextKey  ContextKey = "regions"
	NameContextKey     ContextKey = "name"
)

type ContextInfo struct {
	Username string
	Regions  []int32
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

	return &ContextInfo{
		Username: username,
		Regions:  regions,
	}, nil
}
