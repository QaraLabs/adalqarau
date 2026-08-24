package riskindicators

import (
	"context"

	"connectrpc.com/connect"

	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	"github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1/indicatorsv1connect"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	riskindicatorssvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/risk_indicators"
)

type SeasonalYearEndSpikeImplementation struct{ *Implementation }
type DuplicatePlanCostsImplementation struct{ *Implementation }
type UnitQuantityAnomaliesImplementation struct{ *Implementation }
type DirectAwardConcentrationImplementation struct{ *Implementation }
type RepeatedNeedImplementation struct{ *Implementation }
type MultiSupplierFragmentationImplementation struct{ *Implementation }
type PaymentWithoutActImplementation struct{ *Implementation }
type SharedSupplierContactsImplementation struct{ *Implementation }
type AnomalousPrepaymentImplementation struct{ *Implementation }

var (
	_ indicatorsv1connect.SeasonalYearEndSpikeServiceHandler       = (*SeasonalYearEndSpikeImplementation)(nil)
	_ indicatorsv1connect.DuplicatePlanCostsServiceHandler         = (*DuplicatePlanCostsImplementation)(nil)
	_ indicatorsv1connect.UnitQuantityAnomaliesServiceHandler      = (*UnitQuantityAnomaliesImplementation)(nil)
	_ indicatorsv1connect.DirectAwardConcentrationServiceHandler   = (*DirectAwardConcentrationImplementation)(nil)
	_ indicatorsv1connect.RepeatedNeedServiceHandler               = (*RepeatedNeedImplementation)(nil)
	_ indicatorsv1connect.MultiSupplierFragmentationServiceHandler = (*MultiSupplierFragmentationImplementation)(nil)
	_ indicatorsv1connect.PaymentWithoutActServiceHandler          = (*PaymentWithoutActImplementation)(nil)
	_ indicatorsv1connect.SharedSupplierContactsServiceHandler     = (*SharedSupplierContactsImplementation)(nil)
	_ indicatorsv1connect.AnomalousPrepaymentServiceHandler        = (*AnomalousPrepaymentImplementation)(nil)
)

func NewSeasonalYearEndSpikeServiceServer(svc *riskindicatorssvc.Service) *SeasonalYearEndSpikeImplementation {
	return &SeasonalYearEndSpikeImplementation{Implementation: &Implementation{svc: svc}}
}

func NewDuplicatePlanCostsServiceServer(svc *riskindicatorssvc.Service) *DuplicatePlanCostsImplementation {
	return &DuplicatePlanCostsImplementation{Implementation: &Implementation{svc: svc}}
}

func NewUnitQuantityAnomaliesServiceServer(svc *riskindicatorssvc.Service) *UnitQuantityAnomaliesImplementation {
	return &UnitQuantityAnomaliesImplementation{Implementation: &Implementation{svc: svc}}
}

func NewDirectAwardConcentrationServiceServer(svc *riskindicatorssvc.Service) *DirectAwardConcentrationImplementation {
	return &DirectAwardConcentrationImplementation{Implementation: &Implementation{svc: svc}}
}

func NewRepeatedNeedServiceServer(svc *riskindicatorssvc.Service) *RepeatedNeedImplementation {
	return &RepeatedNeedImplementation{Implementation: &Implementation{svc: svc}}
}

func NewMultiSupplierFragmentationServiceServer(svc *riskindicatorssvc.Service) *MultiSupplierFragmentationImplementation {
	return &MultiSupplierFragmentationImplementation{Implementation: &Implementation{svc: svc}}
}

func NewPaymentWithoutActServiceServer(svc *riskindicatorssvc.Service) *PaymentWithoutActImplementation {
	return &PaymentWithoutActImplementation{Implementation: &Implementation{svc: svc}}
}

func NewSharedSupplierContactsServiceServer(svc *riskindicatorssvc.Service) *SharedSupplierContactsImplementation {
	return &SharedSupplierContactsImplementation{Implementation: &Implementation{svc: svc}}
}

func NewAnomalousPrepaymentServiceServer(svc *riskindicatorssvc.Service) *AnomalousPrepaymentImplementation {
	return &AnomalousPrepaymentImplementation{Implementation: &Implementation{svc: svc}}
}

