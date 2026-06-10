package handlers

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

const (
	_publicHistoricalFromYear int32 = 2016
	_publicHistoricalToYear   int32 = 2019
)

type publicRequestContextKey struct{}

func MarkPublicRequest(ctx context.Context) context.Context {
	return context.WithValue(ctx, publicRequestContextKey{}, true)
}

func IsPublicRequest(ctx context.Context) bool {
	flag, ok := ctx.Value(publicRequestContextKey{}).(bool)
	return ok && flag
}

func IsAuthenticatedRequest(ctx context.Context) bool {
	_, err := context_info.GetContextInfo(ctx)
	return err == nil
}

func ResolveHistoricalYear(ctx context.Context, year int32) (int32, error) {
	const op = "handlers.ResolveHistoricalYear"

	if IsAuthenticatedRequest(ctx) {
		return year, nil
	}

	if year == 0 {
		return _publicHistoricalToYear, nil
	}
	if year < _publicHistoricalFromYear || year > _publicHistoricalToYear {
		return 0, human_error.Forbidden(
			fmt.Errorf("%s: public historical year %d is not allowed", op, year),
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
