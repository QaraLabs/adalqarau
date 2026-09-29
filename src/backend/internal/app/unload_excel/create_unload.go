package unloadexcel

import (
	"context"
	"errors"
	"unicode/utf8"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	shared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/filters"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/handlers"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const exportMaxLimit int32 = 4000

func (impl *Implementation) CreateUnload(
	ctx context.Context,
	req *connect.Request[pb.CreateUnloadRequest],
) (*connect.Response[pb.CreateUnloadResponse], error) {
	const op = "unload_excel.Implementation.CreateUnload"

	contextInfo, err := validateCreateUnloadRequest(ctx, req.Msg)
	if err != nil {
		return nil, err
	}

	filter, err := buildCreateUnloadFilter(ctx, req.Msg, contextInfo.Regions)
	if err != nil {
		return nil, err
	}

	unload := export.Unload{
		Status:      export.UnloadStatusCreated,
		Author:      req.Msg.GetAuthor(),
		Request:     filter,
		Indicator:   export.Indicator(req.Msg.GetIndicator()),
		OwnerUserID: contextInfo.UserID,
	}

	unloadID, err := impl.svc.CreateUnload(ctx, unload)
	if err != nil {
		logger.Error(ctx, "Failed to create unload", logger.WithError(err))
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось создать выгрузку. Попробуйте позже.",
			human_error.Internal,
		)
	}

	return connect.NewResponse(&pb.CreateUnloadResponse{UnloadId: unloadID}), nil
}

func validateCreateUnloadRequest(
	ctx context.Context,
	req *pb.CreateUnloadRequest,
) (*context_info.ContextInfo, error) {
	if authorLength := utf8.RuneCountInString(req.GetAuthor()); authorLength < 3 || authorLength > 50 {
		return nil, human_error.BadRequest(
			errors.New("author must contain between 3 and 50 characters"),
			"Ошибка валидации данных выгрузки",
		)
	}

	if unloadSortIndicator(req.GetIndicator()) == shared.SortIndicator_SORT_INDICATOR_UNSPECIFIED {
		return nil, human_error.BadRequest(nil, "недопустимый индикатор")
	}
	if req.GetRequest() == nil {
		return nil, human_error.BadRequest(nil, "Не указаны параметры выгрузки")
	}
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		logger.Error(ctx, "Failed to get context info", logger.WithError(err))
		return nil, human_error.Internal(err, "Не удалось получить информацию о пользователе")
	}
	if req.GetAuthor() != contextInfo.Username {
		logger.Error(ctx, "Author does not match the context info")
		return nil, human_error.AccessDenied(
			nil,
			"Недостаточно прав для создания выгрузки",
		)
	}
	return contextInfo, nil
}

