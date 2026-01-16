package visualization

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/visualization/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

const defaultMaxParticipants = 10

func (i *Implementation) GetTenderDistribution(
	ctx context.Context,
	req *pb.GetTenderDistributionRequest,
) (*pb.GetTenderDistributionResponse, error) {
	const op = "GetTenderDistribution"

	var year *int32
	if req.Year != nil {
		y := req.GetYear()
		year = &y
	}

	maxParticipants := req.GetMaxParticipants()
	if maxParticipants == 0 {
		maxParticipants = defaultMaxParticipants
	}

	result, err := i.svc.GetTenderParticipantDistribution(
		ctx,
		year,
		maxParticipants,
		req.GetExcludeDirectProcurement(),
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

	return &pb.GetTenderDistributionResponse{
		Buckets:      buckets,
		TotalTenders: result.TotalTenders,
	}, nil
}
