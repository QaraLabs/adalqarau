package visualization

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/visualization/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (impl *Implementation) GetIndicatorStatusDistribution(
	ctx context.Context,
	req *connect.Request[pb.GetIndicatorStatusDistributionRequest],
) (*connect.Response[pb.GetIndicatorStatusDistributionResponse], error) {
	const op = "visualization.Implementation.GetIndicatorStatusDistribution"

	yearPtr, err := resolveVisualizationOptionalYear(ctx, req.Msg.Year != nil, req.Msg.GetYear())
	if err != nil {
		return nil, err
	}

	var year int32
	if yearPtr != nil {
		year = *yearPtr
	}

	access, err := impl.resolveVisualizationAccess(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось проверить доступ к индикаторам",
			human_error.Internal,
		)
	}

	indicators, err := impl.svc.GetVisualizationIndicatorsSummary(ctx, year)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить распределение статусов",
			human_error.Internal,
		)
	}

	var totalPending, totalInProgress, totalResolved, totalRejected int64
	byIndicator := make([]*pb.IndicatorStatusCounts, 0, len(indicators))

	for _, ind := range indicators {
		if !access.canViewNational(ind.Indicator) {
			continue
		}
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

	return connect.NewResponse(&pb.GetIndicatorStatusDistributionResponse{
		Pending:      totalPending,
		InProgress:   totalInProgress,
		Resolved:     totalResolved,
		Rejected:     totalRejected,
		ByIndicators: byIndicator,
		LastUpdated:  handlers.ResolveLastUpdated(ctx, impl.svc.GetAnalyticsLastUpdatedAt, op),
	}), nil
}
