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

func (impl *Implementation) GetIndicatorsByRegion(
	ctx context.Context,
	req *connect.Request[pb.GetIndicatorsByRegionRequest],
) (*connect.Response[pb.GetIndicatorsByRegionResponse], error) {
	const op = "visualization.Implementation.GetIndicatorsByRegion"

	year, err := resolveVisualizationOptionalYear(ctx, req.Msg.Year != nil, req.Msg.GetYear())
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

	result, err := impl.svc.GetIndicatorsByRegion(ctx, year)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить индикаторы по регионам",
			human_error.Internal,
		)
	}

	result = filterRegionIndicators(result, access)
	regions := lo.Map(result, func(r homesvc.RegionIndicatorData, _ int) *pb.RegionIndicatorData {
		return &pb.RegionIndicatorData{
			RegionId:   r.RegionID,
			RegionName: r.RegionName,
			Indicators: lo.Map(
				r.Indicators,
				func(ind homesvc.IndicatorCount, _ int) *pb.IndicatorCount {
					return &pb.IndicatorCount{
						Indicator: ind.Indicator,
						Label:     ind.Label,
						Count:     ind.Count,
					}
				},
			),
			TotalContracts:       r.TotalContracts,
			Contracts_10MCount:   r.Contracts10MCount,
			DirectContractsCount: r.DirectContractsCount,
			Items_100KCount:      r.Items100KCount,
			UniquePairsCount:     r.UniquePairsCount,
		}
	})

	return connect.NewResponse(&pb.GetIndicatorsByRegionResponse{
		Regions:     regions,
		LastUpdated: handlers.ResolveLastUpdated(ctx, impl.svc.GetAnalyticsLastUpdatedAt, op),
	}), nil
}
