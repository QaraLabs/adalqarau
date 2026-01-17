package visualization

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/region"
	pb "github.com/DACA-Project/daca-api/internal/pb/visualization/v1"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (i *Implementation) GetIndicatorStatusDistribution(
	ctx context.Context,
	req *pb.GetIndicatorStatusDistributionRequest,
) (*pb.GetIndicatorStatusDistributionResponse, error) {
	const op = "GetIndicatorStatusDistribution"

	var year int32
	if req.Year != nil {
		year = req.GetYear()
	}

	// Get indicator summary for all regions
	result, err := i.svc.GetIndicatorsSummary(ctx, region.Regions{}, year)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить распределение статусов",
			human_error.Internal,
		)
	}

	// Aggregate totals across all indicators
	var totalPending, totalInProgress, totalResolved, totalRejected int64
	byIndicator := make([]*pb.IndicatorStatusCounts, 0, len(result.Indicators))

	for _, ind := range result.Indicators {
		totalPending += ind.Pending
		totalInProgress += ind.InProgress
		totalResolved += ind.Resolved
		totalRejected += ind.Rejected

		byIndicator = append(byIndicator, &pb.IndicatorStatusCounts{
			Indicator:  ind.Indicator,
			Label:      ind.Label,
			Pending:    ind.Pending,
			InProgress: ind.InProgress,
			Resolved:   ind.Resolved,
			Rejected:   ind.Rejected,
		})
	}

	return &pb.GetIndicatorStatusDistributionResponse{
		Pending:      totalPending,
		InProgress:   totalInProgress,
		Resolved:     totalResolved,
		Rejected:     totalRejected,
		ByIndicators: byIndicator,
	}, nil
}
