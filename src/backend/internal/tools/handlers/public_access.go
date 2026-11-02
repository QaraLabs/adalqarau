package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

const (
	_publicHistoricalFromYear int32 = 2016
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

	if year <= 0 {
		return 0, apperror.BadRequest(
			fmt.Errorf("%s: year is required", op),
			apperror.ReasonReportYearRequired,
		)
	}

	if IsAuthenticatedRequest(ctx) {
		return year, nil
	}

	currentYear := publicHistoricalToYear()
	if year < _publicHistoricalFromYear || year > currentYear {
		return 0, apperror.AccessDenied(
			fmt.Errorf("%s: public historical year %d is not allowed", op, year),
			apperror.ReasonPublicYearsRestricted,
		)
	}

	return year, nil
}

func publicHistoricalToYear() int32 {
	return int32(time.Now().Year())
}

func PublicContextInfo() *context_info.ContextInfo {
	return &context_info.ContextInfo{
		Regions: region.FromInt32s(region.GetAllRegionsIDs()),
	}
}
