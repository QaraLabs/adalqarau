package home

import (
	"context"
	"time"

	pb "github.com/DACA-Project/daca-api/internal/pb/home/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

const (
	defaultFromYear = 2016
)

func (i *Implementation) GetIndicatorsByYear(
	ctx context.Context,
	req *pb.GetIndicatorsByYearRequest,
) (*pb.GetIndicatorsByYearResponse, error) {
	const op = "GetIndicatorsByYear"

	// Set default year range
	fromYear := req.GetFromYear()
	if fromYear == 0 {
		fromYear = defaultFromYear
	}

	toYear := req.GetToYear()
	if toYear == 0 {
		toYear = int32(time.Now().Year())
	}

	// Validate year range
	if fromYear > toYear {
		return nil, human_error.GetHumanErrorOrWrap(
			op, nil,
			"Начальный год не может быть больше конечного",
			human_error.BadRequest,
		)
	}

	data, err := i.svc.GetIndicatorsByYear(ctx, fromYear, toYear, req.GetIncludeEarlyYearData())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Не удалось получить данные по годам",
			human_error.Internal,
		)
	}

	// Convert to proto
	indicators := make([]*pb.IndicatorYearData, 0, len(data))
	for _, item := range data {
		years := make([]*pb.YearCount, 0, len(item.Years))
		for _, y := range item.Years {
			years = append(years, &pb.YearCount{
				Year:  y.Year,
				Count: y.Count,
			})
		}
		indicators = append(indicators, &pb.IndicatorYearData{
			Indicator: item.Indicator,
			Label:     item.Label,
			Years:     years,
		})
	}

	return &pb.GetIndicatorsByYearResponse{
		Indicators: indicators,
	}, nil
}
