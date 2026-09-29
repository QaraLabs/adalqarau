package minimaldumping

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
	"github.com/samber/lo"
)

func (r *Repository) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.MinimalDumpingContract, error) {
	params := buildMinimalDumpingContractsParams(filter)
	rows, err := r.queries.ListMinimalDumpingContractsExportBatch(ctx, db.ListMinimalDumpingContractsExportBatchParams{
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
		return nil, fmt.Errorf("list minimal dumping contracts export batch: %w", err)
	}
	contracts := make([]analysis.MinimalDumpingContract, 0, len(rows))
	for _, row := range rows {
		item := analysis.MinimalDumpingContract{}
		base := &item.DumpingContractBase
		base.ID = row.ID
		base.DumpingPercentage = row.DumpingPercentage
		base.TotalPlannedSum = row.TotalPlannedSum
		base.TotalContractSum = row.TotalContractSum
		base.FaktTradeName = row.FaktTradeName
		base.CustomerBIN = row.CustomerBin
		base.SupplierBIN = row.SupplierBin
		base.RegionID = int(row.RegionID)
		base.Year = int(row.Year)
		base.CreatedAt = row.CreatedAt.Time
		base.LastContractDate = lo.EmptyableToPtr(row.LastContractDate)
		base.Customer = company.Company{BIN: row.CustomerBin, NameRu: row.CustomerName}
		base.Supplier = company.Company{BIN: row.SupplierBin, NameRu: row.SupplierName}
		contracts = append(contracts, item)
	}
	return contracts, nil
}

func (r *Repository) List(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.MinimalDumpingContract, error) {
	const op = "minimal_dumping.Service.getMinimalDumpingContracts"

	params := buildMinimalDumpingContractsParams(filter)

	var contracts []analysis.MinimalDumpingContract
	if filter.IsFetchAll {
		rows, err := r.queries.GetMinimalDumpingContractsAll(
			ctx,
			db.GetMinimalDumpingContractsAllParams{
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
			},
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		contracts = mapMinimalDumpingContractsAll(rows)
	} else {
		rows, err := r.queries.GetMinimalDumpingContracts(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		contracts = mapMinimalDumpingContracts(rows)
	}

	return contracts, nil
}

func buildMinimalDumpingContractsParams(
	filter export.GetIndicatorFilter,
) db.GetMinimalDumpingContractsParams {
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
	return db.GetMinimalDumpingContractsParams{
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

func mapMinimalDumpingContracts(
	rows []db.GetMinimalDumpingContractsRow,
) []analysis.MinimalDumpingContract {
	contracts := make([]analysis.MinimalDumpingContract, 0, len(rows))
	for _, row := range rows {
		contract := analysis.MinimalDumpingContract{}
		fillMinimalDumpingContractBase(&contract, row)
		contracts = append(contracts, contract)
	}

	return contracts
}

func mapMinimalDumpingContractsAll(
	rows []db.GetMinimalDumpingContractsAllRow,
) []analysis.MinimalDumpingContract {
	contracts := make([]analysis.MinimalDumpingContract, 0, len(rows))
	for _, row := range rows {
		contract := analysis.MinimalDumpingContract{}
		base := &contract.DumpingContractBase
		base.ID = row.ID
		base.DumpingPercentage = row.DumpingPercentage
		base.TotalPlannedSum = row.TotalPlannedSum
		base.TotalContractSum = row.TotalContractSum
		base.FaktTradeName = row.FaktTradeName
		base.CustomerBIN = row.CustomerBin
		base.SupplierBIN = row.SupplierBin
		base.RegionID = int(row.RegionID)
		base.Year = int(row.Year)
		base.CreatedAt = row.CreatedAt.Time
		base.LastContractDate = lo.EmptyableToPtr(row.LastContractDate)
		base.Customer = company.Company{
			BIN:    row.CustomerBin,
			NameRu: row.CustomerName,
		}
		base.Supplier = company.Company{
			BIN:    row.SupplierBin,
			NameRu: row.SupplierName,
		}
		contracts = append(contracts, contract)
	}

	return contracts
}

func fillMinimalDumpingContractBase(
	contract *analysis.MinimalDumpingContract,
	row db.GetMinimalDumpingContractsRow,
) {
	base := &contract.DumpingContractBase
	base.ID = row.ID
	base.DumpingPercentage = row.DumpingPercentage
	base.TotalPlannedSum = row.TotalPlannedSum
	base.TotalContractSum = row.TotalContractSum
	base.FaktTradeName = row.FaktTradeName
	base.CustomerBIN = row.CustomerBin
	base.SupplierBIN = row.SupplierBin
	base.RegionID = int(row.RegionID)
	base.Year = int(row.Year)
	base.CreatedAt = row.CreatedAt.Time
	base.LastContractDate = lo.EmptyableToPtr(row.LastContractDate)
	base.Customer = company.Company{
		BIN:    row.CustomerBin,
		NameRu: row.CustomerName,
	}
	base.Supplier = company.Company{
		BIN:    row.SupplierBin,
		NameRu: row.SupplierName,
	}
}

func (r *Repository) Count(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "minimal_dumping.Service.getTotalMinimalDumpingContractsCount"

	params := buildMinimalDumpingContractsParams(filter)
	count, err := r.queries.CountMinimalDumpingContracts(ctx, db.CountMinimalDumpingContractsParams{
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
	analyticsUpdatedAt, err := r.queries.GetIndicatorAnalyticsLastUpdatedAt(ctx, "MINIMAL_DUMPING")
	if err != nil {
		return nil, fmt.Errorf("get minimal dumping analytics last updated at: %w", err)
	}
	if value := sqlcutil.TimestamptzPtr(analyticsUpdatedAt); value != nil {
		return value, nil
	}

	updatedAt, err := r.queries.GetMinimalDumpingLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("get minimal dumping last updated at: %w", err)
	}

	return sqlcutil.TimestamptzPtr(updatedAt), nil
}

func (r *Repository) AvailableYears(ctx context.Context) ([]int32, error) {
	values, err := r.queries.GetAvailableYearsMinimalDumping(ctx)
	if err != nil {
		return nil, fmt.Errorf("list minimal dumping years: %w", err)
	}
	return values, nil
}

func (r *Repository) AvailableTradeMethods(ctx context.Context) ([]string, error) {
	values, err := r.queries.GetAvailableTradeMethodsMinimalDumping(ctx)
	if err != nil {
		return nil, fmt.Errorf("list minimal dumping trade methods: %w", err)
	}
	return values, nil
}

func (r *Repository) Process(ctx context.Context, percentageThreshold, sumThreshold float64) (int64, int64, error) {
	result, err := r.queries.ProcessMinimalDumpingContracts(ctx, db.ProcessMinimalDumpingContractsParams{
		CompetitiveTradeMethods: indicator.CompetitiveTradeMethods(),
		PercentageThreshold:     percentageThreshold, SumThreshold: sumThreshold,
	})
	if err != nil {
		return 0, 0, fmt.Errorf("process minimal dumping contracts: %w", err)
	}
	return result.HiddenCount, result.UpsertedCount, nil
}