func buildCreateUnloadFilter(
	ctx context.Context,
	req *pb.CreateUnloadRequest,
	regions region.Regions,
) (export.GetIndicatorFilter, error) {
	sort, err := sortCriteriaFromProto(req.GetRequest().GetSort())
	if err != nil {
		logger.Error(ctx, "Failed to extract sort criteria", logger.WithError(err))
		return export.GetIndicatorFilter{}, human_error.BadRequest(err, "Неверные параметры сортировки")
	}
	var sortCriteria []export.SortCriteria
	if sort != nil {
		sortCriteria = []export.SortCriteria{*sort}
	}

	searchText := export.SortOption{}
	commonFilters := req.GetRequest().GetCommonFilters()
	if commonFilters.GetSearch() != nil {
		searchText = export.SortOption{
			Customer:    commonFilters.GetSearch().GetCustomer(),
			CustomerBIN: commonFilters.GetSearch().GetCustomerBin(),
			Supplier:    commonFilters.GetSearch().GetSupplier(),
			SupplierBIN: commonFilters.GetSearch().GetSupplierBin(),
			ID:          commonFilters.GetSearch().GetId(),
			ContractID:  commonFilters.GetSearch().GetContractId(),
			TenderID:    commonFilters.GetSearch().GetTenderId(),
		}
	}
	requestedRegions := make([]int32, 0, len(commonFilters.GetRegions()))
	for _, requestedRegion := range commonFilters.GetRegions() {
		requestedRegions = append(requestedRegions, int32(requestedRegion))
	}
	resolvedRegionIDs, err := regions.ResolveRequestedInt32s(requestedRegions)
	if err != nil {
		return export.GetIndicatorFilter{}, human_error.AccessDenied(err, "Нет доступа к запрошенным регионам")
	}
	resolvedRegions := make(region.Regions, 0, len(resolvedRegionIDs))
	for _, regionID := range resolvedRegionIDs {
		resolvedRegions = append(resolvedRegions, region.FromInt32(int32(regionID)))
	}
	pagination := req.GetRequest().GetPagination()
	var year int32
	if len(commonFilters.GetYears()) > 0 {
		year = commonFilters.GetYears()[0]
	}
	tradeMethod := ""
	if len(commonFilters.GetTradeMethods()) > 0 {
		tradeMethod = commonFilters.GetTradeMethods()[0]
	}

	filter, err := filters.RepackGetIndicatorFilter(
		ctx,
		pagination.GetPage(),
		pagination.GetLimit(),
		sortCriteria,
		searchText,
		resolvedRegions,
		year,
		unloadSortIndicator(req.GetIndicator()),
		tradeMethod,
		0,
	)
	if err != nil {
		logger.Error(ctx, "Failed to repack request into filter", logger.WithError(err))
		return export.GetIndicatorFilter{}, human_error.BadRequest(err, "Неверные параметры запроса")
	}

	requestedLimit := pagination.GetLimit()
	if requestedLimit > filters.MaxLimit && requestedLimit <= exportMaxLimit {
		offset, offsetErr := filters.CalculateOffset(filter.Page, requestedLimit)
		if offsetErr != nil {
			return export.GetIndicatorFilter{}, human_error.BadRequest(
				offsetErr,
				"Некорректные параметры пагинации",
			)
		}
		filter.Limit = requestedLimit
		filter.Offset = offset
	}
	filter.ExactID = req.GetRequest().ExactId
	filter.TruCode = req.GetRequest().GetTruCode()
	filter.Years = append([]int32(nil), commonFilters.GetYears()...)
	filter.Months = append([]int32(nil), commonFilters.GetMonths()...)
	filter.TradeMethods = append([]string(nil), commonFilters.GetTradeMethods()...)
	filter.ParticipantCount = req.GetRequest().GetParticipantCount()
	filter.FilterBINs = append([]string(nil), req.GetRequest().GetParticipantBins()...)
	filter.MinimumJointTenderCount = req.GetRequest().GetMinimumJointTenderCount()
	filter.DeviationType = int32(req.GetRequest().GetDeviationType())
	filter.MinDeviation = req.GetRequest().MinDeviation
	filter.MaxDeviation = req.GetRequest().MaxDeviation
	filter.MinRiskScore = req.GetRequest().MinRiskScore
	filter.MaxRiskScore = req.GetRequest().MaxRiskScore
	filter.Sort = sort
	fromDate, toDate, err := handlers.ParseInclusiveCalendarDateRange(
		req.GetRequest().GetSuspiciousUpdatedFrom(),
		req.GetRequest().GetSuspiciousUpdatedThrough(),
	)
	if err != nil {
		return export.GetIndicatorFilter{}, human_error.BadRequest(err, "Некорректный диапазон дат обновления")
	}
	filter.SuspiciousFromDate = fromDate
	filter.SuspiciousToDate = toDate
	filter.SuspiciousStatusIDs = append([]int64(nil), req.GetRequest().GetSuspiciousContractStatusIds()...)
	return filter, nil
}

func unloadSortIndicator(indicator pb.Indicator) shared.SortIndicator {
	switch indicator {
	case pb.Indicator_INDICATOR_CONTRACT_SUM_INCREASE:
		return shared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE
	case pb.Indicator_INDICATOR_PARTNERSHIP_INTENSITY:
		return shared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY
	case pb.Indicator_INDICATOR_ACCELERATED_PAYMENTS:
		return shared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS
	case pb.Indicator_INDICATOR_SUPER_DUMPING:
		return shared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING
	case pb.Indicator_INDICATOR_MINIMAL_DUMPING:
		return shared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING
	case pb.Indicator_INDICATOR_JOINT_BIDDERS:
		return shared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS
	case pb.Indicator_INDICATOR_ANOMALOUS_PRICES:
		return shared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES
	case pb.Indicator_INDICATOR_CONTRACT_FRAGMENTATION:
		return shared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION
	case pb.Indicator_INDICATOR_SUSPICIOUS_CONTRACTS:
		return shared.SortIndicator_SORT_INDICATOR_SUSPICIOUS_CONTRACTS
	case pb.Indicator_INDICATOR_SEASONAL_YEAR_END_SPIKE:
		return shared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE
	case pb.Indicator_INDICATOR_DUPLICATE_PLAN_COSTS:
		return shared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS
	case pb.Indicator_INDICATOR_UNIT_QUANTITY_ANOMALIES:
		return shared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES
	case pb.Indicator_INDICATOR_DIRECT_AWARD_CONCENTRATION:
		return shared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION
	case pb.Indicator_INDICATOR_REPEATED_NEED:
		return shared.SortIndicator_SORT_INDICATOR_REPEATED_NEED
	case pb.Indicator_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION:
		return shared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION
	case pb.Indicator_INDICATOR_PAYMENT_WITHOUT_ACT:
		return shared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT
	case pb.Indicator_INDICATOR_SHARED_SUPPLIER_CONTACTS:
		return shared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS
	case pb.Indicator_INDICATOR_ANOMALOUS_PREPAYMENT:
		return shared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT
	case pb.Indicator_INDICATOR_ALL:
		return shared.SortIndicator_SORT_INDICATOR_ALL
	default:
		return shared.SortIndicator_SORT_INDICATOR_UNSPECIFIED
	}
}
