package handlers

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

const (
	publicHistoricalFromYear int32 = 2016
	publicHistoricalToYear   int32 = 2019
)

type publicRequestContextKey struct{}

func MarkPublicRequest(ctx context.Context) context.Context {
	return context.WithValue(ctx, publicRequestContextKey{}, true)
}

func IsPublicRequest(ctx context.Context) bool {
	flag, _ := ctx.Value(publicRequestContextKey{}).(bool)
	return flag
}

func IsAuthenticatedRequest(ctx context.Context) bool {
	_, err := context_info.GetContextInfo(ctx)
	return err == nil
}

func ResolveHistoricalYear(ctx context.Context, year int32) (int32, error) {
	if IsAuthenticatedRequest(ctx) {
		return year, nil
	}

	if year == 0 {
		return publicHistoricalToYear, nil
	}
	if year < publicHistoricalFromYear || year > publicHistoricalToYear {
		return 0, human_error.Forbidden(
			fmt.Errorf("public historical year %d is not allowed", year),
			"Без авторизации доступны только данные за 2016-2019 годы",
		)
	}

	return year, nil
}

func PublicContextInfo() *context_info.ContextInfo {
	return &context_info.ContextInfo{
		Regions: region.FromInt32s(region.GetAllRegionsIDs()),
	}
}
