package suspiciouscontracts

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/app/request"
	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	suspicious_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
)

const (
	defaultSuspiciousPageSize = 50
	maxSuspiciousPageSize     = 100
)

func (impl *Implementation) GetSuspiciousContracts(
	ctx context.Context,
	req *connect.Request[pb.GetSuspiciousContractsRequest],
) (*connect.Response[pb.GetSuspiciousContractsResponse], error) {
	filter, err := parseListFilter(req.Msg)
	if err != nil {
		return nil, apperror.Wrap(err, apperror.ReasonInvalidFilter, apperror.BadRequest)
	}

	ctxInfo, ctxErr := authctx.GetContextInfo(ctx)
	if ctxErr != nil {
		return nil, apperror.Wrap(ctxErr, apperror.ReasonUserInformationFailed, apperror.Internal)
	}

	requestedRegions, regionErr := ctxInfo.Regions.ResolveRequestedInt32s(filter.RegionIDs)
	if regionErr != nil {
		return nil, apperror.AccessDenied(regionErr, apperror.ReasonRegionAccessDenied)
	}
	filter.AllowedRegionIDs = make([]int64, 0, len(requestedRegions))
	for _, regionID := range requestedRegions {
		filter.AllowedRegionIDs = append(filter.AllowedRegionIDs, int64(regionID))
	}

	items, total, freshness, stale, err := impl.svc.ListContracts(ctx, filter)
	if err != nil {
		if errors.Is(err, suspicious_contracts.ErrUnknownStatusID) {
			return nil, apperror.BadRequest(err, apperror.ReasonUnknownContractStatus)
		}
		return nil, apperror.Wrap(err, apperror.ReasonSuspiciousContractsFailed, apperror.Internal)
	}
	// A build is published whole: if ListContracts already returned freshness
	// from the published build, no backfill is in progress and we skip a second RPC.
	backfillInProgress := false
	if freshness == nil {
		backfillInProgress, err = impl.svc.ScoringBackfillInProgress(ctx)
		if err != nil {
			return nil, apperror.Wrap(err, apperror.ReasonRecalculationStatusFailed, apperror.Internal)
		}
	}

	respItems := make([]*pb.SuspiciousContract, 0, len(items))
	for _, item := range items {
		respItems = append(respItems, toProtoContract(item, ctxInfo.Roles.IsAdmin()))
	}

	meta := &pb.SuspiciousContractsMeta{
		Total:              total,
		Page:               int32(filter.Page),
		PageSize:           int32(filter.PageSize),
		Stale:              stale,
		ScoringVersion:     2,
		BackfillInProgress: backfillInProgress,
	}
	if freshness != nil {
		meta.DataFreshness = timestamppb.New(*freshness)
	}

	return connect.NewResponse(&pb.GetSuspiciousContractsResponse{
		Items: respItems,
		Meta:  meta,
	}), nil
}

func toProtoParticipants(
	items []suspicious_contracts.Participant,
) []*pb.SuspiciousContractParticipant {
	participants := make([]*pb.SuspiciousContractParticipant, 0, len(items))
	for _, item := range items {
		participants = append(participants, &pb.SuspiciousContractParticipant{
			SupplierBin:  item.SupplierBIN,
			SupplierName: item.SupplierName,
			SupplierPid:  item.SupplierPID,
		})
	}

	return participants
}

