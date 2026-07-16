package visualization

import (
	"context"

	"connectrpc.com/connect"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/samber/lo"
)

func (impl *Implementation) GetIndicatorsByYear(
	ctx context.Context,
	req *connect.Request[pb.GetIndicatorsByYearRequest],
) (*connect.Response[pb.GetIndicatorsByYearResponse], error) {
	const op = "visualization.Implementation.GetIndicatorsByYear"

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
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось проверить доступ к индикаторам",
			human_error.Internal,
		)
	}

	// includeEarlyYearData = false for visualization (we want exact year range)
	result, err := impl.svc.GetIndicatorsByYear(ctx, fromYear, toYear, false)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить индикаторы по годам",
			human_error.Internal,
		)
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
			return nil, human_error.GetHumanErrorOrWrap(
				op,
				protectedErr,
				"Не удалось получить защищенные индикаторы по годам",
				human_error.Internal,
			)
		}
		result = replaceProtectedIndicatorYears(result, protected)
	}

	result = filterIndicatorYears(result, access.canViewNational)
	indicators := lo.Map(result, func(ind homesvc.IndicatorYearData, _ int) *pb.IndicatorYearData {
		return &pb.IndicatorYearData{
			Indicator: ind.Indicator,
			Label:     ind.Label,
			Years: lo.Map(ind.Years, func(y homesvc.YearCount, _ int) *pb.YearCount {
				return &pb.YearCount{
					Year:  y.Year,
					Count: y.Count,
				}
			}),
		}
	})

	return connect.NewResponse(&pb.GetIndicatorsByYearResponse{
		Indicators:  indicators,
		LastUpdated: handlers.ResolveLastUpdated(ctx, impl.svc.GetAnalyticsLastUpdatedAt, op),
	}), nil
}
