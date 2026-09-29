package suspiciouscontracts

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	suspicious_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/suspicious_contracts/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

const (
	defaultSuspiciousPageSize = 50
	maxSuspiciousPageSize     = 100
)

func (impl *Implementation) GetSuspiciousContracts(
	ctx context.Context,
	req *connect.Request[pb.GetSuspiciousContractsRequest],
) (*connect.Response[pb.GetSuspiciousContractsResponse], error) {
	const op = "suspicious_contracts.Implementation.GetSuspiciousContracts"

	filter, err := parseListFilter(req.Msg)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Некорректные параметры фильтра",
			human_error.BadRequest,
		)
	}

	ctxInfo, ctxErr := context_info.GetContextInfo(ctx)
	if ctxErr != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			ctxErr,
			"Не удалось получить данные пользователя",
			human_error.Internal,
		)
	}

	requestedRegions, regionErr := ctxInfo.Regions.ResolveRequestedInt32s(filter.RegionIDs)
	if regionErr != nil {
		return nil, human_error.AccessDenied(regionErr, "Нет доступа к выбранному региону")
	}
	filter.AllowedRegionIDs = make([]int64, 0, len(requestedRegions))
	for _, regionID := range requestedRegions {
		filter.AllowedRegionIDs = append(filter.AllowedRegionIDs, int64(regionID))
	}

	items, total, freshness, stale, err := impl.svc.ListContracts(ctx, filter)
	if err != nil {
		if errors.Is(err, suspicious_contracts.ErrUnknownStatusID) {
			return nil, human_error.BadRequest(err, "Указан неизвестный статус договора")
		}
		return nil, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Не удалось получить список подозрительных договоров",
			human_error.Internal,
		)
	}
	backfillInProgress, err := impl.svc.ScoringBackfillInProgress(ctx)
	if err != nil {
		return nil, human_error.GetHumanErrorOrWrap(
			op, err, "Не удалось получить состояние пересчёта", human_error.Internal,
		)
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
	}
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
			return suspicious_contracts.ListFilter{}, human_error.BadRequest(
				nil,
				"minScore должен быть от 0 до 100",
			)
		}
		filter.MinScore = &v
	}
	if req.MaxRiskScore != nil {
		v := int(req.GetMaxRiskScore())
		if v < 0 || v > 100 {
			return suspicious_contracts.ListFilter{}, human_error.BadRequest(nil, "maxScore должен быть от 0 до 100")
		}
		filter.MaxScore = &v
	}
	if filter.MinScore != nil && filter.MaxScore != nil && *filter.MinScore > *filter.MaxScore {
		return suspicious_contracts.ListFilter{}, human_error.BadRequest(nil, "minScore не может быть больше maxScore")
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

func parseOptionalDate(raw string) (time.Time, bool, error) {
	if raw == "" {
		return time.Time{}, false, nil
	}
	location, err := time.LoadLocation("Asia/Almaty")
	if err != nil {
		return time.Time{}, false, fmt.Errorf("load Asia/Almaty timezone: %w", err)
	}
	t, err := time.ParseInLocation(time.DateOnly, raw, location)
	if err != nil {
		return time.Time{}, false, err
	}
	return t, true, nil
}

func parseInclusiveDateRange(fromRaw, toRaw string) (*time.Time, *time.Time, error) {
	fromDate, hasFromDate, err := parseOptionalDate(fromRaw)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid fromDate, expected YYYY-MM-DD: %w", err)
	}
	toDate, hasToDate, err := parseOptionalDate(toRaw)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid toDate, expected YYYY-MM-DD: %w", err)
	}
	if hasFromDate && hasToDate && fromDate.After(toDate) {
		return nil, nil, errors.New("fromDate must not be after toDate")
	}

	var fromDatePtr *time.Time
	if hasFromDate {
		fromDatePtr = &fromDate
	}
	var toDateExclusivePtr *time.Time
	if hasToDate {
		toDateExclusive := toDate.AddDate(0, 0, 1)
		toDateExclusivePtr = &toDateExclusive
	}
	return fromDatePtr, toDateExclusivePtr, nil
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
