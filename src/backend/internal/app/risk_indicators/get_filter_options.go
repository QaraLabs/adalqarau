package riskindicators

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/risk_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	service "github.com/QaraLabs/adalqarau/src/backend/internal/service/risk_indicators"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (i *Implementation) GetFilterOptions(
	ctx context.Context,
	req *connect.Request[pb.GetFilterOptionsRequest],
) (*connect.Response[pb.GetFilterOptionsResponse], error) {
	const op = "risk_indicators.Implementation.GetFilterOptions"

	var getYears func(context.Context) ([]int32, error)
	var indicator string
	var months []int32
	switch req.Msg.GetIndicator() {
	case pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE:
		getYears = i.svc.ListSeasonalYearEndSpikeYears
		indicator = service.IndicatorSeasonalYearEndSpike
		months = []int32{12}
	case pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS:
		getYears = i.svc.ListDuplicatePlanCostYears
		indicator = service.IndicatorDuplicatePlanCosts
		months = calendarMonths()
	case pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES:
		getYears = i.svc.ListUnitQuantityAnomalyYears
		indicator = service.IndicatorUnitQuantityAnomalies
		months = calendarMonths()
	case pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION:
		indicator = service.IndicatorDirectAwardConcentration
	case pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED:
		indicator = service.IndicatorRepeatedNeed
	case pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION:
		indicator = service.IndicatorMultiSupplierFragmentation
	case pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT:
		indicator = service.IndicatorPaymentWithoutAct
	case pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS:
		indicator = service.IndicatorSharedSupplierContacts
	case pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT:
		indicator = service.IndicatorAnomalousPrepayment
	default:
		return nil, human_error.BadRequest(nil, "Недопустимый индикатор")
	}
	if getYears == nil {
		getYears = func(ctx context.Context) ([]int32, error) {
			return i.svc.ListRoadmapSignalYears(ctx, indicator)
		}
	}
	years, err := getYears(ctx)
	if err != nil {
		return nil, human_error.Internal(err, "Не удалось получить доступные годы")
	}
	tradeMethods, err := i.svc.ListTradeMethods(ctx, indicator)
	if err != nil {
		return nil, human_error.Internal(err, "Не удалось получить доступные способы закупки")
	}
	options, err := handlers.BuildFilterOptions(ctx, op, years, tradeMethods)
	if err != nil {
		return nil, err
	}
	options.Months = months
	return connect.NewResponse(&pb.GetFilterOptionsResponse{Options: options}), nil
}

func calendarMonths() []int32 {
	return []int32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
}
