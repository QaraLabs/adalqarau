package suspicious_contracts

import (
	"context"
	"fmt"
	"strings"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/DACA-Project/daca/src/backend/internal/model/suspicious_contracts"
	pb "github.com/DACA-Project/daca/src/backend/internal/pb/suspicious_contracts/v1"
	"github.com/DACA-Project/daca/src/backend/internal/tools/context_info"
	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

func (i *Implementation) GetSuspiciousContracts(
	ctx context.Context,
	req *connect.Request[pb.GetSuspiciousContractsRequest],
) (*connect.Response[pb.GetSuspiciousContractsResponse], error) {
	filter, err := parseListFilter(req.Msg)
	if err != nil {
		return nil, human_error.BadRequest(err, "Некорректные параметры фильтра")
	}

	// Apply user's allowed regions from context so the query is always scoped
	// to regions the authenticated user has access to.
	if ctxInfo, ctxErr := context_info.GetContextInfo(ctx); ctxErr == nil {
		allowed := ctxInfo.Regions.ToInt32s()
		if len(allowed) > 0 {
			filter.AllowedRegionIDs = make([]int64, len(allowed))
			for idx, r := range allowed {
				filter.AllowedRegionIDs[idx] = int64(r)
			}
		}
	}

	items, total, freshness, stale, err := i.svc.ListContracts(ctx, filter)
	if err != nil {
		return nil, human_error.Internal(err, "Не удалось получить список подозрительных договоров")
	}

	respItems := make([]*pb.SuspiciousContract, 0, len(items))
	for _, item := range items {
		factors := make([]*pb.FactorBreakdown, 0, len(item.FactorBreakdown))
		for _, factor := range item.FactorBreakdown {
			factors = append(factors, &pb.FactorBreakdown{
				Factor:       factor.Factor,
				Weight:       factor.Weight,
				Value:        int32(factor.Value),
				Contribution: factor.Contribution,
			})
		}

		respItems = append(respItems, &pb.SuspiciousContract{
			ContractId:       item.ContractID,
			ContractNumber:   item.ContractNumber,
			TrdBuyId:         item.TrdBuyID,
			CustomerBin:      item.CustomerBIN,
			SupplierBin:      item.SupplierBIN,
			ContractSum:      item.ContractSum,
			StatusId:         item.StatusID,
			LastUpdateDate:   timestamppb.New(item.LastUpdateDate),
			Score:            int32(item.Score),
			RiskLevel:        item.RiskLevel,
			TopReasons:       item.TopReasons,
			FactorBreakdowns: factors,
		})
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

func parseListFilter(
	req *pb.GetSuspiciousContractsRequest,
) (suspicious_contracts.ListFilter, error) {
	fromDate, hasFromDate, err := parseOptionalDate(req.GetFromDate())
	if err != nil {
		return suspicious_contracts.ListFilter{}, fmt.Errorf(
			"invalid fromDate, expected YYYY-MM-DD: %w",
			err,
		)
	}
	toDate, hasToDate, err := parseOptionalDate(req.GetToDate())
	if err != nil {
		return suspicious_contracts.ListFilter{}, fmt.Errorf(
			"invalid toDate, expected YYYY-MM-DD: %w",
			err,
		)
	}

	filter := suspicious_contracts.ListFilter{
		Page:        int(req.GetPage()),
		PageSize:    int(req.GetPageSize()),
		RiskLevel:   strings.ToLower(strings.TrimSpace(req.GetRiskLevel())),
		CustomerBIN: strings.TrimSpace(req.GetCustomerBin()),
		SupplierBIN: strings.TrimSpace(req.GetSupplierBin()),
		SortBy:      strings.TrimSpace(req.GetSortBy()),
		SortOrder:   strings.TrimSpace(req.GetSortOrder()),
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
		filter.PageSize = 50
	}
	if hasFromDate {
		filter.FromDate = &fromDate
	}
	if hasToDate {
		filter.ToDate = &toDate
	}

	return filter, nil
}

func parseOptionalDate(raw string) (time.Time, bool, error) {
	if raw == "" {
		return time.Time{}, false, nil
	}
	t, err := time.Parse(time.DateOnly, raw)
	if err != nil {
		return time.Time{}, false, err
	}
	return t, true, nil
}
