package exports

import (
	"context"
	"errors"
	"log/slog"
	"unicode/utf8"

	"connectrpc.com/connect"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	shared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
)

const exportMaxLimit int32 = 4000

func (impl *Handler) CreateUnload(
	ctx context.Context,
	req *connect.Request[pb.CreateUnloadRequest],
) (*connect.Response[pb.CreateUnloadResponse], error) {
	contextInfo, err := validateCreateUnloadRequest(ctx, impl.logger, req.Msg)
	if err != nil {
		return nil, err
	}

	filter, err := buildCreateUnloadFilter(ctx, impl.logger, req.Msg, contextInfo.Regions)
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
		impl.logger.ErrorContext(ctx, "Failed to create unload", logging.WithError(err))
		return nil, apperror.Wrap(err, apperror.ReasonUnloadCreateFailed, apperror.Internal)
	}

	return connect.NewResponse(&pb.CreateUnloadResponse{UnloadId: unloadID}), nil
}

func validateCreateUnloadRequest(
	ctx context.Context,
	logger *slog.Logger,
	req *pb.CreateUnloadRequest,
) (*authctx.ContextInfo, error) {
	if authorLength := utf8.RuneCountInString(req.GetAuthor()); authorLength < 3 || authorLength > 50 {
		return nil, apperror.BadRequest(
			errors.New("author must contain between 3 and 50 characters"),
			apperror.ReasonInvalidUnloadData,
		)
	}

	if unloadSortIndicator(req.GetIndicator()) == shared.SortIndicator_SORT_INDICATOR_UNSPECIFIED {
		return nil, apperror.BadRequest(nil, apperror.ReasonInvalidIndicator)
	}
	if req.GetRequest() == nil {
		return nil, apperror.BadRequest(nil, apperror.ReasonUnloadParamsRequired)
	}
	contextInfo, err := authctx.GetContextInfo(ctx)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to get context info", logging.WithError(err))
		return nil, apperror.Internal(err, apperror.ReasonUserInformationFailed)
	}
	if req.GetAuthor() != contextInfo.Username {
		logger.ErrorContext(ctx, "Author does not match the context info")
		return nil, apperror.AccessDenied(
			nil,
			apperror.ReasonUnloadCreateDenied,
		)
	}
	return contextInfo, nil
}

func buildCreateUnloadFilter(
	ctx context.Context,
	logger *slog.Logger,
	req *pb.CreateUnloadRequest,
	regions region.Regions,
) (export.GetIndicatorFilter, error) {
	sort, err := sortCriteriaFromProto(req.GetRequest().GetSort())
	if err != nil {
		logger.ErrorContext(ctx, "Failed to extract sort criteria", logging.WithError(err))
		return export.GetIndicatorFilter{}, apperror.BadRequest(err, apperror.ReasonInvalidSort)
	}
	sortIndicator := unloadSortIndicator(req.GetIndicator())
	var sortCriteria []export.SortCriteria
	if sort != nil {
		// The sort of a one-indicator export is the sort of its list, whatever
		// indicator the client numbers it with.
		if sortIndicator != shared.SortIndicator_SORT_INDICATOR_ALL {
			sort.Indicator = export.SortIndicator(sortIndicator)
		}
		sortCriteria = []export.SortCriteria{*sort}
	}

	commonFilters := req.GetRequest().GetCommonFilters()
	requestedRegions := make([]int32, 0, len(commonFilters.GetRegions()))
	for _, requestedRegion := range commonFilters.GetRegions() {
		requestedRegions = append(requestedRegions, int32(requestedRegion))
	}
	resolvedRegionIDs, err := regions.ResolveRequestedInt32s(requestedRegions)
	if err != nil {
		return export.GetIndicatorFilter{}, apperror.AccessDenied(err, apperror.ReasonRegionsAccessDenied)
	}
	resolvedRegions := make(region.Regions, 0, len(resolvedRegionIDs))
	for _, regionID := range resolvedRegionIDs {
		resolvedRegions = append(resolvedRegions, region.FromInt32(int32(regionID)))
	}
	pagination := req.GetRequest().GetPagination()
	normalized, err := export.NormalizePagination(pagination.GetPage(), pagination.GetLimit())
	if err != nil {
		logger.ErrorContext(ctx, "Failed to normalize request pagination", logging.WithError(err))
		return export.GetIndicatorFilter{}, apperror.BadRequest(err, apperror.ReasonInvalidRequest)
	}
	sortQueries, err := request.IndicatorSortQueries(sortCriteria, sortIndicator)
	if err != nil {
		logger.ErrorContext(ctx, "Failed to render request sort", logging.WithError(err))
		return export.GetIndicatorFilter{}, apperror.BadRequest(err, apperror.ReasonInvalidRequest)
	}
	filter := export.GetIndicatorFilter{
		Page:         normalized.Page,
		Limit:        normalized.Limit,
		Offset:       normalized.Offset,
		SortCriteria: sortQueries,
		IsFetchAll:   req.GetRequest().GetIsFetchAll(),
		SearchText:   request.BuildSearchText(commonFilters.GetSearch()),
		Regions:      resolvedRegions,
	}

	requestedLimit := pagination.GetLimit()
	if requestedLimit > export.MaxLimit && requestedLimit <= exportMaxLimit {
		offset, offsetErr := export.CalculateOffset(filter.Page, requestedLimit)
		if offsetErr != nil {
			return export.GetIndicatorFilter{}, apperror.BadRequest(
				offsetErr,
				apperror.ReasonInvalidPagination,
			)
		}
		filter.Limit = requestedLimit
		filter.Offset = offset
	}
	if sortIndicator == shared.SortIndicator_SORT_INDICATOR_SUSPICIOUS_CONTRACTS {
		if _, err = request.SearchedContractID(commonFilters.GetSearch()); err != nil {
			return export.GetIndicatorFilter{}, err
		}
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
	fromDate, toDate, err := request.ParseInclusiveCalendarDateRange(
		req.GetRequest().GetSuspiciousUpdatedFrom(),
		req.GetRequest().GetSuspiciousUpdatedThrough(),
	)
	if err != nil {
		return export.GetIndicatorFilter{}, apperror.BadRequest(err, apperror.ReasonInvalidUpdateDateRange)
	}
	filter.SuspiciousFromDate = fromDate
	filter.SuspiciousToDate = toDate
	filter.SuspiciousRiskLevel, err = request.PriorityLevel(req.GetRequest().GetSuspiciousPriorityLevel())
	if err != nil {
		return export.GetIndicatorFilter{}, err
	}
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
	case pb.Indicator_INDICATOR_ALL:
		return shared.SortIndicator_SORT_INDICATOR_ALL
	default:
		return shared.SortIndicator_SORT_INDICATOR_UNSPECIFIED
	}
}
