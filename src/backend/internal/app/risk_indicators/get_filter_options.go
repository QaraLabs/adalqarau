package riskindicators

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/risk_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (i *Implementation) GetFilterOptions(
	ctx context.Context,
	req *connect.Request[pb.GetFilterOptionsRequest],
) (*connect.Response[pb.GetFilterOptionsResponse], error) {
	const op = "risk_indicators.Implementation.GetFilterOptions"

	var getYears func(context.Context) ([]int32, error)
	switch req.Msg.GetIndicator() {
	case pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE:
		getYears = i.svc.ListSeasonalYearEndSpikeYears
	case pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS:
		getYears = i.svc.ListDuplicatePlanCostYears
	case pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES:
		getYears = i.svc.ListUnitQuantityAnomalyYears
	default:
		return nil, human_error.BadRequest(nil, "Недопустимый индикатор")
	}
	years, err := getYears(ctx)
	if err != nil {
		return nil, human_error.Internal(err, "Не удалось получить доступные годы")
	}
	options, err := handlers.BuildFilterOptions(ctx, op, years, []string{})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&pb.GetFilterOptionsResponse{Options: options}), nil
}
