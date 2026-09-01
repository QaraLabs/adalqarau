package riskindicators

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	service "github.com/QaraLabs/adalqarau/src/backend/internal/service/risk_indicators"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/filters"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

func (i *Implementation) listRoadmapSignals(
	ctx context.Context,
	req *pbshared.RoadmapSignalsRequest,
	indicator string,
) (*pbshared.RoadmapSignalsResponse, error) {
	const op = "risk_indicators.Implementation.ListRoadmapSignals"

	filter, err := buildListFilter(
		ctx,
		req.GetPagination(),
		req.GetCommonFilters(),
		nil,
		pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
	)
	if err != nil {
		return nil, err
	}
	filter.TruCode = req.GetTruCode()
	if req.GetSortField() != "" &&
		(req.GetSortOrder() == pbshared.SortOrder_SORT_ORDER_ASC ||
			req.GetSortOrder() == pbshared.SortOrder_SORT_ORDER_DESC) {
		filter.SortField = req.GetSortField()
		filter.SortAsc = req.GetSortOrder() == pbshared.SortOrder_SORT_ORDER_ASC
		filter.HasSort = true
	}
	items, total, err := i.svc.ListRoadmapSignals(ctx, indicator, filter)
	if err != nil {
		return nil, listError(op, err)
	}

	return &pbshared.RoadmapSignalsResponse{
		Signals: roadmapSignalsToProto(items),
		Page:    pageDescriptor(total, filter),
	}, nil
}

func (i *Implementation) ListSeasonalYearEndSpikes(
	ctx context.Context,
	req *connect.Request[pb.ListSeasonalYearEndSpikesRequest],
) (*connect.Response[pb.ListSeasonalYearEndSpikesResponse], error) {
	const op = "risk_indicators.Implementation.ListSeasonalYearEndSpikes"

	filter, err := buildListFilter(
		ctx,
		req.Msg.GetPagination(),
		req.Msg.GetCommonFilters(),
		req.Msg.GetSort(),
		pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
	)
	if err != nil {
		return nil, err
	}
	items, total, lastUpdated, err := i.svc.ListSeasonalYearEndSpikes(ctx, filter)
	if err != nil {
		return nil, listError(op, err)
	}

	return connect.NewResponse(&pb.ListSeasonalYearEndSpikesResponse{
		SeasonalYearEndSpikes: seasonalYearEndSpikesToProto(items),
		Page:                  pageDescriptor(total, filter),
		LastUpdated:           timeToProto(lastUpdated),
	}), nil
}

func (i *Implementation) ListDuplicatePlanCosts(
	ctx context.Context,
	req *connect.Request[pb.ListDuplicatePlanCostsRequest],
) (*connect.Response[pb.ListDuplicatePlanCostsResponse], error) {
	const op = "risk_indicators.Implementation.ListDuplicatePlanCosts"

	filter, err := buildListFilter(
		ctx,
		req.Msg.GetPagination(),
		req.Msg.GetCommonFilters(),
		req.Msg.GetSort(),
		pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS,
	)
	if err != nil {
		return nil, err
	}
	filter.TruCode = req.Msg.GetTruCode()
	items, total, lastUpdated, err := i.svc.ListDuplicatePlanCosts(ctx, filter)
	if err != nil {
		return nil, listError(op, err)
	}

	return connect.NewResponse(&pb.ListDuplicatePlanCostsResponse{
		DuplicatePlanCosts: duplicatePlanCostsToProto(items),
		Page:               pageDescriptor(total, filter),
		LastUpdated:        timeToProto(lastUpdated),
	}), nil
}

func (i *Implementation) ListUnitQuantityAnomalies(
	ctx context.Context,
	req *connect.Request[pb.ListUnitQuantityAnomaliesRequest],
) (*connect.Response[pb.ListUnitQuantityAnomaliesResponse], error) {
	const op = "risk_indicators.Implementation.ListUnitQuantityAnomalies"

	filter, err := buildListFilter(
		ctx,
		req.Msg.GetPagination(),
		req.Msg.GetCommonFilters(),
		req.Msg.GetSort(),
		pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES,
	)
	if err != nil {
		return nil, err
	}
	items, total, lastUpdated, err := i.svc.ListUnitQuantityAnomalies(ctx, filter)
	if err != nil {
		return nil, listError(op, err)
	}

	return connect.NewResponse(&pb.ListUnitQuantityAnomaliesResponse{
		UnitQuantityAnomalies: unitQuantityAnomaliesToProto(items),
		Page:                  pageDescriptor(total, filter),
		LastUpdated:           timeToProto(lastUpdated),
	}), nil
}