func (i *SeasonalYearEndSpikeImplementation) GetFilterOptions(ctx context.Context, _ *connect.Request[pb.SeasonalYearEndSpikeServiceGetFilterOptionsRequest]) (*connect.Response[pb.SeasonalYearEndSpikeServiceGetFilterOptionsResponse], error) {
	options, err := i.getFilterOptions(ctx, pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE)
	return connect.NewResponse(&pb.SeasonalYearEndSpikeServiceGetFilterOptionsResponse{Options: options}), err
}

func (i *DuplicatePlanCostsImplementation) GetFilterOptions(ctx context.Context, _ *connect.Request[pb.DuplicatePlanCostsServiceGetFilterOptionsRequest]) (*connect.Response[pb.DuplicatePlanCostsServiceGetFilterOptionsResponse], error) {
	options, err := i.getFilterOptions(ctx, pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS)
	return connect.NewResponse(&pb.DuplicatePlanCostsServiceGetFilterOptionsResponse{Options: options}), err
}

func (i *UnitQuantityAnomaliesImplementation) GetFilterOptions(ctx context.Context, _ *connect.Request[pb.UnitQuantityAnomaliesServiceGetFilterOptionsRequest]) (*connect.Response[pb.UnitQuantityAnomaliesServiceGetFilterOptionsResponse], error) {
	options, err := i.getFilterOptions(ctx, pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES)
	return connect.NewResponse(&pb.UnitQuantityAnomaliesServiceGetFilterOptionsResponse{Options: options}), err
}

func (i *DirectAwardConcentrationImplementation) GetFilterOptions(ctx context.Context, _ *connect.Request[pb.DirectAwardConcentrationServiceGetFilterOptionsRequest]) (*connect.Response[pb.DirectAwardConcentrationServiceGetFilterOptionsResponse], error) {
	options, err := i.getFilterOptions(ctx, pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION)
	return connect.NewResponse(&pb.DirectAwardConcentrationServiceGetFilterOptionsResponse{Options: options}), err
}

func (i *RepeatedNeedImplementation) GetFilterOptions(ctx context.Context, _ *connect.Request[pb.RepeatedNeedServiceGetFilterOptionsRequest]) (*connect.Response[pb.RepeatedNeedServiceGetFilterOptionsResponse], error) {
	options, err := i.getFilterOptions(ctx, pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED)
	return connect.NewResponse(&pb.RepeatedNeedServiceGetFilterOptionsResponse{Options: options}), err
}

func (i *MultiSupplierFragmentationImplementation) GetFilterOptions(ctx context.Context, _ *connect.Request[pb.MultiSupplierFragmentationServiceGetFilterOptionsRequest]) (*connect.Response[pb.MultiSupplierFragmentationServiceGetFilterOptionsResponse], error) {
	options, err := i.getFilterOptions(ctx, pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION)
	return connect.NewResponse(&pb.MultiSupplierFragmentationServiceGetFilterOptionsResponse{Options: options}), err
}

func (i *PaymentWithoutActImplementation) GetFilterOptions(ctx context.Context, _ *connect.Request[pb.PaymentWithoutActServiceGetFilterOptionsRequest]) (*connect.Response[pb.PaymentWithoutActServiceGetFilterOptionsResponse], error) {
	options, err := i.getFilterOptions(ctx, pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT)
	return connect.NewResponse(&pb.PaymentWithoutActServiceGetFilterOptionsResponse{Options: options}), err
}

func (i *SharedSupplierContactsImplementation) GetFilterOptions(ctx context.Context, _ *connect.Request[pb.SharedSupplierContactsServiceGetFilterOptionsRequest]) (*connect.Response[pb.SharedSupplierContactsServiceGetFilterOptionsResponse], error) {
	options, err := i.getFilterOptions(ctx, pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS)
	return connect.NewResponse(&pb.SharedSupplierContactsServiceGetFilterOptionsResponse{Options: options}), err
}

func (i *AnomalousPrepaymentImplementation) GetFilterOptions(ctx context.Context, _ *connect.Request[pb.AnomalousPrepaymentServiceGetFilterOptionsRequest]) (*connect.Response[pb.AnomalousPrepaymentServiceGetFilterOptionsResponse], error) {
	options, err := i.getFilterOptions(ctx, pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT)
	return connect.NewResponse(&pb.AnomalousPrepaymentServiceGetFilterOptionsResponse{Options: options}), err
}

func roadmapRequest(pagination *pbshared.PaginationRequest, filters *pbshared.CommonFilters, sortField string, sortOrder pbshared.SortOrder, truCode string) *pbshared.RoadmapSignalsRequest {
	return &pbshared.RoadmapSignalsRequest{Pagination: pagination, CommonFilters: filters, SortField: sortField, SortOrder: sortOrder, TruCode: truCode}
}

