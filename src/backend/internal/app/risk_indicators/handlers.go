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

func (i *Implementation) ListIndicatorAccessFlags(
	ctx context.Context,
	_ *connect.Request[pb.ListIndicatorAccessFlagsRequest],
) (*connect.Response[pb.ListIndicatorAccessFlagsResponse], error) {
	const op = "risk_indicators.Implementation.ListIndicatorAccessFlags"

	flags, err := i.svc.ListIndicatorAccessFlags(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить настройки доступа к индикаторам",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.ListIndicatorAccessFlagsResponse{Flags: flags}), nil
}

func (i *Implementation) ListSeasonalYearEndSpikes(
	ctx context.Context,
	req *connect.Request[pb.ListSeasonalYearEndSpikesRequest],
) (*connect.Response[pb.ListSeasonalYearEndSpikesResponse], error) {
	const op = "risk_indicators.Implementation.ListSeasonalYearEndSpikes"

	filter, err := buildListFilter(
		ctx,
		req.Msg.GetPagination(),
		req.Msg.GetSearchText(),
		req.Msg.GetYear(),
		req.Msg.GetStatus(),
	)
	if err != nil {
		return nil, err
	}
	items, total, lastUpdated, err := i.svc.ListSeasonalYearEndSpikes(ctx, filter)
	if err != nil {
		return nil, listError(op, err)
	}

	return connect.NewResponse(&pb.ListSeasonalYearEndSpikesResponse{
		SeasonalYearEndSpikes: items,
		Page:                  pageDescriptor(total, filter),
		LastUpdated:           lastUpdated,
	}), nil
}

func (i *Implementation) ListSeasonalYearEndSpikeYears(
	ctx context.Context,
	_ *connect.Request[pb.ListSeasonalYearEndSpikeYearsRequest],
) (*connect.Response[pb.ListSeasonalYearEndSpikeYearsResponse], error) {
	const op = "risk_indicators.Implementation.ListSeasonalYearEndSpikeYears"

	years, err := i.svc.ListSeasonalYearEndSpikeYears(ctx)
	if err != nil {
		return nil, listError(op, err)
	}
	if years == nil {
		years = []int32{}
	}
	return connect.NewResponse(&pb.ListSeasonalYearEndSpikeYearsResponse{Years: years}), nil
}

func (i *Implementation) ProcessSeasonalYearEndSpikes(
	ctx context.Context,
	_ *connect.Request[pb.ProcessSeasonalYearEndSpikesRequest],
) (*connect.Response[pb.ProcessSeasonalYearEndSpikesResponse], error) {
	const op = "risk_indicators.Implementation.ProcessSeasonalYearEndSpikes"

	count, lastUpdated, err := i.svc.ProcessSeasonalYearEndSpikes(ctx)
	if err != nil {
		return nil, processError(op, err)
	}
	return connect.NewResponse(&pb.ProcessSeasonalYearEndSpikesResponse{
		ProcessedCount: count,
		LastUpdated:    lastUpdated,
	}), nil
}

func (i *Implementation) UpdateSeasonalYearEndSpike(
	ctx context.Context,
	req *connect.Request[pb.UpdateSeasonalYearEndSpikeRequest],
) (*connect.Response[pb.UpdateSeasonalYearEndSpikeResponse], error) {
	const op = "risk_indicators.Implementation.UpdateSeasonalYearEndSpike"

	if err := handlers.EnsureNotViewer(ctx, "Роль 'viewer' разрешает только чтение"); err != nil {
		return nil, err
	}
	if err := i.svc.UpdateSeasonalYearEndSpike(ctx, updateRequest(req.Msg.GetId(), int32(req.Msg.GetStatus()), req.Msg.Reason, req.Msg.AssignedTo)); err != nil {
		return nil, updateError(op, err)
	}
	return connect.NewResponse(&pb.UpdateSeasonalYearEndSpikeResponse{}), nil
}

func (i *Implementation) ListDuplicatePlanCosts(
	ctx context.Context,
	req *connect.Request[pb.ListDuplicatePlanCostsRequest],
) (*connect.Response[pb.ListDuplicatePlanCostsResponse], error) {
	const op = "risk_indicators.Implementation.ListDuplicatePlanCosts"

	filter, err := buildListFilter(
		ctx,
		req.Msg.GetPagination(),
		req.Msg.GetSearchText(),
		req.Msg.GetYear(),
		req.Msg.GetStatus(),
	)
	if err != nil {
		return nil, err
	}
	items, total, lastUpdated, err := i.svc.ListDuplicatePlanCosts(ctx, filter)
	if err != nil {
		return nil, listError(op, err)
	}

	return connect.NewResponse(&pb.ListDuplicatePlanCostsResponse{
		DuplicatePlanCosts: items,
		Page:               pageDescriptor(total, filter),
		LastUpdated:        lastUpdated,
	}), nil
}

func (i *Implementation) ListDuplicatePlanCostYears(
	ctx context.Context,
	_ *connect.Request[pb.ListDuplicatePlanCostYearsRequest],
) (*connect.Response[pb.ListDuplicatePlanCostYearsResponse], error) {
	const op = "risk_indicators.Implementation.ListDuplicatePlanCostYears"

	years, err := i.svc.ListDuplicatePlanCostYears(ctx)
	if err != nil {
		return nil, listError(op, err)
	}
	if years == nil {
		years = []int32{}
	}
	return connect.NewResponse(&pb.ListDuplicatePlanCostYearsResponse{Years: years}), nil
}

func (i *Implementation) ProcessDuplicatePlanCosts(
	ctx context.Context,
	_ *connect.Request[pb.ProcessDuplicatePlanCostsRequest],
) (*connect.Response[pb.ProcessDuplicatePlanCostsResponse], error) {
	const op = "risk_indicators.Implementation.ProcessDuplicatePlanCosts"

	count, lastUpdated, err := i.svc.ProcessDuplicatePlanCosts(ctx)
	if err != nil {
		return nil, processError(op, err)
	}
	return connect.NewResponse(&pb.ProcessDuplicatePlanCostsResponse{
		ProcessedCount: count,
		LastUpdated:    lastUpdated,
	}), nil
}

func (i *Implementation) UpdateDuplicatePlanCost(
	ctx context.Context,
	req *connect.Request[pb.UpdateDuplicatePlanCostRequest],
) (*connect.Response[pb.UpdateDuplicatePlanCostResponse], error) {
	const op = "risk_indicators.Implementation.UpdateDuplicatePlanCost"

	if err := handlers.EnsureNotViewer(ctx, "Роль 'viewer' разрешает только чтение"); err != nil {
		return nil, err
	}
	if err := i.svc.UpdateDuplicatePlanCost(ctx, updateRequest(req.Msg.GetId(), int32(req.Msg.GetStatus()), req.Msg.Reason, req.Msg.AssignedTo)); err != nil {
		return nil, updateError(op, err)
	}
	return connect.NewResponse(&pb.UpdateDuplicatePlanCostResponse{}), nil
}

func (i *Implementation) ListUnitQuantityAnomalies(
	ctx context.Context,
	req *connect.Request[pb.ListUnitQuantityAnomaliesRequest],
) (*connect.Response[pb.ListUnitQuantityAnomaliesResponse], error) {
	const op = "risk_indicators.Implementation.ListUnitQuantityAnomalies"

	filter, err := buildListFilter(
		ctx,
		req.Msg.GetPagination(),
		req.Msg.GetSearchText(),
		req.Msg.GetYear(),
		req.Msg.GetStatus(),
	)
	if err != nil {
		return nil, err
	}
	items, total, lastUpdated, err := i.svc.ListUnitQuantityAnomalies(ctx, filter)
	if err != nil {
		return nil, listError(op, err)
	}

	return connect.NewResponse(&pb.ListUnitQuantityAnomaliesResponse{
		UnitQuantityAnomalies: items,
		Page:                  pageDescriptor(total, filter),
		LastUpdated:           lastUpdated,
	}), nil
}

func (i *Implementation) ListUnitQuantityAnomalyYears(
	ctx context.Context,
	_ *connect.Request[pb.ListUnitQuantityAnomalyYearsRequest],
) (*connect.Response[pb.ListUnitQuantityAnomalyYearsResponse], error) {
	const op = "risk_indicators.Implementation.ListUnitQuantityAnomalyYears"

	years, err := i.svc.ListUnitQuantityAnomalyYears(ctx)
	if err != nil {
		return nil, listError(op, err)
	}
	if years == nil {
		years = []int32{}
	}
	return connect.NewResponse(&pb.ListUnitQuantityAnomalyYearsResponse{Years: years}), nil
}

func (i *Implementation) ProcessUnitQuantityAnomalies(
	ctx context.Context,
	_ *connect.Request[pb.ProcessUnitQuantityAnomaliesRequest],
) (*connect.Response[pb.ProcessUnitQuantityAnomaliesResponse], error) {
	const op = "risk_indicators.Implementation.ProcessUnitQuantityAnomalies"

	count, lastUpdated, err := i.svc.ProcessUnitQuantityAnomalies(ctx)
	if err != nil {
		return nil, processError(op, err)
	}
	return connect.NewResponse(&pb.ProcessUnitQuantityAnomaliesResponse{
		ProcessedCount: count,
		LastUpdated:    lastUpdated,
	}), nil
}

func (i *Implementation) UpdateUnitQuantityAnomaly(
	ctx context.Context,
	req *connect.Request[pb.UpdateUnitQuantityAnomalyRequest],
) (*connect.Response[pb.UpdateUnitQuantityAnomalyResponse], error) {
	const op = "risk_indicators.Implementation.UpdateUnitQuantityAnomaly"

	if err := handlers.EnsureNotViewer(ctx, "Роль 'viewer' разрешает только чтение"); err != nil {
		return nil, err
	}
	if err := i.svc.UpdateUnitQuantityAnomaly(ctx, updateRequest(req.Msg.GetId(), int32(req.Msg.GetStatus()), req.Msg.Reason, req.Msg.AssignedTo)); err != nil {
		return nil, updateError(op, err)
	}
	return connect.NewResponse(&pb.UpdateUnitQuantityAnomalyResponse{}), nil
}

func (i *Implementation) ListPrePaymentSumMultipliers(
	ctx context.Context,
	req *connect.Request[pb.ListPrePaymentSumMultipliersRequest],
) (*connect.Response[pb.ListPrePaymentSumMultipliersResponse], error) {
	const op = "risk_indicators.Implementation.ListPrePaymentSumMultipliers"

	filter, err := buildListFilter(
		ctx,
		req.Msg.GetPagination(),
		req.Msg.GetSearchText(),
		req.Msg.GetYear(),
		req.Msg.GetStatus(),
	)
	if err != nil {
		return nil, err
	}
	items, total, lastUpdated, err := i.svc.ListPrePaymentSumMultipliers(ctx, filter)
	if err != nil {
		return nil, listError(op, err)
	}

	return connect.NewResponse(&pb.ListPrePaymentSumMultipliersResponse{
		PrePaymentSumMultipliers: items,
		Page:                     pageDescriptor(total, filter),
		LastUpdated:              lastUpdated,
	}), nil
}

func (i *Implementation) ListPrePaymentSumMultiplierYears(
	ctx context.Context,
	_ *connect.Request[pb.ListPrePaymentSumMultiplierYearsRequest],
) (*connect.Response[pb.ListPrePaymentSumMultiplierYearsResponse], error) {
	const op = "risk_indicators.Implementation.ListPrePaymentSumMultiplierYears"

	years, err := i.svc.ListPrePaymentSumMultiplierYears(ctx)
	if err != nil {
		return nil, listError(op, err)
	}
	if years == nil {
		years = []int32{}
	}
	return connect.NewResponse(&pb.ListPrePaymentSumMultiplierYearsResponse{Years: years}), nil
}

func (i *Implementation) ProcessPrePaymentSumMultipliers(
	ctx context.Context,
	_ *connect.Request[pb.ProcessPrePaymentSumMultipliersRequest],
) (*connect.Response[pb.ProcessPrePaymentSumMultipliersResponse], error) {
	const op = "risk_indicators.Implementation.ProcessPrePaymentSumMultipliers"

	count, lastUpdated, err := i.svc.ProcessPrePaymentSumMultipliers(ctx)
	if err != nil {
		return nil, processError(op, err)
	}
	return connect.NewResponse(&pb.ProcessPrePaymentSumMultipliersResponse{
		ProcessedCount: count,
		LastUpdated:    lastUpdated,
	}), nil
}

func (i *Implementation) UpdatePrePaymentSumMultiplier(
	ctx context.Context,
	req *connect.Request[pb.UpdatePrePaymentSumMultiplierRequest],
) (*connect.Response[pb.UpdatePrePaymentSumMultiplierResponse], error) {
	const op = "risk_indicators.Implementation.UpdatePrePaymentSumMultiplier"

	if err := handlers.EnsureNotViewer(ctx, "Роль 'viewer' разрешает только чтение"); err != nil {
		return nil, err
	}
	if err := i.svc.UpdatePrePaymentSumMultiplier(ctx, updateRequest(req.Msg.GetId(), int32(req.Msg.GetStatus()), req.Msg.Reason, req.Msg.AssignedTo)); err != nil {
		return nil, updateError(op, err)
	}
	return connect.NewResponse(&pb.UpdatePrePaymentSumMultiplierResponse{}), nil
}

func buildListFilter(
	ctx context.Context,
	pagination *pbshared.PaginationRequest,
	searchText *pbshared.SortOptions,
	year int32,
	status pbshared.IndicatorStatus,
) (service.ListFilter, error) {
	ctxInfo, err := handlers.GetContextInfoSafely(ctx, "risk_indicators.buildListFilter")
	if err != nil {
		return service.ListFilter{}, err
	}

	page := int32(1)
	limit := int32(20)
	if pagination != nil {
		if pagination.GetPage() > 0 {
			page = pagination.GetPage()
		}
		if pagination.GetLimit() > 0 {
			limit = pagination.GetLimit()
		}
	}

	filter := service.ListFilter{
		Page:      page,
		Limit:     limit,
		Year:      year,
		Status:    int32(status),
		RegionIDs: ctxInfo.Regions.ToInt32s(),
	}
	if searchText != nil {
		filter.CustomerSearch = searchText.GetCustomer()
		filter.SupplierSearch = searchText.GetSupplier()
		filter.IDSearch = searchText.GetId()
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

func updateRequest(
	id int64,
	status int32,
	reason *string,
	assignedTo *string,
) service.UpdateRequest {
	return service.UpdateRequest{
		ID:         id,
		Status:     status,
		Reason:     reason,
		AssignedTo: assignedTo,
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

func processError(operation string, err error) error {
	return human_error.GetHumanErrorOrWrap(
		operation,
		err,
		"Не удалось обработать индикаторы риска",
		human_error.Internal,
	)
}

func updateError(operation string, err error) error {
	return human_error.GetHumanErrorOrWrap(
		operation,
		err,
		"Не удалось обновить индикатор риска",
		human_error.Internal,
	)
}
