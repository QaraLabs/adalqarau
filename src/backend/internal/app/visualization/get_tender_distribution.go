package visualization

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/DACA-Project/daca/src/backend/internal/pb/visualization/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

const defaultMaxParticipants = 10

func (i *Implementation) GetTenderDistribution(
	ctx context.Context,
	req *connect.Request[pb.GetTenderDistributionRequest],
) (*connect.Response[pb.GetTenderDistributionResponse], error) {
	const op = "GetTenderDistribution"

	var year *int32
	if req.Msg.Year != nil {
		y := req.Msg.GetYear()
		year = &y
	}

	maxParticipants := req.Msg.GetMaxParticipants()
	if maxParticipants == 0 {
		maxParticipants = defaultMaxParticipants
	}

	result, err := i.svc.GetTenderParticipantDistribution(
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

	buckets := make([]*pb.ParticipantCountBucket, 0, len(result.Buckets))
	for _, b := range result.Buckets {
		buckets = append(buckets, &pb.ParticipantCountBucket{
			ParticipantCount: b.ParticipantCount,
			TenderCount:      b.TenderCount,
			Label:            b.Label,
		})
	}

	return connect.NewResponse(&pb.GetTenderDistributionResponse{
		Buckets:      buckets,
		TotalTenders: result.TotalTenders,
		LastUpdated:  handlers.ResolveLastUpdated(ctx, i.svc.GetAnalyticsLastUpdatedAt, op),
	}), nil
}