func (i *DirectAwardConcentrationImplementation) ListDirectAwardConcentrations(ctx context.Context, req *connect.Request[pb.ListDirectAwardConcentrationsRequest]) (*connect.Response[pb.ListDirectAwardConcentrationsResponse], error) {
	result, err := i.listRoadmapSignals(ctx, roadmapRequest(req.Msg.GetPagination(), req.Msg.GetCommonFilters(), req.Msg.GetSortField(), req.Msg.GetSortOrder(), req.Msg.GetTruCode()), riskindicatorssvc.IndicatorDirectAwardConcentration)
	return connect.NewResponse(&pb.ListDirectAwardConcentrationsResponse{Signals: result.GetSignals(), Page: result.GetPage()}), err
}

func (i *RepeatedNeedImplementation) ListRepeatedNeeds(ctx context.Context, req *connect.Request[pb.ListRepeatedNeedsRequest]) (*connect.Response[pb.ListRepeatedNeedsResponse], error) {
	result, err := i.listRoadmapSignals(ctx, roadmapRequest(req.Msg.GetPagination(), req.Msg.GetCommonFilters(), req.Msg.GetSortField(), req.Msg.GetSortOrder(), req.Msg.GetTruCode()), riskindicatorssvc.IndicatorRepeatedNeed)
	return connect.NewResponse(&pb.ListRepeatedNeedsResponse{Signals: result.GetSignals(), Page: result.GetPage()}), err
}

func (i *MultiSupplierFragmentationImplementation) ListMultiSupplierFragmentations(ctx context.Context, req *connect.Request[pb.ListMultiSupplierFragmentationsRequest]) (*connect.Response[pb.ListMultiSupplierFragmentationsResponse], error) {
	result, err := i.listRoadmapSignals(ctx, roadmapRequest(req.Msg.GetPagination(), req.Msg.GetCommonFilters(), req.Msg.GetSortField(), req.Msg.GetSortOrder(), req.Msg.GetTruCode()), riskindicatorssvc.IndicatorMultiSupplierFragmentation)
	return connect.NewResponse(&pb.ListMultiSupplierFragmentationsResponse{Signals: result.GetSignals(), Page: result.GetPage()}), err
}

func (i *PaymentWithoutActImplementation) ListPaymentsWithoutAct(ctx context.Context, req *connect.Request[pb.ListPaymentsWithoutActRequest]) (*connect.Response[pb.ListPaymentsWithoutActResponse], error) {
	result, err := i.listRoadmapSignals(ctx, roadmapRequest(req.Msg.GetPagination(), req.Msg.GetCommonFilters(), req.Msg.GetSortField(), req.Msg.GetSortOrder(), req.Msg.GetTruCode()), riskindicatorssvc.IndicatorPaymentWithoutAct)
	return connect.NewResponse(&pb.ListPaymentsWithoutActResponse{Signals: result.GetSignals(), Page: result.GetPage()}), err
}

func (i *SharedSupplierContactsImplementation) ListSharedSupplierContacts(ctx context.Context, req *connect.Request[pb.ListSharedSupplierContactsRequest]) (*connect.Response[pb.ListSharedSupplierContactsResponse], error) {
	result, err := i.listRoadmapSignals(ctx, roadmapRequest(req.Msg.GetPagination(), req.Msg.GetCommonFilters(), req.Msg.GetSortField(), req.Msg.GetSortOrder(), req.Msg.GetTruCode()), riskindicatorssvc.IndicatorSharedSupplierContacts)
	return connect.NewResponse(&pb.ListSharedSupplierContactsResponse{Signals: result.GetSignals(), Page: result.GetPage()}), err
}

func (i *AnomalousPrepaymentImplementation) ListAnomalousPrepayments(ctx context.Context, req *connect.Request[pb.ListAnomalousPrepaymentsRequest]) (*connect.Response[pb.ListAnomalousPrepaymentsResponse], error) {
	result, err := i.listRoadmapSignals(ctx, roadmapRequest(req.Msg.GetPagination(), req.Msg.GetCommonFilters(), req.Msg.GetSortField(), req.Msg.GetSortOrder(), req.Msg.GetTruCode()), riskindicatorssvc.IndicatorAnomalousPrepayment)
	return connect.NewResponse(&pb.ListAnomalousPrepaymentsResponse{Signals: result.GetSignals(), Page: result.GetPage()}), err
}