func parseListFilter(
	req *pb.GetSuspiciousContractsRequest,
) (suspicious_contracts.ListFilter, error) {
	commonFilters := req.GetCommonFilters()
	search := commonFilters.GetSearch()
	pagination := req.GetPagination()
	filter := suspicious_contracts.ListFilter{
		Page:         int(pagination.GetPage()),
		PageSize:     int(pagination.GetLimit()),
		Years:        append([]int32(nil), commonFilters.GetYears()...),
		Months:       append([]int32(nil), commonFilters.GetMonths()...),
		TradeMethods: append([]string(nil), commonFilters.GetTradeMethods()...),
		CustomerName: strings.TrimSpace(search.GetCustomer()),
		CustomerBIN:  strings.TrimSpace(search.GetCustomerBin()),
		SupplierName: strings.TrimSpace(search.GetSupplier()),
		SupplierBIN:  strings.TrimSpace(search.GetSupplierBin()),
		TenderID:     strings.TrimSpace(search.GetTenderId()),
		SortBy:       strings.TrimSpace(req.GetSort().GetSortField()),
		SortOrder:    sortOrderName(req.GetSort().GetSortOrder()),
		RiskLevel:    strings.ToLower(strings.TrimSpace(req.GetPriorityLevel())),
		StatusIDs:    append([]int64(nil), req.GetContractStatusIds()...),
	}
	fromDate, toDate, err := request.ParseInclusiveCalendarDateRange(req.GetUpdatedFrom(), req.GetUpdatedThrough())
	if err != nil {
		return suspicious_contracts.ListFilter{}, apperror.BadRequest(err, apperror.ReasonInvalidUpdateDateRange)
	}
	filter.ContractID, err = request.SearchedContractID(search)
	if err != nil {
		return suspicious_contracts.ListFilter{}, err
	}
	filter.FromDate = fromDate
	filter.ToDate = toDate
	filter.RegionIDs = make([]int32, 0, len(commonFilters.GetRegions()))
	for _, regionID := range commonFilters.GetRegions() {
		filter.RegionIDs = append(filter.RegionIDs, int32(regionID))
	}
	if !isAllowedRiskLevel(filter.RiskLevel) {
		return suspicious_contracts.ListFilter{}, fmt.Errorf("unknown riskLevel %q", filter.RiskLevel)
	}
	if !isAllowedSortBy(filter.SortBy) {
		return suspicious_contracts.ListFilter{}, fmt.Errorf("unknown sortBy %q", filter.SortBy)
	}
	if filter.SortOrder != "" && filter.SortOrder != "asc" && filter.SortOrder != "desc" {
		return suspicious_contracts.ListFilter{}, fmt.Errorf("unknown sortOrder %q", filter.SortOrder)
	}

	if req.MinRiskScore != nil {
		v := int(req.GetMinRiskScore())
		if v < 0 || v > 100 {
			return suspicious_contracts.ListFilter{}, apperror.BadRequest(
				nil,
				apperror.ReasonInvalidMinScore,
			)
		}
		filter.MinScore = &v
	}
	if req.MaxRiskScore != nil {
		v := int(req.GetMaxRiskScore())
		if v < 0 || v > 100 {
			return suspicious_contracts.ListFilter{}, apperror.BadRequest(nil, apperror.ReasonInvalidMaxScore)
		}
		filter.MaxScore = &v
	}
	if filter.MinScore != nil && filter.MaxScore != nil && *filter.MinScore > *filter.MaxScore {
		return suspicious_contracts.ListFilter{}, apperror.BadRequest(nil, apperror.ReasonMinScoreAboveMaxScore)
	}

	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = defaultSuspiciousPageSize
	}
	if filter.PageSize > maxSuspiciousPageSize {
		filter.PageSize = maxSuspiciousPageSize
	}
	return filter, nil
}

func sortOrderName(order pbshared.SortOrder) string {
	if order == pbshared.SortOrder_SORT_ORDER_ASC {
		return "asc"
	}
	if order == pbshared.SortOrder_SORT_ORDER_DESC {
		return "desc"
	}
	return ""
}

func isAllowedRiskLevel(riskLevel string) bool {
	switch riskLevel {
	case "", "low", "medium", "high":
		return true
	default:
		return false
	}
}

func isAllowedSortBy(sortBy string) bool {
	switch sortBy {
	case "", "score", "lastUpdateDate", "contractSum":
		return true
	default:
		return false
	}
}
