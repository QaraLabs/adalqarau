package superdumping

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
	"github.com/samber/lo"
)

func (r *Repository) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.DumpingContract, error) {
	params := buildDumpingContractsParams(filter)
	rows, err := r.queries.ListDumpingContractsExportBatch(ctx, db.ListDumpingContractsExportBatchParams{
		AfterID:           afterID,
		YearIds:           params.YearIds,
		MonthIds:          params.MonthIds,
		RegionIds:         params.RegionIds,
		TradeMethodNames:  params.TradeMethodNames,
		CustomerSearch:    params.CustomerSearch,
		CustomerBinSearch: params.CustomerBinSearch,
		SupplierSearch:    params.SupplierSearch,
		SupplierBinSearch: params.SupplierBinSearch,
		IDSearch:          params.IDSearch,
		TenderIDSearch:    params.TenderIDSearch,
		LimitCount:        limit,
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
			LastContractDate: lo.EmptyableToPtr(row.LastContractDate),
		}})
	}
	return contracts, nil
}

func (r *Repository) List(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.DumpingContract, error) {
	const op = "super_dumping.Service.getDumpingContracts"

	params := buildDumpingContractsParams(filter)

	var contracts []analysis.DumpingContract
	if filter.IsFetchAll {
		rows, err := r.queries.GetDumpingContractsAll(ctx, db.GetDumpingContractsAllParams{
			YearIds:           params.YearIds,
			MonthIds:          params.MonthIds,
			RegionIds:         params.RegionIds,
			TradeMethodNames:  params.TradeMethodNames,
			CustomerSearch:    params.CustomerSearch,
			CustomerBinSearch: params.CustomerBinSearch,
			SupplierSearch:    params.SupplierSearch,
			SupplierBinSearch: params.SupplierBinSearch,
			IDSearch:          params.IDSearch,
			TenderIDSearch:    params.TenderIDSearch,
		})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		contracts = mapDumpingContractsAll(rows)
	} else {
		rows, err := r.queries.GetDumpingContracts(ctx, params)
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
		"dumping_percentage": "dumping_percentage",
		"total_planned_sum":  "total_planned_sum",
		"total_contract_sum": "total_contract_sum",
		"year":               "year",
		"region_id":          "region_id",
	})

	years := append([]int32{}, filter.Years...)
	tradeMethods := append([]string{}, filter.TradeMethods...)
	if len(years) == 0 && filter.Year > 0 {
		years = []int32{filter.Year}
	}
	if len(tradeMethods) == 0 && filter.FaktTradeMethod != "" {
		tradeMethods = []string{filter.FaktTradeMethod}
	}
	return db.GetDumpingContractsParams{
		YearIds:           years,
		MonthIds:          append([]int32{}, filter.Months...),
		RegionIds:         append([]int32{}, filter.Regions.ToInt32s()...),
		TradeMethodNames:  tradeMethods,
		CustomerSearch:    optionalSearch(filter.SearchText.Customer),
		CustomerBinSearch: optionalSearch(filter.SearchText.CustomerBIN),
		SupplierSearch:    optionalSearch(filter.SearchText.Supplier),
		SupplierBinSearch: optionalSearch(filter.SearchText.SupplierBIN),
		IDSearch:          optionalSearch(filter.SearchText.ContractID, filter.SearchText.ID),
		TenderIDSearch:    optionalSearch(filter.SearchText.TenderID),
		SortField:         sortField,
		SortAsc:           sortAsc,
		OffsetCount:       filter.Offset,
		LimitCount:        filter.Limit,
	}
}

func optionalSearch(values ...string) *string {
	for _, value := range values {
		if value != "" {
			return &value
		}
	}
	return nil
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
				LastContractDate:  lo.EmptyableToPtr(row.LastContractDate),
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
				LastContractDate:  lo.EmptyableToPtr(row.LastContractDate),
			},
		})
	}

	return contracts
}

func (r *Repository) Count(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "super_dumping.Service.getTotalDumpingContractsCount"

	params := buildDumpingContractsParams(filter)
	count, err := r.queries.CountDumpingContracts(ctx, db.CountDumpingContractsParams{
		YearIds: params.YearIds, MonthIds: params.MonthIds, RegionIds: params.RegionIds,
		TradeMethodNames: params.TradeMethodNames, CustomerSearch: params.CustomerSearch,
		CustomerBinSearch: params.CustomerBinSearch, SupplierSearch: params.SupplierSearch,
		SupplierBinSearch: params.SupplierBinSearch, IDSearch: params.IDSearch,
		TenderIDSearch: params.TenderIDSearch,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}

func (r *Repository) LastUpdatedAt(ctx context.Context) (*time.Time, error) {
	analyticsUpdatedAt, err := r.queries.GetIndicatorAnalyticsLastUpdatedAt(ctx, "SUPER_DUMPING")
	if err != nil {
		return nil, fmt.Errorf("get super dumping analytics last updated at: %w", err)
	}
	if value := sqlcutil.TimestamptzPtr(analyticsUpdatedAt); value != nil {
		return value, nil
	}

	updatedAt, err := r.queries.GetSuperDumpingLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("get super dumping last updated at: %w", err)
	}

	return sqlcutil.TimestamptzPtr(updatedAt), nil
}
