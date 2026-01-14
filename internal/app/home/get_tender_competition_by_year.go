package home

import (
	"context"
	"time"

	pb "github.com/DACA-Project/daca-api/internal/pb/home/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetTenderCompetitionByYear(
	ctx context.Context,
	req *pb.GetTenderCompetitionByYearRequest,
) (*pb.GetTenderCompetitionByYearResponse, error) {
	const op = "GetTenderCompetitionByYear"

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

	data, err := i.svc.GetTenderCompetitionByYear(
		ctx,
		fromYear,
		toYear,
		req.GetExcludeDirectProcurement(),
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Не удалось получить данные о конкуренции",
			human_error.Internal,
		)
	}

	// Convert to proto
	years := make([]*pb.TenderCompetitionYearStats, 0, len(data))
	for _, y := range data {
		years = append(years, &pb.TenderCompetitionYearStats{
			Year:            y.Year,
			AvgParticipants: y.AvgParticipants,
			TotalTenders:    y.TotalTenders,
		})
	}

	return &pb.GetTenderCompetitionByYearResponse{
		Years: years,
	}, nil
}
