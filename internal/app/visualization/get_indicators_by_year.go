package visualization

import (
	"context"
	"time"

	pb "github.com/DACA-Project/daca-api/internal/pb/visualization/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetIndicatorsByYear(
	ctx context.Context,
	req *pb.GetIndicatorsByYearRequest,
) (*pb.GetIndicatorsByYearResponse, error) {
	const op = "GetIndicatorsByYear"

	fromYear := req.GetFromYear()
	if fromYear == 0 {
		fromYear = defaultFromYear
	}

	toYear := req.GetToYear()
	if toYear == 0 {
		toYear = int32(time.Now().Year())
	}

	// includeEarlyYearData = false for visualization (we want exact year range)
	result, err := i.svc.GetIndicatorsByYear(ctx, fromYear, toYear, false)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить индикаторы по годам",
			human_error.Internal,
		)
	}

	indicators := make([]*pb.IndicatorYearData, 0, len(result))
	for _, ind := range result {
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

	return &pb.GetIndicatorsByYearResponse{
		Indicators: indicators,
	}, nil
}
