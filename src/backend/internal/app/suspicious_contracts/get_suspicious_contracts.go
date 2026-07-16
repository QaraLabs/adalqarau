package suspiciouscontracts

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	suspicious_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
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

	allowedRegionIDs, hasAllRegionsAccess := ctxInfo.Regions.AccessFilterInt64s()
	if !hasAllRegionsAccess {
		filter.AllowedRegionIDs = allowedRegionIDs
	}

	if filter.RegionID != nil && !hasAllRegionsAccess {
		if !slices.Contains(allowedRegionIDs, int64(*filter.RegionID)) {
			return nil, human_error.AccessDenied(nil, "Нет доступа к выбранному региону")
		}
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

	respItems := make([]*pb.SuspiciousContract, 0, len(items))
	for _, item := range items {
		respItems = append(respItems, toProtoContract(item))
	}

	meta := &pb.SuspiciousContractsMeta{
		Total:    total,
		Page:     int32(filter.Page),
		PageSize: int32(filter.PageSize),
		Stale:    stale,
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
	fromDate, toDate, err := parseInclusiveDateRange(req.GetFromDate(), req.GetToDate())
	if err != nil {
		return suspicious_contracts.ListFilter{}, err
	}

	filter := suspicious_contracts.ListFilter{
		Page:            int(req.GetPage()),
		PageSize:        int(req.GetPageSize()),
		RiskLevel:       strings.ToLower(strings.TrimSpace(req.GetRiskLevel())),
		CustomerBIN:     strings.TrimSpace(req.GetCustomerBin()),
		SupplierBIN:     strings.TrimSpace(req.GetSupplierBin()),
		FaktTradeMethod: strings.TrimSpace(req.GetFaktTradeMethod()),
		SortBy:          strings.TrimSpace(req.GetSortBy()),
		SortOrder:       strings.ToLower(strings.TrimSpace(req.GetSortOrder())),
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

	if len(req.GetStatusIds()) > 0 {
		filter.StatusIDs = make([]int64, 0, len(req.GetStatusIds()))
		seen := make(map[int64]struct{}, len(req.GetStatusIds()))
		for _, statusID := range req.GetStatusIds() {
			if statusID <= 0 {
				return suspicious_contracts.ListFilter{}, fmt.Errorf("invalid statusId %d", statusID)
			}

			id := int64(statusID)
			if _, exists := seen[id]; exists {
				continue
			}

			seen[id] = struct{}{}
			filter.StatusIDs = append(filter.StatusIDs, id)
		}
	}

	if req.RegionId != nil {
		v := int(req.GetRegionId())
		filter.RegionID = &v
	}
	if req.MinScore != nil {
		v := int(req.GetMinScore())
		if v < 0 || v > 100 {
			return suspicious_contracts.ListFilter{}, human_error.BadRequest(
				nil,
				"minScore должен быть от 0 до 100",
			)
		}
		filter.MinScore = &v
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
	filter.FromDate = fromDate
	filter.ToDate = toDate

	return filter, nil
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
