package home

import (
	"context"
	"time"

	pb "github.com/DACA-Project/daca-api/internal/pb/home/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetHighRiskCobiddersByYear(
	ctx context.Context,
	req *pb.GetHighRiskCobiddersByYearRequest,
) (*pb.GetHighRiskCobiddersByYearResponse, error) {
	const op = "GetHighRiskCobiddersByYear"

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

	// Get threshold (default 70)
	threshold := req.GetThreshold()
	if threshold == 0 {
		threshold = 70
	}

	// Get participant count (default 2 for pairs)
	participantCount := req.GetParticipantCount()
	if participantCount == 0 {
		participantCount = 2
	}

	data, err := i.svc.GetHighRiskCobiddersByYear(
		ctx,
		fromYear,
		toYear,
		threshold,
		participantCount,
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Не удалось получить данные о совместных участниках",
			human_error.Internal,
		)
	}

	// Convert to proto
	years := make([]*pb.HighRiskCobiddersYearStats, 0, len(data.Years))
	for _, y := range data.Years {
		years = append(years, &pb.HighRiskCobiddersYearStats{
			Year:      y.Year,
			PairCount: y.PairCount,
		})
	}

	return &pb.GetHighRiskCobiddersByYearResponse{
		Years:     years,
		Threshold: data.Threshold,
	}, nil
}
