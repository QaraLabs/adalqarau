package visualization

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"github.com/DACA-Project/daca/src/backend/internal/model/contract"
	pb "github.com/DACA-Project/daca/src/backend/internal/pb/visualization/v1"
	homesvc "github.com/DACA-Project/daca/src/backend/internal/service/home"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"github.com/samber/lo"
)

func (i *Implementation) GetRegionalTrends(
	ctx context.Context,
	req *connect.Request[pb.GetRegionalTrendsRequest],
) (*connect.Response[pb.GetRegionalTrendsResponse], error) {
	const op = "GetRegionalTrends"

	regionID := req.Msg.GetRegionId()
	if regionID == 0 {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			nil,
			"Необходимо указать регион",
			human_error.BadRequest,
		)
	}

	fromYear := req.Msg.GetFromYear()
	if fromYear == 0 {
		fromYear = contract.MinFinYear
	}

	toYear := req.Msg.GetToYear()
	if toYear == 0 {
		toYear = int32(time.Now().Year())
	}

	result, err := i.svc.GetIndicatorsByYearAndRegion(ctx, regionID, fromYear, toYear)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить региональные тренды",
			human_error.Internal,
		)
	}

	toYearCount := func(c homesvc.YearCount, _ int) *pb.YearCount {
		return &pb.YearCount{Year: c.Year, Count: c.Count}
	}

	indicators := lo.Map(result.Indicators, func(ind homesvc.IndicatorYearData, _ int) *pb.IndicatorYearData {
		return &pb.IndicatorYearData{
			Indicator: ind.Indicator,
			Label:     ind.Label,
			Years:     lo.Map(ind.Years, toYearCount),
		}
	})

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
			i.svc.GetAnalyticsLastUpdatedAt,
			op,
		),
	}), nil
}
