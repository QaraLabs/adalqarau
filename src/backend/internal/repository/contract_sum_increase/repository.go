package contractsumincrease

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

type Repository struct {
	queries Queries
}

func NewRepository(queries Queries) *Repository {
	return &Repository{queries: queries}
}

func (r *Repository) DeleteResponseCache(ctx context.Context) error {
	return r.queries.DeleteIndicatorResponseCacheByIndicator(ctx, "contract_sum_increase")
}

func (r *Repository) ListExportBatch(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	afterID int64,
	limit int32,
) ([]analysis.ContractDiff, error) {
	params := buildContractDiffsParams(filter)
	rows, err := r.queries.ListContractDiffsExportBatch(ctx, db.ListContractDiffsExportBatchParams{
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

	count, err := r.queries.CountContractDiffs(ctx, db.CountContractDiffsParams{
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

func (r *Repository) Update(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "contract_sum_increase.Service.updateContractDiff"

	err := r.queries.UpdateContractDiff(ctx, db.UpdateContractDiffParams{
		Status:    int32(updateRequest.Status),
		ID:        updateRequest.IndicatorID,
		Indicator: int32(updateRequest.Indicator),
		Login:     updateRequest.Login,
		CreatedAt: pgtype.Timestamptz{
			Time:  updateRequest.CreatedAt,
			Valid: !updateRequest.CreatedAt.IsZero(),
		},
		Reason:     updateRequest.Reason,
		InProgress: int32(common.InProgress),
		AssignedTo: updateRequest.AssignedTo,
		InReview:   int32(common.InReview),
		E2eRunID:   context_info.E2ERunIDPtr(ctx),
	})
	if err != nil {
		return fmt.Errorf("%s: update contract diff and insert indicator event: %w", op, err)
	}

	return nil
}

func (r *Repository) GetByRootID(
	ctx context.Context,
	rootContractID int64,
) (*analysis.ContractDiff, error) {
	const op = "contract_sum_increase.Service.getContractDiffByRootID"

	logger.Debugf(
		ctx,
		"%s: START - Querying indicators.contract_sum_increase for first_id=%d with status=in_review",
		op,
		rootContractID,
	)

	row, err := r.queries.GetContractDiffByRootID(ctx, db.GetContractDiffByRootIDParams{
		RootContractID: rootContractID,
		Status:         int32(common.InReview),
	})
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
		"customer_bin":              "customer_bin",
		"supplier_bin":              "supplier_bin",
		"status":                    "status",
		"contract_sum_diff_percent": "contract_sum_diff_percent",
	})

	return db.GetContractDiffsParams{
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
			row.Status,
			row.Reason,
			row.AssignedTo,
			row.AssignedToName,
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
			row.Status,
			row.Reason,
			row.AssignedTo,
			row.AssignedToName,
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
			row.Status,
			row.Reason,
			row.AssignedTo,
			row.AssignedToName,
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
	status int32,
	reason *string,
	assignedTo *string,
	assignedToName *string,
	lastContractDate any,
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
		Status:                 common.IndicatorStatus(status),
		Reason:                 reason,
		AssignedTo:             assignedTo,
		AssignedToName:         assignedToName,
		LastContractDate:       sqlcutil.AnyStringOrNil(lastContractDate),
	}, nil
}
