package anomalousprices

import (
	"context"

	"connectrpc.com/connect"
	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/anomalous_prices/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

const defaultLimit = 20
const legacyExtremeDeviationThreshold = 10000

func (impl *Implementation) GetAnomalousPrices(
	ctx context.Context,
	req *connect.Request[pb.GetAnomalousPricesRequest],
) (*connect.Response[pb.GetAnomalousPricesResponse], error) {
	const op = "anomalous_prices.Implementation.GetAnomalousPrices"

	ctxInfo, err := handlers.GetContextInfoSafely(ctx, op)
	if err != nil {
		return nil, err
	}

	params := buildParams(req.Msg)
	if params.Year != nil {
		resolvedYear, resolveErr := handlers.ResolveHistoricalYear(ctx, int32(*params.Year))
		if resolveErr != nil {
			return nil, resolveErr
		}
		resolvedYearInt := int(resolvedYear)
		params.Year = &resolvedYearInt
	}

	params.Regions, err = ctxInfo.Regions.ResolveRequestedInt32s(req.Msg.GetRegions())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Нет доступа к запрошенным регионам",
			human_error.AccessDenied,
		)
	}

	results, total, err := impl.svc.GetAnomalousPrices(ctx, params)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Не удалось получить аномальные цены",
			human_error.Internal,
		)
	}

	pbResults := make([]*pb.AnomalousPrice, 0, len(results))
	for _, r := range results {
		pbResults = append(pbResults, toProto(r))
	}

	totalPages := (total + params.Limit - 1) / params.Limit
	page := &pbshared.PageDescriptor{
		CurrentPage:  int32(params.Page),
		TotalPages:   int32(totalPages),
		TotalCount:   int32(total),
		CurrentLimit: int32(params.Limit),
	}

	return connect.NewResponse(&pb.GetAnomalousPricesResponse{
		AnomalousPrices: pbResults,
		Page:            page,
		LastUpdated:     handlers.ResolveLastUpdated(ctx, impl.svc.GetLastUpdatedAt, op),
	}), nil
}

func buildParams(req *pb.GetAnomalousPricesRequest) anomalousprices.GetParams {
	defaultStatus := int(pbshared.IndicatorStatus_INDICATOR_STATUS_IN_REVIEW)
	params := anomalousprices.GetParams{
		Page:   1,
		Limit:  defaultLimit,
		Status: &defaultStatus,
	}
	if req.ExtremeDeviationThreshold != nil {
		threshold := req.GetExtremeDeviationThreshold()
		if threshold > 0 {
			params.ExtremeDeviationThreshold = &threshold
		}
	} else if req.GetHideExtremeDeviations() {
		threshold := float64(legacyExtremeDeviationThreshold)
		params.ExtremeDeviationThreshold = &threshold
	}

	if pagination := req.GetPagination(); pagination != nil {
		if pagination.GetPage() > 0 {
			params.Page = int(pagination.GetPage())
		}
		if pagination.GetLimit() > 0 {
			params.Limit = int(pagination.GetLimit())
		}
	}

	if req.GetYear() > 0 {
		year := int(req.GetYear())
		params.Year = &year
	}

	if req.GetStatus() != pbshared.IndicatorStatus_INDICATOR_STATUS_UNSPECIFIED {
		status := int(req.GetStatus())
		params.Status = &status
	}

	if req.GetDeviationType() != pb.DeviationType_DEVIATION_TYPE_UNSPECIFIED {
		deviationType := int(req.GetDeviationType())
		params.DeviationType = &deviationType
	}

	applySearchParams(&params, req.GetSearchText())
	applySortParams(&params, req.GetSortCriteria())

	if truCode := req.GetTruCode(); truCode != "" {
		params.TruCode = &truCode
	}

	return params
}

func (impl *Implementation) GetAnomalousPricesYears(
	ctx context.Context,
	_ *connect.Request[pb.GetAnomalousPricesYearsRequest],
) (*connect.Response[pb.GetAnomalousPricesYearsResponse], error) {
	const op = "anomalous_prices.Implementation.GetAnomalousPricesYears"

	resp, err := handlers.HandleYearsRequestOrEmpty(
		ctx,
		op,
		impl.svc.GetAvailableYears,
		func(years []int32) *pb.GetAnomalousPricesYearsResponse {
			return &pb.GetAnomalousPricesYearsResponse{Years: years}
		},
		"Нет доступных годов",
	)
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(resp), nil
}

func (impl *Implementation) GetAnomalousPriceComparison(
	ctx context.Context,
	req *connect.Request[pb.GetAnomalousPriceComparisonRequest],
) (*connect.Response[pb.GetAnomalousPriceComparisonResponse], error) {
	const op = "anomalous_prices.Implementation.GetAnomalousPriceComparison"

	result, err := impl.svc.GetAnomalousPriceComparison(ctx, req.Msg.GetId())
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Не удалось получить сравнение аномальной цены",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.GetAnomalousPriceComparisonResponse{
		Actual:              priceContractToProto(result.Actual),
		Median:              priceContractPtrToProto(result.Median),
		ComparedToSource:    result.ComparedToSource,
		MedianPrice:         result.MedianPrice,
		DeviationPercentage: result.DeviationPercentage,
		ComparedTo:          result.ComparedTo,
	}), nil
}

