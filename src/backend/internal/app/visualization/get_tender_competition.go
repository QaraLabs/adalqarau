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

func (i *Implementation) GetTenderCompetition(
	ctx context.Context,
	req *connect.Request[pb.GetTenderCompetitionRequest],
) (*connect.Response[pb.GetTenderCompetitionResponse], error) {
	const op = "GetTenderCompetition"

	fromYear := req.Msg.GetFromYear()
	if fromYear == 0 {
		fromYear = contract.MinFinYear
	}

	toYear := req.Msg.GetToYear()
	if toYear == 0 {
		toYear = int32(time.Now().Year())
	}

	result, err := i.svc.GetTenderCompetitionByYear(
		ctx,
		fromYear,
		toYear,
		req.Msg.GetExcludeDirectProcurement(),
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить данные о конкуренции в тендерах",
			human_error.Internal,
		)
	}

	years := lo.Map(result, func(y homesvc.TenderCompetitionYearStats, _ int) *pb.TenderCompetitionYearStats {
		return &pb.TenderCompetitionYearStats{
			Year:            y.Year,
			AvgParticipants: y.AvgParticipants,
			TotalTenders:    y.TotalTenders,
		}
	})

	return connect.NewResponse(&pb.GetTenderCompetitionResponse{
		Years:       years,
		LastUpdated: handlers.ResolveLastUpdated(ctx, i.svc.GetAnalyticsLastUpdatedAt, op),
	}), nil
}
