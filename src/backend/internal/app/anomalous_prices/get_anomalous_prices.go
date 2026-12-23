package anomalousprices

import (
	"context"
	"math"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	"connectrpc.com/connect"
	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/protomapping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	anomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
)

// comparedToSource fills a released field that once also named the reference
// price of the ENS-TRU registry. The group of comparable purchases is the only
// basis now.
const comparedToSource = "goszakup"

func (impl *Implementation) GetAnomalousPrices(
	ctx context.Context,
	req *connect.Request[pb.GetAnomalousPricesRequest],
) (*connect.Response[pb.GetAnomalousPricesResponse], error) {
	ctxInfo, err := request.GetContextInfoSafely(ctx)
	if err != nil {
		return nil, err
	}

	params, err := buildParams(req.Msg)
	if err != nil {
		return nil, apperror.BadRequest(err, apperror.ReasonInvalidPagination)
	}
	if params.Year != nil {
		resolvedYear, resolveErr := request.ResolveHistoricalYear(ctx, int32(*params.Year))
		if resolveErr != nil {
			return nil, resolveErr
		}
		resolvedYearInt := int(resolvedYear)
		params.Year = &resolvedYearInt
	}

	requestedRegions := make([]int32, 0, len(req.Msg.GetCommonFilters().GetRegions()))
	for _, requestedRegion := range req.Msg.GetCommonFilters().GetRegions() {
		requestedRegions = append(requestedRegions, int32(requestedRegion))
	}
	params.Regions, err = ctxInfo.Regions.ResolveRequestedInt32s(requestedRegions)
	if err != nil {
		return nil, apperror.Wrap(err, apperror.ReasonRegionsAccessDenied, apperror.AccessDenied)
	}

	results, total, err := impl.svc.GetAnomalousPrices(ctx, params)
	if err != nil {
		return nil, apperror.Wrap(err, apperror.ReasonAnomalousPricesFailed, apperror.Internal)
	}

	pbResults := make([]*pb.AnomalousPrice, 0, len(results))
	for _, r := range results {
		pbResults = append(pbResults, toProto(r))
	}

	return connect.NewResponse(&pb.GetAnomalousPricesResponse{
		AnomalousPrices: pbResults,
		Page:            protomapping.PageDescriptor(int32(params.Page), int32(params.Limit), total),
		LastUpdated:     request.ResolveLastUpdated(ctx, impl.logger, impl.svc.GetLastUpdatedAt),
	}), nil
}

func buildParams(req *pb.GetAnomalousPricesRequest) (anomalousprices.GetParams, error) {
	normalized, err := export.NormalizePagination(
		req.GetPagination().GetPage(),
		req.GetPagination().GetLimit(),
	)
	if err != nil {
		return anomalousprices.GetParams{}, err
	}
	params := anomalousprices.GetParams{
		Page: int(normalized.Page), Limit: int(normalized.Limit),
		MinDeviation: req.MinDeviation, MaxDeviation: req.MaxDeviation,
	}

	commonFilters := req.GetCommonFilters()
	params.Years = append([]int32(nil), commonFilters.GetYears()...)
	params.Months = append([]int32(nil), commonFilters.GetMonths()...)
	params.TradeMethods = append([]string(nil), commonFilters.GetTradeMethods()...)
	if len(commonFilters.GetYears()) > 0 {
		year := int(commonFilters.GetYears()[0])
		params.Year = &year
	}

	if req.GetDeviationType() != pb.DeviationType_DEVIATION_TYPE_UNSPECIFIED {
		deviationType := int(req.GetDeviationType())
		params.DeviationType = &deviationType
	}

	applySearchParams(&params, commonFilters.GetSearch())
	if req.GetSort() != nil {
		applySortParams(&params, []*pbshared.SortCriteria{req.GetSort()})
	}

	if truCode := req.GetTruCode(); truCode != "" {
		params.TruCode = &truCode
	}

	return params, nil
}