func applySearchParams(params *anomalousprices.GetParams, searchText *pbshared.SortOptions) {
	if searchText == nil {
		return
	}

	switch {
	case searchText.GetCustomer() != "":
		setSearchParams(params, searchText.GetCustomer(), "CUSTOMER")
	case searchText.GetSupplier() != "":
		setSearchParams(params, searchText.GetSupplier(), "SUPPLIER")
	case searchText.GetId() != "":
		setSearchParams(params, searchText.GetId(), "ID")
	}
}

func setSearchParams(params *anomalousprices.GetParams, search, variant string) {
	params.Search = &search
	params.SearchVariant = &variant
}

func applySortParams(params *anomalousprices.GetParams, sortCriteria []*pbshared.SortCriteria) {
	for _, sc := range sortCriteria {
		if sc.GetIndicator() != pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES {
			continue
		}

		sortField := sc.GetSortField()
		params.SortField = &sortField

		order := "ASC"
		if sc.GetSortOrder() == pbshared.SortOrder_SORT_ORDER_DESC {
			order = "DESC"
		}
		params.SortOrder = &order
		return
	}
}

func priceContractPtrToProto(contract *anomalousprices.PriceContract) *pb.AnomalousPriceContract {
	if contract == nil {
		return nil
	}
	return priceContractToProto(*contract)
}

func priceContractToProto(contract anomalousprices.PriceContract) *pb.AnomalousPriceContract {
	return &pb.AnomalousPriceContract{
		ContractId:       contract.ContractID,
		ContractPlanId:   contract.ContractPlanID,
		CustomerBin:      contract.CustomerBin,
		SupplierBin:      contract.SupplierBin,
		RefEnstruCode:    contract.RefEnstruCode,
		RefUnitsCode:     contract.RefUnitsCode,
		RefEnstruName:    contract.RefEnstruName,
		Price:            contract.Price,
		ComparedPrice:    contract.ComparedPrice,
		ComparedTo:       contract.ComparedTo,
		ComparedUnitCode: contract.ComparedUnitCode,
		Year:             int32(contract.Year),
	}
}

func toProto(ap anomalousprices.AnomalousPrice) *pb.AnomalousPrice {
	result := &pb.AnomalousPrice{
		Id:               ap.ID,
		ContractId:       ap.ContractID,
		ContractPlanId:   ap.ContractPlanID,
		RefEnstruCode:    ap.RefEnstruCode,
		RefEnstruName:    ap.RefEnstruName,
		RefUnitsCode:     ap.RefUnitsCode,
		ActualPrice:      ap.ActualPrice,
		ComparedPrice:    ap.ComparedPrice,
		ComparedUnitCode: lo.EmptyableToPtr(ap.ComparedUnitCode),
		ComparedToSource: ap.ComparedToSource,
		ComparedTo:       ap.ComparedTo,
		CustomerBin:      ap.CustomerBin,
		SupplierBin:      ap.SupplierBin,
		RegionId:         int32(ap.RegionID),
		Year:             int32(ap.Year),
		Status:           pbshared.IndicatorStatus(ap.Status),
		Reason:           ap.Reason,
		AssignedTo:       ap.AssignedTo,
		AssignedToName:   ap.AssignedToName,
	}

	if ap.EnstruMedianPrice != nil {
		result.EnstruMedianPrice = ap.EnstruMedianPrice
	}
	if ap.EnstruDeviationPct != nil {
		result.EnstruDeviationPercentage = ap.EnstruDeviationPct
	}

	if ap.GoszakupMedianPrice != nil {
		result.GoszakupMedianPrice = ap.GoszakupMedianPrice
	}
	if ap.GoszakupDeviationPct != nil {
		result.GoszakupDeviationPercentage = ap.GoszakupDeviationPct
	}

	if ap.Customer != nil {
		result.Customer = companyToProto(ap.Customer)
	} else {
		result.Customer = &pbshared.Customer{
			Bin: ap.CustomerBin,
		}
	}

	if ap.Supplier != nil {
		result.Supplier = supplierToProto(ap.Supplier)
	} else {
		result.Supplier = &pbshared.Supplier{
			Bin: ap.SupplierBin,
		}
	}

	return result
}

func companyToProto(c *company.Company) *pbshared.Customer {
	return &pbshared.Customer{
		Pid:        c.PID,
		Bin:        c.BIN,
		Name:       c.NameRu,
		FullName:   c.FullNameRu,
		NameKk:     c.NameKk,
		FullNameKk: c.FullNameKk,
	}
}

func supplierToProto(c *company.Company) *pbshared.Supplier {
	return &pbshared.Supplier{
		Pid:        c.PID,
		Bin:        c.BIN,
		Name:       c.NameRu,
		FullName:   c.FullNameRu,
		NameKk:     c.NameKk,
		FullNameKk: c.FullNameKk,
	}
}
