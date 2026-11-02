package visualization

import (
	"context"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	"github.com/samber/lo"
)

func (impl *Implementation) GetIndicatorsByYear(
	ctx context.Context,
	req *connect.Request[pb.GetIndicatorsByYearRequest],
) (*connect.Response[pb.GetIndicatorsByYearResponse], error) {
	fromYear, toYear, err := resolveVisualizationYearRange(
		ctx,
		req.Msg.GetFromYear(),
		req.Msg.GetToYear(),
	)
	if err != nil {
		return nil, err
	}

	access, err := impl.resolveVisualizationAccess(ctx)
	if err != nil {
		return nil, apperror.Wrap(err, apperror.ReasonIndicatorAccessCheckFailed, apperror.Internal)
	}

	// includeEarlyYearData = false for visualization (we want exact year range)
	result, err := impl.svc.GetIndicatorsByYear(ctx, fromYear, toYear, false)
	if err != nil {
		return nil, apperror.Wrap(err, apperror.ReasonIndicatorsByYearFailed, apperror.Internal)
	}

	protectedIndicatorIDs := access.nationalProtectedIndicatorIDs()
	if len(protectedIndicatorIDs) > 0 {
		protected, protectedErr := impl.svc.GetProtectedIndicatorsByYear(
			ctx,
			fromYear,
			toYear,
			protectedIndicatorIDs,
		)
		if protectedErr != nil {
			return nil, apperror.Wrap(protectedErr, apperror.ReasonProtectedIndicatorsByYearFailed, apperror.Internal)
		}
		result = replaceProtectedIndicatorYears(result, protected)
	}

	result = filterIndicatorYears(result, access.canViewNational)
	indicators := lo.Map(result, func(ind home.IndicatorYearData, _ int) *pb.IndicatorYearData {
		return &pb.IndicatorYearData{
			Indicator: ind.Indicator,
			Label:     ind.Label,
			Years: lo.Map(ind.Years, func(y home.YearCount, _ int) *pb.YearCount {
				return &pb.YearCount{
					Year:  y.Year,
					Count: y.Count,
				}
			}),
		}
	})

	return connect.NewResponse(&pb.GetIndicatorsByYearResponse{
		Indicators:  indicators,
		LastUpdated: request.ResolveLastUpdated(ctx, impl.logger, impl.svc.GetAnalyticsLastUpdatedAt),
	}), nil
}
