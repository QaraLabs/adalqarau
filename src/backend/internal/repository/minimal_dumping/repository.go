package minimaldumping

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

func (r *Repository) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.MinimalDumpingContract, error) {
	params := buildMinimalDumpingContractsParams(filter)
	rows, err := r.queries.ListMinimalDumpingContractsExportBatch(ctx, db.ListMinimalDumpingContractsExportBatchParams{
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
		base.Status = int(row.Status)
		if row.Reason != nil {
			base.Reason = *row.Reason
		}
		base.AssignedTo = row.AssignedTo
		base.AssignedToName = row.AssignedToName
		base.CreatedAt = row.CreatedAt.Time
		base.LastContractDate = sqlcutil.AnyStringOrNil(row.LastContractDate)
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
				Status:          params.Status,
				Year:            params.Year,
				RegionIds:       params.RegionIds,
				TradeMethodName: params.TradeMethodName,
				CustomerSearch:  params.CustomerSearch,
				SupplierSearch:  params.SupplierSearch,
				IDSearch:        params.IDSearch,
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
		"status":             "status",
		"dumping_percentage": "dumping_percentage",
		"total_planned_sum":  "total_planned_sum",
	})

	return db.GetMinimalDumpingContractsParams{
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
		base.Status = int(row.Status)
		if row.Reason != nil {
			base.Reason = *row.Reason
		}
		base.AssignedTo = row.AssignedTo
		base.AssignedToName = row.AssignedToName
		base.CreatedAt = row.CreatedAt.Time
		base.LastContractDate = sqlcutil.AnyStringOrNil(
			row.LastContractDate,
		)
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
	base.Status = int(row.Status)
	if row.Reason != nil {
		base.Reason = *row.Reason
	}
	base.AssignedTo = row.AssignedTo
	base.AssignedToName = row.AssignedToName
	base.CreatedAt = row.CreatedAt.Time
	base.LastContractDate = sqlcutil.AnyStringOrNil(row.LastContractDate)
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

	count, err := r.queries.CountMinimalDumpingContracts(ctx, db.CountMinimalDumpingContractsParams{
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

func (r *Repository) Update(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "minimal_dumping.Service.updateMinimalDumpingContract"

	err := r.queries.UpdateMinimalDumpingContract(ctx, db.UpdateMinimalDumpingContractParams{
		Status:           int32(updateRequest.Status),
		Reason:           updateRequest.Reason,
		IndicatorID:      updateRequest.IndicatorID,
		Indicator:        int32(updateRequest.Indicator),
		Login:            updateRequest.Login,
		CreatedAt:        timestamptz(updateRequest.CreatedAt),
		InProgressStatus: int32(common.InProgress),
		InReviewStatus:   int32(common.InReview),
		AssignedTo:       updateRequest.AssignedTo,
		E2eRunID:         context_info.E2ERunIDPtr(ctx),
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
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

func (r *Repository) DeleteResponseCache(ctx context.Context) error {
	return r.queries.DeleteIndicatorResponseCacheByIndicator(ctx, "minimal_dumping")
}

func (r *Repository) Process(ctx context.Context, percentageThreshold, sumThreshold float64) (int64, int64, error) {
	result, err := r.queries.ProcessMinimalDumpingContracts(ctx, db.ProcessMinimalDumpingContractsParams{
		PercentageThreshold: percentageThreshold, SumThreshold: sumThreshold,
	})
	if err != nil {
		return 0, 0, fmt.Errorf("process minimal dumping contracts: %w", err)
	}
	return result.HiddenCount, result.UpsertedCount, nil
}
