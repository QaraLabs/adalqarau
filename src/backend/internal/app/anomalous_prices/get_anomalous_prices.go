package anomalous_prices

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	"github.com/DACA-Project/daca/src/backend/internal/model/company"
	"github.com/DACA-Project/daca/src/backend/internal/model/region"
	pb "github.com/DACA-Project/daca/src/backend/internal/pb/anomalous_prices/v1"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
	repoap "github.com/DACA-Project/daca/src/backend/internal/repository/anomalous_prices"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"
	"github.com/DACA-Project/daca/src/backend/internal/tools/handlers"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

const defaultLimit = 20

func (i *Implementation) GetAnomalousPrices(
	ctx context.Context,
	req *connect.Request[pb.GetAnomalousPricesRequest],
) (*connect.Response[pb.GetAnomalousPricesResponse], error) {
	const op = "GetAnomalousPrices"

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Не удалось получить информацию о контексте запроса",
			human_error.Internal,
		)
	}

	// Build params from request
	params := buildParams(req.Msg)

	// Apply region filter - validate and use user's allowed regions
	params.Regions, err = resolveRegions(req.Msg.GetRegions(), ctxInfo.Regions)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Нет доступа к запрошенным регионам",
			human_error.AccessDenied,
		)
	}

	results, total, err := i.svc.GetAnomalousPrices(ctx, params)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Не удалось получить аномальные цены",
			human_error.Internal,
		)
	}

	if len(results) == 0 && total == 0 {
		return nil, human_error.GetHumanErrorOrWrap(
			op, nil,
			"Не удалось найти 'Аномальные цены' по указанным критериям",
			human_error.NotFound,
		)
	}

	// Convert to proto
	pbResults := make([]*pb.AnomalousPrice, 0, len(results))
	for _, r := range results {
		pbResults = append(pbResults, toProto(r))
	}

	// Build page descriptor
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
		LastUpdated:     handlers.ResolveLastUpdated(ctx, i.svc.GetLastUpdatedAt, op),
	}), nil
}

func buildParams(req *pb.GetAnomalousPricesRequest) repoap.GetParams {
	params := repoap.GetParams{
		Page:  1,
		Limit: defaultLimit,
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

	// Parse search text
	if searchText := req.GetSearchText(); searchText != nil {
		switch {
		case searchText.GetCustomer() != "":
			search := searchText.GetCustomer()
			params.Search = &search
			variant := "CUSTOMER"
			params.SearchVariant = &variant
		case searchText.GetSupplier() != "":
			search := searchText.GetSupplier()
			params.Search = &search
			variant := "SUPPLIER"
			params.SearchVariant = &variant
		case searchText.GetId() != "":
			search := searchText.GetId()
			params.Search = &search
			variant := "ID"
			params.SearchVariant = &variant
		}
	}

	// Parse sort criteria
	for _, sc := range req.GetSortCriteria() {
		if sc.GetIndicator() == pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES {
			sortField := sc.GetSortField()
			params.SortField = &sortField
			order := "ASC"
			if sc.GetSortOrder() == pbshared.SortOrder_SORT_ORDER_DESC {
				order = "DESC"
			}
			params.SortOrder = &order
			break
		}
	}

	// Parse TRU code filter
	if truCode := req.GetTruCode(); truCode != "" {
		params.TruCode = &truCode
	}

	return params
}

func (i *Implementation) GetAnomalousPricesYears(
	ctx context.Context,
	_ *connect.Request[pb.GetAnomalousPricesYearsRequest],
) (*connect.Response[pb.GetAnomalousPricesYearsResponse], error) {
	const op = "GetAnomalousPricesYears"

	years, err := i.svc.GetAvailableYears(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err,
			"Не удалось получить доступные годы",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.GetAnomalousPricesYearsResponse{
		Years: years,
	}), nil
}

// resolveRegions validates requested regions against user's allowed regions.
// If no regions requested, returns user's allowed regions.
// If requested regions are not a subset of allowed regions, returns error.
func resolveRegions(requested []int32, allowed region.Regions) ([]int, error) {
	// If no regions requested, use all user's allowed regions
	if len(requested) == 0 {
		result := make([]int, len(allowed))
		for i, r := range allowed {
			result[i] = int(r.ToInt32())
		}
		return result, nil
	}

	// Validate each requested region is in user's allowed regions
	result := make([]int, 0, len(requested))
	for _, reqRegion := range requested {
		if !allowed.HasRegion(region.FromInt32(reqRegion)) {
			return nil, errors.New("region access denied")
		}
		result = append(result, int(reqRegion))
	}

	return result, nil
}

func toProto(ap repoap.AnomalousPrice) *pb.AnomalousPrice {
	result := &pb.AnomalousPrice{
		Id:             ap.ID,
		ContractId:     ap.ContractID,
		ContractPlanId: ap.ContractPlanID,
		RefEnstruCode:  ap.RefEnstruCode,
		RefEnstruName:  ap.RefEnstruName,
		RefUnitsCode:   ap.RefUnitsCode,
		ActualPrice:    ap.ActualPrice,
		CustomerBin:    ap.CustomerBin,
		SupplierBin:    ap.SupplierBin,
		RegionId:       int32(ap.RegionID),
		Year:           int32(ap.Year),
		Status:         pbshared.IndicatorStatus(ap.Status),
		Reason:         ap.Reason,
		AssignedTo:     ap.AssignedTo,
		AssignedToName: ap.AssignedToName,
	}

	// ENS-TRU median and deviation (optional)
	if ap.EnstruMedianPrice != nil {
		result.EnstruMedianPrice = ap.EnstruMedianPrice
	}
	if ap.EnstruDeviationPct != nil {
		result.EnstruDeviationPercentage = ap.EnstruDeviationPct
	}

	// Goszakup median and deviation (optional)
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
		Pid:      c.PID,
		Bin:      c.BIN,
		Name:     c.NameRu,
		FullName: c.FullNameRu,
	}
}

func supplierToProto(c *company.Company) *pbshared.Supplier {
	return &pbshared.Supplier{
		Pid:      c.PID,
		Bin:      c.BIN,
		Name:     c.NameRu,
		FullName: c.FullNameRu,
	}
}
