package visualization

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1"
	homesvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/home"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	"github.com/samber/lo"
)

const defaultThreshold = 70.0

func (impl *Implementation) GetHighRiskCobidders(
	ctx context.Context,
	req *connect.Request[pb.GetHighRiskCobiddersRequest],
) (*connect.Response[pb.GetHighRiskCobiddersResponse], error) {
	const op = "visualization.Implementation.GetHighRiskCobidders"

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
	// Groups of four are no longer computed; only pairs and triples exist.
	if participantCount != 2 && participantCount != 3 {
		return nil, apperror.BadRequest(nil, apperror.ReasonInvalidGroupSize)
	}

	result, err := impl.svc.GetHighRiskCobiddersByYear(
		ctx,
		fromYear,
		toYear,
		threshold,
		participantCount,
	)
	if err != nil {
		return nil, apperror.Wrap(
			op,
			err,
			apperror.ReasonHighRiskCobiddersFailed,
			apperror.Internal,
		)
	}

	years := lo.Map(
		result.Years,
		func(y homesvc.HighRiskCobiddersYearStats, _ int) *pb.HighRiskYearStats {
			return &pb.HighRiskYearStats{
				Year:      y.Year,
				PairCount: y.PairCount,
			}
		},
	)

	return connect.NewResponse(&pb.GetHighRiskCobiddersResponse{
		Years:            years,
		ParticipantCount: participantCount,
		Threshold:        result.Threshold,
		LastUpdated:      handlers.ResolveLastUpdated(ctx, impl.logger, impl.svc.GetAnalyticsLastUpdatedAt, op),
	}), nil
}
