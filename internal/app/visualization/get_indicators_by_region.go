package visualization

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/visualization/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetIndicatorsByRegion(
	ctx context.Context,
	req *pb.GetIndicatorsByRegionRequest,
) (*pb.GetIndicatorsByRegionResponse, error) {
	const op = "GetIndicatorsByRegion"

	var year *int32
	if req.Year != nil {
		y := req.GetYear()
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
			RegionId:       r.RegionID,
			RegionName:     r.RegionName,
			Indicators:     indicators,
			TotalContracts: r.TotalContracts,
		})
	}

	return &pb.GetIndicatorsByRegionResponse{
		Regions: regions,
	}, nil
}
