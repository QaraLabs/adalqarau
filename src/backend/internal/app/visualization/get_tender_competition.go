package visualization

import (
	"context"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	"github.com/samber/lo"
)

func (impl *Implementation) GetTenderCompetition(
	ctx context.Context,
	req *connect.Request[pb.GetTenderCompetitionRequest],
) (*connect.Response[pb.GetTenderCompetitionResponse], error) {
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
		return nil, apperror.Wrap(err, apperror.ReasonTenderCompetitionFailed, apperror.Internal)
	}

	years := lo.Map(
		result,
		func(y home.TenderCompetitionYearStats, _ int) *pb.TenderCompetitionYearStats {
			return &pb.TenderCompetitionYearStats{
				Year:            y.Year,
				AvgParticipants: y.AvgParticipants,
				TotalTenders:    y.TotalTenders,
			}
		},
	)

	return connect.NewResponse(&pb.GetTenderCompetitionResponse{
		Years:       years,
		LastUpdated: request.ResolveLastUpdated(ctx, impl.logger, impl.svc.GetAnalyticsLastUpdatedAt),
	}), nil
}
