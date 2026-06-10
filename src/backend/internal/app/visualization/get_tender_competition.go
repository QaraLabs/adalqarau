package visualization

import (
	"context"

	"connectrpc.com/connect"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/samber/lo"
)

func (impl *Implementation) GetTenderCompetition(
	ctx context.Context,
	req *connect.Request[pb.GetTenderCompetitionRequest],
) (*connect.Response[pb.GetTenderCompetitionResponse], error) {
	const op = "visualization.Implementation.GetTenderCompetition"

	fromYear, toYear, err := resolveVisualizationYearRange(
		ctx,
		req.Msg.GetFromYear(),
		req.Msg.GetToYear(),
	)
	if err != nil {
		return nil, err
	}

	result, err := impl.svc.GetTenderCompetitionByYear(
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

	years := lo.Map(
		result,
		func(y homesvc.TenderCompetitionYearStats, _ int) *pb.TenderCompetitionYearStats {
			return &pb.TenderCompetitionYearStats{
				Year:            y.Year,
				AvgParticipants: y.AvgParticipants,
				TotalTenders:    y.TotalTenders,
			}
		},
	)

	return connect.NewResponse(&pb.GetTenderCompetitionResponse{
		Years:       years,
		LastUpdated: handlers.ResolveLastUpdated(ctx, impl.svc.GetAnalyticsLastUpdatedAt, op),
	}), nil
}
