package visualization

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/visualization/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

func (i *Implementation) GetIndicatorsByRegion(
	ctx context.Context,
	req *connect.Request[pb.GetIndicatorsByRegionRequest],
) (*connect.Response[pb.GetIndicatorsByRegionResponse], error) {
	const op = "GetIndicatorsByRegion"

	var year *int32
	if req.Msg.Year != nil {
		y := req.Msg.GetYear()
		year = &y
	}

	result, err := i.svc.GetIndicatorsByRegion(ctx, year)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить индикаторы по регионам",
			human_error.Internal,
		)
	}

	regions := make([]*pb.RegionIndicatorData, 0, len(result))
	for _, r := range result {
		indicators := make([]*pb.IndicatorCount, 0, len(r.Indicators))
		for _, ind := range r.Indicators {
			indicators = append(indicators, &pb.IndicatorCount{
				Indicator: ind.Indicator,
				Label:     ind.Label,
				Count:     ind.Count,
			})
		}
		regions = append(regions, &pb.RegionIndicatorData{
			RegionId:             r.RegionID,
			RegionName:           r.RegionName,
			Indicators:           indicators,
			TotalContracts:       r.TotalContracts,
			Contracts_10MCount:   r.Contracts10MCount,
			DirectContractsCount: r.DirectContractsCount,
			Items_100KCount:      r.Items100KCount,
			UniquePairsCount:     r.UniquePairsCount,
		})
	}

	return connect.NewResponse(&pb.GetIndicatorsByRegionResponse{
		Regions:     regions,
		LastUpdated: handlers.ResolveLastUpdated(ctx, i.svc.GetAnalyticsLastUpdatedAt, op),
	}), nil
}
