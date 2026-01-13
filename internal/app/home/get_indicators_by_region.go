package home

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/home/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetIndicatorsByRegion(
	ctx context.Context,
	req *pb.GetIndicatorsByRegionRequest,
) (*pb.GetIndicatorsByRegionResponse, error) {
	const op = "GetIndicatorsByRegion"

	// Get year filter (optional)
	var year *int32
	if req.GetYear() > 0 {
		yearVal := req.GetYear()
		year = &yearVal
	}

	data, err := i.svc.GetIndicatorsByRegion(ctx, year)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Не удалось получить данные по регионам",
			human_error.Internal,
		)
	}

	// Convert to proto
	regions := make([]*pb.RegionIndicatorData, 0, len(data))
	for _, item := range data {
		indicators := make([]*pb.IndicatorCount, 0, len(item.Indicators))
		for _, ind := range item.Indicators {
			indicators = append(indicators, &pb.IndicatorCount{
				Indicator: ind.Indicator,
				Label:     ind.Label,
				Count:     ind.Count,
			})
		}
		regions = append(regions, &pb.RegionIndicatorData{
			RegionId:       item.RegionID,
			RegionName:     item.RegionName,
			Indicators:     indicators,
			TotalContracts: item.TotalContracts,
		})
	}

	return &pb.GetIndicatorsByRegionResponse{
		Regions: regions,
	}, nil
}
