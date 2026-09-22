package contractsumincrease

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
	"github.com/samber/lo"
)

type Repository struct {
	queries Queries
}

func NewRepository(queries Queries) *Repository {
	return &Repository{queries: queries}
}

func (r *Repository) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.ContractDiff, error) {
	params := buildContractDiffsParams(filter)
	rows, err := r.queries.ListContractDiffsExportBatch(ctx, db.ListContractDiffsExportBatchParams{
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
		return nil, fmt.Errorf("list contract diffs export batch: %w", err)
	}
	return mapContractDiffExportRows(rows)
}

func (r *Repository) List(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractDiff, error) {
	const op = "contract_sum_increase.Service.getContractDiffs"

	params := buildContractDiffsParams(filter)

	if filter.IsFetchAll {
		rows, err := r.queries.GetContractDiffsAll(ctx, db.GetContractDiffsAllParams{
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
		return mapContractDiffsAll(rows)
	}

	rows, err := r.queries.GetContractDiffs(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return mapContractDiffs(rows)
}

func (r *Repository) Count(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "contract_sum_increase.Service.getTotalContractDiffsCount"

	params := buildContractDiffsParams(filter)
	count, err := r.queries.CountContractDiffs(ctx, db.CountContractDiffsParams{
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

func (r *Repository) Process(
	ctx context.Context,
	percentageThreshold float64,
	sumThreshold float64,
) error {
	const op = "contract_sum_increase.Service.processContractDiffs"

	start := time.Now()
	result, err := r.queries.ProcessContractDiffs(ctx, db.ProcessContractDiffsParams{
		PercentageThreshold: percentageThreshold,
		SumThreshold:        sumThreshold,
	})
	if err != nil {
		return fmt.Errorf("%s: failed to process contract diffs: %w", op, err)
	}

	logger.Info(ctx, "Processed contract diffs",
		"op", op,
		"hidden", result.HiddenCount,
		"upserted", result.UpsertedCount,
		"percentage_threshold", percentageThreshold,
		"sum_threshold", sumThreshold,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}

func (r *Repository) GetByRootID(
	ctx context.Context,
	rootContractID int64,
) (*analysis.ContractDiff, error) {
	const op = "contract_sum_increase.Service.getContractDiffByRootID"

	logger.Debugf(ctx, "%s: querying contract sum increase for first_id=%d", op, rootContractID)

	row, err := r.queries.GetContractDiffByRootID(ctx, rootContractID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	contractSumDiff, err := sqlcutil.NumericPtr(row.ContractSumDiffPercent)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	contractDiff := &analysis.ContractDiff{
		ID:                     row.ID,
		LastID:                 row.LastID,
		FirstID:                row.FirstID,
		ContractSumDiffPercent: contractSumDiff,
		FaktTradeName:          row.FaktTradeName,
		CustomerBIN:            row.CustomerBin,
		SupplierBIN:            row.SupplierBin,
		ContractCount:          int(row.ContractCount),
		RegionID:               row.RegionID,
		Year:                   row.Year,
	}

	return contractDiff, nil
}

func (r *Repository) ContractsByRootID(
	ctx context.Context,
	rootContractID int64,
) ([]contractmodel.Contract, error) {
	const op = "contract_sum_increase.Service.getContractsByRootID"

	rows, err := r.queries.GetContractsByRootID(ctx, rootContractID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	contracts := make([]contractmodel.Contract, 0, len(rows))
	for _, row := range rows {
		contracts = append(contracts, contractmodel.Contract{
			ID:             row.ContractID,
			ContractSum:    row.ContractSum,
			FaktSum:        row.FaktSum,
			RootID:         row.RootID,
			ParentID:       row.ParentID,
			CustomerBIN:    row.CustomerBin,
			SupplierBIN:    row.SupplierBin,
			CrDate:         row.CCrdate,
			LastUpdateDate: row.CLastUpdateDate,
			FinYear:        int(row.FinYear),
		})
	}

	return contracts, nil
}

func (r *Repository) AvailableYears(ctx context.Context) ([]int32, error) {
	const op = "contract_sum_increase.Service.getAvailableYears"

	years, err := r.queries.GetAvailableYearsContractSumIncrease(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return years, nil
}

func (r *Repository) AvailableTradeMethods(ctx context.Context) ([]string, error) {
	const op = "contract_sum_increase.Service.getAvailableFaktTradeMethods"

	methods, err := r.queries.GetAvailableTradeMethodsContractSumIncrease(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return methods, nil
}

func (r *Repository) LastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "contract_sum_increase.getLastUpdatedAt"

	analyticsUpdatedAt, err := r.queries.GetIndicatorAnalyticsLastUpdatedAt(
		ctx,
		"CONTRACT_SUM_INCREASE",
	)
	if err != nil {
		return nil, fmt.Errorf("%s: analytics last updated: %w", op, err)
	}
	if value := sqlcutil.TimestamptzPtr(analyticsUpdatedAt); value != nil {
		return value, nil
	}

	updatedAt, err := r.queries.GetContractSumIncreaseLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return sqlcutil.TimestamptzPtr(updatedAt), nil
}

func buildContractDiffsParams(filter export.GetIndicatorFilter) db.GetContractDiffsParams {
	sortField, sortAsc := sqlcutil.SelectSort(filter.SortCriteria, map[string]string{
		"id":                        "id",
		"first_id":                  "first_id",
		"last_id":                   "last_id",
		"customer_bin":              "customer_bin",
		"supplier_bin":              "supplier_bin",
		"contract_sum_diff_percent": "contract_sum_diff_percent",
		"year":                      "year",
		"region_id":                 "region_id",
	})

	years := append([]int32{}, filter.Years...)
	tradeMethods := append([]string{}, filter.TradeMethods...)
	if len(years) == 0 && filter.Year > 0 {
		years = []int32{filter.Year}
	}
	if len(tradeMethods) == 0 && filter.FaktTradeMethod != "" {
		tradeMethods = []string{filter.FaktTradeMethod}
	}
	return db.GetContractDiffsParams{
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

func mapContractDiffs(rows []db.GetContractDiffsRow) ([]analysis.ContractDiff, error) {
	diffs := make([]analysis.ContractDiff, 0, len(rows))
	for _, row := range rows {
		diff, err := mapContractDiff(
			row.ID,
			row.LastID,
			row.FirstID,
			row.ContractSumDiffPercent,
			row.FaktTradeName,
			row.CustomerBin,
			row.SupplierBin,
			row.ContractCount,
			row.FirstContractSum,
			row.LastContractSum,
			row.RegionID,
			row.Year,
			row.LastContractDate,
		)
		if err != nil {
			return nil, err
		}
		diffs = append(diffs, diff)
	}

	return diffs, nil
}

func mapContractDiffExportRows(rows []db.ListContractDiffsExportBatchRow) ([]analysis.ContractDiff, error) {
	diffs := make([]analysis.ContractDiff, 0, len(rows))
	for _, row := range rows {
		diff, err := mapContractDiff(
			row.ID,
			row.LastID,
			row.FirstID,
			row.ContractSumDiffPercent,
			row.FaktTradeName,
			row.CustomerBin,
			row.SupplierBin,
			row.ContractCount,
			row.FirstContractSum,
			row.LastContractSum,
			row.RegionID,
			row.Year,
			row.LastContractDate,
		)
		if err != nil {
			return nil, err
		}
		diffs = append(diffs, diff)
	}
	return diffs, nil
}

func mapContractDiffsAll(rows []db.GetContractDiffsAllRow) ([]analysis.ContractDiff, error) {
	diffs := make([]analysis.ContractDiff, 0, len(rows))
	for _, row := range rows {
		diff, err := mapContractDiff(
			row.ID,
			row.LastID,
			row.FirstID,
			row.ContractSumDiffPercent,
			row.FaktTradeName,
			row.CustomerBin,
			row.SupplierBin,
			row.ContractCount,
			row.FirstContractSum,
			row.LastContractSum,
			row.RegionID,
			row.Year,
			row.LastContractDate,
		)
		if err != nil {
			return nil, err
		}
		diffs = append(diffs, diff)
	}

	return diffs, nil
}

func mapContractDiff(
	id int64,
	lastID int64,
	firstID int64,
	contractSumDiffPercent pgtype.Numeric,
	faktTradeName string,
	customerBin string,
	supplierBin string,
	contractCount int32,
	firstContractSum pgtype.Numeric,
	lastContractSum pgtype.Numeric,
	regionID int32,
	year int32,
	lastContractDate string,
) (analysis.ContractDiff, error) {
	contractSumDiff, err := sqlcutil.NumericPtr(contractSumDiffPercent)
	if err != nil {
		return analysis.ContractDiff{}, fmt.Errorf("convert contract sum diff percent: %w", err)
	}
	firstSum, err := sqlcutil.NumericPtr(firstContractSum)
	if err != nil {
		return analysis.ContractDiff{}, fmt.Errorf("convert first contract sum: %w", err)
	}
	lastSum, err := sqlcutil.NumericPtr(lastContractSum)
	if err != nil {
		return analysis.ContractDiff{}, fmt.Errorf("convert last contract sum: %w", err)
	}

	return analysis.ContractDiff{
		ID:                     id,
		LastID:                 lastID,
		FirstID:                firstID,
		ContractSumDiffPercent: contractSumDiff,
		FaktTradeName:          faktTradeName,
		CustomerBIN:            customerBin,
		SupplierBIN:            supplierBin,
		ContractCount:          int(contractCount),
		FirstContractSum:       firstSum,
		LastContractSum:        lastSum,
		RegionID:               regionID,
		Year:                   year,
		LastContractDate:       lo.EmptyableToPtr(lastContractDate),
	}, nil
}
