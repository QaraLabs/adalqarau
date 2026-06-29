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

const defaultMaxParticipants = 10

func (impl *Implementation) GetTenderDistribution(
	ctx context.Context,
	req *connect.Request[pb.GetTenderDistributionRequest],
) (*connect.Response[pb.GetTenderDistributionResponse], error) {
	const op = "visualization.Implementation.GetTenderDistribution"

	year, err := resolveVisualizationOptionalYear(ctx, req.Msg.Year != nil, req.Msg.GetYear())
	if err != nil {
		return nil, err
	}

	maxParticipants := req.Msg.GetMaxParticipants()
	if maxParticipants == 0 {
		maxParticipants = defaultMaxParticipants
	}

	result, err := impl.svc.GetTenderParticipantDistribution(
		ctx,
		year,
		maxParticipants,
		req.Msg.GetExcludeDirectProcurement(),
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить распределение тендеров",
			human_error.Internal,
		)
	}

	buckets := lo.Map(
		result.Buckets,
		func(b homesvc.ParticipantCountBucket, _ int) *pb.ParticipantCountBucket {
			return &pb.ParticipantCountBucket{
				ParticipantCount: b.ParticipantCount,
				TenderCount:      b.TenderCount,
				Label:            b.Label,
			}
		},
	)

	return connect.NewResponse(&pb.GetTenderDistributionResponse{
		Buckets:      buckets,
		TotalTenders: result.TotalTenders,
		LastUpdated:  handlers.ResolveLastUpdated(ctx, impl.svc.GetAnalyticsLastUpdatedAt, op),
	}), nil
}
