package visualization

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"github.com/DACA-Project/daca/src/backend/internal/model/contract"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/visualization/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

const defaultThreshold = 70.0

func (i *Implementation) GetHighRiskCobidders(
	ctx context.Context,
	req *connect.Request[pb.GetHighRiskCobiddersRequest],
) (*connect.Response[pb.GetHighRiskCobiddersResponse], error) {
	const op = "GetHighRiskCobidders"

	fromYear := req.Msg.GetFromYear()
	if fromYear == 0 {
		fromYear = contract.MinFinYear
	}

	toYear := req.Msg.GetToYear()
	if toYear == 0 {
		toYear = int32(time.Now().Year())
	}

	threshold := req.Msg.GetThreshold()
	if threshold == 0 {
		threshold = defaultThreshold
	}

	participantCount := req.Msg.GetParticipantCount()
	if participantCount == 0 {
		participantCount = 2
	}

	result, err := i.svc.GetHighRiskCobiddersByYear(
		ctx,
		fromYear,
		toYear,
		threshold,
		participantCount,
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить данные о высокорисковых совместных участниках",
			human_error.Internal,
		)
	}

	years := make([]*pb.HighRiskYearStats, 0, len(result.Years))
	for _, y := range result.Years {
		years = append(years, &pb.HighRiskYearStats{
			Year:      y.Year,
			PairCount: y.PairCount,
		})
	}

	return connect.NewResponse(&pb.GetHighRiskCobiddersResponse{
		Years:            years,
		ParticipantCount: participantCount,
		Threshold:        result.Threshold,
		LastUpdated:      handlers.ResolveLastUpdated(ctx, i.svc.GetAnalyticsLastUpdatedAt, op),
	}), nil
}
