package visualization

import (
	"context"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	"github.com/samber/lo"
)

func (impl *Implementation) GetRegionalTrends(
	ctx context.Context,
	req *connect.Request[pb.GetRegionalTrendsRequest],
) (*connect.Response[pb.GetRegionalTrendsResponse], error) {
	const op = "visualization.Implementation.GetRegionalTrends"

	regionID := req.Msg.GetRegionId()
	if regionID == 0 {
		return nil, apperror.Wrap(
			op,
			nil,
			apperror.ReasonRegionRequired,
			apperror.BadRequest,
		)
	}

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
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonIndicatorAccessCheckFailed,
			apperror.Internal,
		)
	}

	result, err := impl.svc.GetIndicatorsByYearAndRegion(ctx, regionID, fromYear, toYear)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonRegionalTrendsFailed,
			apperror.Internal,
		)
	}

	toYearCount := func(c homesvc.YearCount, _ int) *pb.YearCount {
		return &pb.YearCount{Year: c.Year, Count: c.Count}
	}

	result.Indicators = filterIndicatorYears(result.Indicators, func(indicator string) bool {
		return access.canViewInRegion(indicator, regionID)
	})
	indicators := lo.Map(
		result.Indicators,
		func(ind homesvc.IndicatorYearData, _ int) *pb.IndicatorYearData {
			return &pb.IndicatorYearData{
				Indicator: ind.Indicator,
				Label:     ind.Label,
				Years:     lo.Map(ind.Years, toYearCount),
			}
		},
	)

	contractsByYear := lo.Map(result.ContractsByYear, toYearCount)

	contracts10MByYears := lo.Map(result.Contracts10MByYears, toYearCount)

	directContractsByYears := lo.Map(result.DirectContractsByYears, toYearCount)

	items100KByYears := lo.Map(result.Items100KByYears, toYearCount)

	uniquePairsByYears := lo.Map(result.UniquePairsByYears, toYearCount)

	return connect.NewResponse(&pb.GetRegionalTrendsResponse{
		RegionId:               result.RegionID,
		RegionName:             result.RegionName,
		Indicators:             indicators,
		ContractsByYears:       contractsByYear,
		Contracts_10MByYears:   contracts10MByYears,
		DirectContractsByYears: directContractsByYears,
		Items_100KByYears:      items100KByYears,
		UniquePairsByYears:     uniquePairsByYears,
		LastUpdated: handlers.ResolveLastUpdated(
			ctx,
			impl.logger,
			impl.svc.GetAnalyticsLastUpdatedAt,
			op,
		),
	}), nil
}