func buildListFilter(
	ctx context.Context,
	pagination *pbshared.PaginationRequest,
	commonFilters *pbshared.CommonFilters,
	sortCriterion *pbshared.SortCriteria,
	sortIndicator pbshared.SortIndicator,
) (service.ListFilter, error) {
	ctxInfo, err := handlers.GetContextInfoSafely(ctx, "risk_indicators.buildListFilter")
	if err != nil {
		return service.ListFilter{}, err
	}

	normalized, err := filters.NormalizePagination(pagination.GetPage(), pagination.GetLimit())
	if err != nil {
		return service.ListFilter{}, human_error.BadRequest(err, "Некорректные параметры пагинации")
	}

	filter := service.ListFilter{
		Page:  normalized.Page,
		Limit: normalized.Limit,
	}
	if len(commonFilters.GetYears()) > 0 {
		filter.Year = commonFilters.GetYears()[0]
	}
	filter.Years = append([]int32(nil), commonFilters.GetYears()...)
	filter.Months = append([]int32(nil), commonFilters.GetMonths()...)
	filter.TradeMethods = append([]string(nil), commonFilters.GetTradeMethods()...)
	requestedRegionIDs := make([]int32, 0, len(commonFilters.GetRegions()))
	for _, requestedRegion := range commonFilters.GetRegions() {
		requestedRegionIDs = append(requestedRegionIDs, int32(requestedRegion))
	}
	resolvedRegionIDs, err := ctxInfo.Regions.ResolveRequestedInt32s(requestedRegionIDs)
	if err != nil {
		return service.ListFilter{}, human_error.BadRequest(err, "Нет доступа к запрошенному региону")
	}
	filter.RegionIDs = make([]int32, 0, len(resolvedRegionIDs))
	for _, regionID := range resolvedRegionIDs {
		filter.RegionIDs = append(filter.RegionIDs, int32(regionID))
	}
	searchText := commonFilters.GetSearch()
	if searchText != nil {
		filter.CustomerSearch = searchText.GetCustomer()
		filter.CustomerBIN = searchText.GetCustomerBin()
		filter.SupplierSearch = searchText.GetSupplier()
		filter.SupplierBIN = searchText.GetSupplierBin()
		filter.IDSearch = searchText.GetId()
		filter.ContractID = searchText.GetContractId()
		filter.TenderID = searchText.GetTenderId()
	}
	if sortCriterion != nil && sortCriterion.GetIndicator() == sortIndicator &&
		sortCriterion.GetSortField() != "" &&
		(sortCriterion.GetSortOrder() == pbshared.SortOrder_SORT_ORDER_ASC ||
			sortCriterion.GetSortOrder() == pbshared.SortOrder_SORT_ORDER_DESC) {
		filter.SortField = sortCriterion.GetSortField()
		filter.SortAsc = sortCriterion.GetSortOrder() == pbshared.SortOrder_SORT_ORDER_ASC
		filter.HasSort = true
	}

	return filter, nil
}

func pageDescriptor(total int, filter service.ListFilter) *pbshared.PageDescriptor {
	totalPages := int32(0)
	if total > 0 {
		totalPages = int32((total + int(filter.Limit) - 1) / int(filter.Limit))
	}
	return &pbshared.PageDescriptor{
		CurrentPage:  filter.Page,
		TotalPages:   totalPages,
		TotalCount:   int32(total),
		CurrentLimit: filter.Limit,
	}
}

func listError(operation string, err error) error {
	return human_error.GetHumanErrorOrWrap(
		operation,
		err,
		"Не удалось получить индикаторы риска",
		human_error.Internal,
	)
}
