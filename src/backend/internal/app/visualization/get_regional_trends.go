package visualization

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"github.com/DACA-Project/daca/src/backend/internal/model/contract"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/visualization/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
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

	indicators := make([]*pb.IndicatorYearData, 0, len(result.Indicators))
	for _, ind := range result.Indicators {
		years := make([]*pb.YearCount, 0, len(ind.Years))
		for _, y := range ind.Years {
			years = append(years, &pb.YearCount{
				Year:  y.Year,
				Count: y.Count,
			})
		}
		indicators = append(indicators, &pb.IndicatorYearData{
			Indicator: ind.Indicator,
			Label:     ind.Label,
			Years:     years,
		})
	}

	contractsByYear := make([]*pb.YearCount, 0, len(result.ContractsByYear))
	for _, c := range result.ContractsByYear {
		contractsByYear = append(contractsByYear, &pb.YearCount{
			Year:  c.Year,
			Count: c.Count,
		})
	}

	// Map normalization bases
	contracts10MByYears := make([]*pb.YearCount, 0, len(result.Contracts10MByYears))
	for _, c := range result.Contracts10MByYears {
		contracts10MByYears = append(
			contracts10MByYears,
			&pb.YearCount{Year: c.Year, Count: c.Count},
		)
	}

	directContractsByYears := make([]*pb.YearCount, 0, len(result.DirectContractsByYears))
	for _, c := range result.DirectContractsByYears {
		directContractsByYears = append(
			directContractsByYears,
			&pb.YearCount{Year: c.Year, Count: c.Count},
		)
	}

	items100KByYears := make([]*pb.YearCount, 0, len(result.Items100KByYears))
	for _, c := range result.Items100KByYears {
		items100KByYears = append(items100KByYears, &pb.YearCount{Year: c.Year, Count: c.Count})
	}

	uniquePairsByYears := make([]*pb.YearCount, 0, len(result.UniquePairsByYears))
	for _, c := range result.UniquePairsByYears {
		uniquePairsByYears = append(uniquePairsByYears, &pb.YearCount{Year: c.Year, Count: c.Count})
	}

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
