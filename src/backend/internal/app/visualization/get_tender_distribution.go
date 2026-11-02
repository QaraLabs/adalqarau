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

const defaultMaxParticipants = 10

func (impl *Implementation) GetTenderDistribution(
	ctx context.Context,
	req *connect.Request[pb.GetTenderDistributionRequest],
) (*connect.Response[pb.GetTenderDistributionResponse], error) {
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
		return nil, apperror.Wrap(err, apperror.ReasonTenderDistributionFailed, apperror.Internal)
	}

	buckets := lo.Map(
		result.Buckets,
		func(b home.ParticipantCountBucket, _ int) *pb.ParticipantCountBucket {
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
		LastUpdated:  request.ResolveLastUpdated(ctx, impl.logger, impl.svc.GetAnalyticsLastUpdatedAt),
	}), nil
}
