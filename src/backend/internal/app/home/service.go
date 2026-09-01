package home

import (
	"context"
	"errors"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/home/v1/homev1connect"
	homeservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

var errIndicatorAccessServiceUnavailable = errors.New("indicator access service is unavailable")

type indicatorAccessService interface {
	AccessibleIndicators(ctx context.Context) (map[string]bool, error)
}

type homeService interface {
	GetIndicatorsSummary(context.Context, region.Regions, int32) (*homeservice.GetIndicatorsSummaryResult, error)
}

type Implementation struct {
	svc             homeService
	indicatorAccess indicatorAccessService
}

// Ensure Implementation implements the Connect handler interface.
var _ homev1connect.HomeServiceHandler = (*Implementation)(nil)

func NewHomeServiceServer(
	svc homeService,
	indicatorAccess indicatorAccessService,
) *Implementation {
	return &Implementation{svc: svc, indicatorAccess: indicatorAccess}
}

func (impl *Implementation) resolveIndicatorAccess(
	ctx context.Context,
	ctxInfo *context_info.ContextInfo,
) (indicatormodel.ViewerAccess, error) {
	access := indicatormodel.ViewerAccess{
		IsAdmin:      ctxInfo.Roles.IsAdmin(),
		Regions:      ctxInfo.Regions,
		RegionsKnown: true,
	}
	if !access.IsAdmin {
		return access, nil
	}
	if impl.indicatorAccess == nil {
		return indicatormodel.ViewerAccess{}, errIndicatorAccessServiceUnavailable
	}

	features, err := impl.indicatorAccess.AccessibleIndicators(ctx)
	if err != nil {
		return indicatormodel.ViewerAccess{}, err
	}
	access.AccessibleFeatures = features
	return access, nil
}
