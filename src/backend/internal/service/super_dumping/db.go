package superdumping

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

func (s *Service) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.DumpingContract, error) {
	params := buildDumpingContractsParams(filter)
	rows, err := s.queries.ListDumpingContractsExportBatch(ctx, db.ListDumpingContractsExportBatchParams{
		AfterID:         afterID,
		Status:          params.Status,
		Year:            params.Year,
		RegionIds:       params.RegionIds,
		TradeMethodName: params.TradeMethodName,
		CustomerSearch:  params.CustomerSearch,
		SupplierSearch:  params.SupplierSearch,
		IDSearch:        params.IDSearch,
		LimitCount:      limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list dumping contracts export batch: %w", err)
	}
	contracts := make([]analysis.DumpingContract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, analysis.DumpingContract{DumpingContractBase: analysis.DumpingContractBase{
			ID: row.ID, DumpingPercentage: row.DumpingPercentage,
			TotalPlannedSum: row.TotalPlannedSum, TotalContractSum: row.TotalContractSum,
			FaktTradeName: row.FaktTradeName, CustomerBIN: row.CustomerBin,
			SupplierBIN: row.SupplierBin, RegionID: int(row.RegionID), Year: int(row.Year),
			Status: int(row.Status), Reason: row.Reason, AssignedTo: row.AssignedTo,
			AssignedToName:   row.AssignedToName,
			LastContractDate: sqlcutil.AnyStringOrNil(row.LastContractDate),
		}})
	}
	return contracts, nil
}

func (s *Service) getDumpingContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.DumpingContract, error) {
	const op = "super_dumping.Service.getDumpingContracts"

	params := buildDumpingContractsParams(filter)

	var contracts []analysis.DumpingContract
	if filter.IsFetchAll {
		rows, err := s.queries.GetDumpingContractsAll(ctx, db.GetDumpingContractsAllParams{
			Status:          params.Status,
			Year:            params.Year,
			RegionIds:       params.RegionIds,
			TradeMethodName: params.TradeMethodName,
			CustomerSearch:  params.CustomerSearch,
			SupplierSearch:  params.SupplierSearch,
			IDSearch:        params.IDSearch,
		})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		contracts = mapDumpingContractsAll(rows)
	} else {
		rows, err := s.queries.GetDumpingContracts(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		contracts = mapDumpingContracts(rows)
	}

	return contracts, nil
}

func buildDumpingContractsParams(filter export.GetIndicatorFilter) db.GetDumpingContractsParams {
	sortField, sortAsc := sqlcutil.SelectSort(filter.SortCriteria, map[string]string{
		"id":                 "id",
		"customer_bin":       "customer_bin",
		"supplier_bin":       "supplier_bin",
		"status":             "status",
		"dumping_percentage": "dumping_percentage",
		"total_planned_sum":  "total_planned_sum",
	})

	return db.GetDumpingContractsParams{
		Status:          lo.EmptyableToPtr(filter.Status),
		Year:            lo.EmptyableToPtr(filter.Year),
		RegionIds:       filter.Regions.ToInt32s(),
		TradeMethodName: lo.EmptyableToPtr(filter.FaktTradeMethod),
		CustomerSearch:  lo.EmptyableToPtr(filter.SearchText.Customer),
		SupplierSearch:  lo.EmptyableToPtr(filter.SearchText.Supplier),
		IDSearch:        lo.EmptyableToPtr(filter.SearchText.ID),
		SortField:       sortField,
		SortAsc:         sortAsc,
		OffsetCount:     filter.Offset,
		LimitCount:      filter.Limit,
	}
}

func mapDumpingContracts(rows []db.GetDumpingContractsRow) []analysis.DumpingContract {
	contracts := make([]analysis.DumpingContract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, analysis.DumpingContract{
			DumpingContractBase: analysis.DumpingContractBase{
				ID:                row.ID,
				DumpingPercentage: row.DumpingPercentage,
				TotalPlannedSum:   row.TotalPlannedSum,
				TotalContractSum:  row.TotalContractSum,
				FaktTradeName:     row.FaktTradeName,
				CustomerBIN:       row.CustomerBin,
				SupplierBIN:       row.SupplierBin,
				RegionID:          int(row.RegionID),
				Year:              int(row.Year),
				Status:            int(row.Status),
				Reason:            row.Reason,
				AssignedTo:        row.AssignedTo,
				AssignedToName:    row.AssignedToName,
				LastContractDate:  sqlcutil.AnyStringOrNil(row.LastContractDate),
			},
		})
	}

	return contracts
}

func mapDumpingContractsAll(rows []db.GetDumpingContractsAllRow) []analysis.DumpingContract {
	contracts := make([]analysis.DumpingContract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, analysis.DumpingContract{
			DumpingContractBase: analysis.DumpingContractBase{
				ID:                row.ID,
				DumpingPercentage: row.DumpingPercentage,
				TotalPlannedSum:   row.TotalPlannedSum,
				TotalContractSum:  row.TotalContractSum,
				FaktTradeName:     row.FaktTradeName,
				CustomerBIN:       row.CustomerBin,
				SupplierBIN:       row.SupplierBin,
				RegionID:          int(row.RegionID),
				Year:              int(row.Year),
				Status:            int(row.Status),
				Reason:            row.Reason,
				AssignedTo:        row.AssignedTo,
				AssignedToName:    row.AssignedToName,
				LastContractDate:  sqlcutil.AnyStringOrNil(row.LastContractDate),
			},
		})
	}

	return contracts
}

func (s *Service) getTotalDumpingContractsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "super_dumping.Service.getTotalDumpingContractsCount"

	count, err := s.queries.CountDumpingContracts(ctx, db.CountDumpingContractsParams{
		Status:          lo.EmptyableToPtr(filter.Status),
		Year:            lo.EmptyableToPtr(filter.Year),
		RegionIds:       filter.Regions.ToInt32s(),
		TradeMethodName: lo.EmptyableToPtr(filter.FaktTradeMethod),
		CustomerSearch:  lo.EmptyableToPtr(filter.SearchText.Customer),
		SupplierSearch:  lo.EmptyableToPtr(filter.SearchText.Supplier),
		IDSearch:        lo.EmptyableToPtr(filter.SearchText.ID),
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}

func (s *Service) updateDumpingContract(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "super_dumping.Service.updateDumpingContract"

	err := s.queries.UpdateDumpingContract(ctx, db.UpdateDumpingContractParams{
		Status:           int32(updateRequest.Status),
		IndicatorID:      updateRequest.IndicatorID,
		Indicator:        int32(updateRequest.Indicator),
		Login:            updateRequest.Login,
		CreatedAt:        timestamptz(updateRequest.CreatedAt),
		Reason:           updateRequest.Reason,
		InProgressStatus: int32(common.InProgress),
		AssignedTo:       updateRequest.AssignedTo,
		InReviewStatus:   int32(common.InReview),
		E2eRunID:         context_info.E2ERunIDPtr(ctx),
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) getLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	analyticsUpdatedAt, err := s.queries.GetIndicatorAnalyticsLastUpdatedAt(ctx, "SUPER_DUMPING")
	if err != nil {
		return nil, fmt.Errorf("get super dumping analytics last updated at: %w", err)
	}
	if value := sqlcutil.TimestamptzPtr(analyticsUpdatedAt); value != nil {
		return value, nil
	}

	updatedAt, err := s.queries.GetSuperDumpingLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("get super dumping last updated at: %w", err)
	}

	return sqlcutil.TimestamptzPtr(updatedAt), nil
}