func (impl *Implementation) GetFilterOptions(
	ctx context.Context,
	_ *connect.Request[pb.AnomalousPricesServiceGetFilterOptionsRequest],
) (*connect.Response[pb.AnomalousPricesServiceGetFilterOptionsResponse], error) {
	years, err := request.HandleYearsRequestOrEmpty(ctx, impl.svc.GetAvailableYears)
	if err != nil {
		return nil, err
	}
	options, err := request.BuildFilterOptions(ctx, years, []string{})
	if err != nil {
		return nil, err
	}

	return connect.NewResponse(&pb.AnomalousPricesServiceGetFilterOptionsResponse{Options: options}), nil
}

func (impl *Implementation) GetAnomalousPriceComparison(
	ctx context.Context,
	req *connect.Request[pb.GetAnomalousPriceComparisonRequest],
) (*connect.Response[pb.GetAnomalousPriceComparisonResponse], error) {
	result, err := impl.svc.GetAnomalousPriceComparison(ctx, req.Msg.GetId())
	if err != nil {
		return nil, apperror.Wrap(err, apperror.ReasonAnomalousPriceComparisonFailed, apperror.Internal)
	}

	return connect.NewResponse(&pb.GetAnomalousPriceComparisonResponse{
		Actual:              priceContractToProto(result.Actual),
		Median:              priceContractPtrToProto(result.Median),
		ComparedToSource:    comparedToSource,
		MedianPrice:         result.MedianPrice,
		DeviationPercentage: result.DeviationPercentage,
		ComparedTo:          result.ComparedTo,
		LowerQuartile:       result.LowerQuartile,
		UpperQuartile:       result.UpperQuartile,
		BoundaryPrice:       result.BoundaryPrice,
		GroupSize:           result.GroupSize,
	}), nil
}

func applySearchParams(params *anomalousprices.GetParams, searchText *pbshared.SearchFilter) {
	if searchText == nil {
		return
	}
	params.CustomerSearch = searchText.GetCustomer()
	params.CustomerBIN = searchText.GetCustomerBin()
	params.SupplierSearch = searchText.GetSupplier()
	params.SupplierBIN = searchText.GetSupplierBin()
	params.IDSearch = searchText.GetId()
	params.ContractID = searchText.GetContractId()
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
		SignedVersion:    contract.SignedVersion,
	}
}

// absolute drops the sign, which the released contract of the field leaves out.
func absolute(value *float64) *float64 {
	if value == nil {
		return nil
	}
	return new(math.Abs(*value))
}

func toProto(ap anomalousprices.AnomalousPrice) *pb.AnomalousPrice {
	result := &pb.AnomalousPrice{
		Id:                          ap.ID,
		ContractId:                  ap.ContractID,
		ContractPlanId:              ap.ContractPlanID,
		RefEnstruCode:               ap.RefEnstruCode,
		RefEnstruName:               ap.RefEnstruName,
		RefUnitsCode:                ap.RefUnitsCode,
		ActualPrice:                 ap.ActualPrice,
		ComparedPrice:               ap.ComparedPrice,
		ComparedUnitCode:            lo.EmptyableToPtr(ap.ComparedUnitCode),
		ComparedToSource:            new(comparedToSource),
		ComparedTo:                  ap.ComparedTo,
		CustomerBin:                 ap.CustomerBin,
		SupplierBin:                 ap.SupplierBin,
		RegionId:                    int32(ap.RegionID),
		Year:                        int32(ap.Year),
		EnstruMedianPrice:           ap.EnstruMedianPrice,
		EnstruDeviationPercentage:   absolute(ap.EnstruDeviationPct),
		GoszakupMedianPrice:         ap.GoszakupMedianPrice,
		GoszakupDeviationPercentage: ap.GoszakupDeviationPct,
		GoszakupLowerQuartile:       ap.GoszakupLowerQuartile,
		GoszakupUpperQuartile:       ap.GoszakupUpperQuartile,
		GoszakupBoundaryPrice:       ap.GoszakupBoundaryPrice,
		GoszakupGroupSize:           ap.GoszakupGroupSize,
	}

	if ap.Customer != nil {
		result.Customer = protomapping.ToProtoCustomer(*ap.Customer)
	} else {
		result.Customer = &pbshared.Customer{
			Bin: ap.CustomerBin,
		}
	}

	if ap.Supplier != nil {
		result.Supplier = protomapping.ToProtoSupplier(*ap.Supplier)
	} else {
		result.Supplier = &pbshared.Supplier{
			Bin: ap.SupplierBin,
		}
	}

	return result
}
