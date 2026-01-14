package home

import (
	"context"

	pb "github.com/DACA-Project/daca-api/internal/pb/home/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetTenderParticipantDistribution(
	ctx context.Context,
	req *pb.GetTenderParticipantDistributionRequest,
) (*pb.GetTenderParticipantDistributionResponse, error) {
	const op = "GetTenderParticipantDistribution"

	// Get optional year filter
	var year *int32
	if req.Year != nil {
		y := req.GetYear()
		year = &y
	}

	// Get max participants (default 10)
	maxParticipants := req.GetMaxParticipants()
	if maxParticipants == 0 {
		maxParticipants = 10
	}

	data, err := i.svc.GetTenderParticipantDistribution(
		ctx,
		year,
		maxParticipants,
		req.GetExcludeDirectProcurement(),
	)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Не удалось получить распределение участников",
			human_error.Internal,
		)
	}

	// Convert to proto
	buckets := make([]*pb.ParticipantCountBucket, 0, len(data.Buckets))
	for _, b := range data.Buckets {
		buckets = append(buckets, &pb.ParticipantCountBucket{
			ParticipantCount: b.ParticipantCount,
			TenderCount:      b.TenderCount,
			Label:            b.Label,
		})
	}

	return &pb.GetTenderParticipantDistributionResponse{
		Buckets:      buckets,
		TotalTenders: data.TotalTenders,
	}, nil
}
