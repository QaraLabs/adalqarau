package visualization

import (
	"context"
	"time"

	pb "github.com/DACA-Project/daca-api/internal/pb/visualization/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetTenderCompetition(
	ctx context.Context,
	req *pb.GetTenderCompetitionRequest,
) (*pb.GetTenderCompetitionResponse, error) {
	const op = "GetTenderCompetition"

	fromYear := req.GetFromYear()
	if fromYear == 0 {
		fromYear = defaultFromYear
	}

	toYear := req.GetToYear()
	if toYear == 0 {
		toYear = int32(time.Now().Year())
	}

	result, err := i.svc.GetTenderCompetitionByYear(
		ctx,
		fromYear,
		toYear,
		req.GetExcludeDirectProcurement(),
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить данные о конкуренции в тендерах",
			human_error.Internal,
		)
	}

	years := make([]*pb.TenderCompetitionYearStats, 0, len(result))
	for _, y := range result {
		years = append(years, &pb.TenderCompetitionYearStats{
			Year:            y.Year,
			AvgParticipants: y.AvgParticipants,
			TotalTenders:    y.TotalTenders,
		})
	}

	return &pb.GetTenderCompetitionResponse{
		Years: years,
	}, nil
}
