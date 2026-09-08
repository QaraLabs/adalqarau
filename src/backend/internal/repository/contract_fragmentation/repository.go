package contractfragmentation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

const (
	errMissingQueries              = "contract_fragmentation.Service: database queries are not configured"
	contractFragmentationIndicator = "CONTRACT_FRAGMENTATION"
)

func fragmentationFaktTradeNames() []string {
	return indicatormodel.DirectAwardTradeMethods()
}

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
) ([]analysis.ContractFragmentation, error) {
	params := buildContractFragmentationsParams(filter)
	rows, err := r.queries.ListContractFragmentationsExportBatch(ctx, db.ListContractFragmentationsExportBatchParams{
		ExactID: params.ExactID, AfterID: afterID, YearIds: params.YearIds, MonthIds: params.MonthIds,
		RegionIds: params.RegionIds, TradeMethodNames: params.TradeMethodNames, TruCode: params.TruCode,
		CustomerSearch: params.CustomerSearch, SupplierSearch: params.SupplierSearch,
		IDSearch: params.IDSearch, TenderIDSearch: params.TenderIDSearch, LimitCount: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list contract fragmentations export batch: %w", err)
	}
	mappedRows := make([]db.GetContractFragmentationsRow, 0, len(rows))
	for _, row := range rows {
		mappedRows = append(mappedRows, db.GetContractFragmentationsRow(row))
	}
	return mapContractFragmentations(mappedRows), nil
}

func (r *Repository) List(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractFragmentation, error) {
	const op = "contract_fragmentation.Service.getContractFragmentations"

	if r.queries == nil {
		return nil, errors.New(errMissingQueries)
	}

	params := buildContractFragmentationsParams(filter)

	if filter.IsFetchAll {
		rows, err := r.queries.GetContractFragmentationsAll(
			ctx,
			db.GetContractFragmentationsAllParams{
				ExactID:          params.ExactID,
				YearIds:          params.YearIds,
				MonthIds:         params.MonthIds,
				RegionIds:        params.RegionIds,
				TradeMethodNames: params.TradeMethodNames,
				TruCode:          params.TruCode,
				CustomerSearch:   params.CustomerSearch,
				SupplierSearch:   params.SupplierSearch,
				IDSearch:         params.IDSearch,
				TenderIDSearch:   params.TenderIDSearch,
			},
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		mappedRows := make([]db.GetContractFragmentationsRow, 0, len(rows))
		for _, row := range rows {
			mappedRows = append(mappedRows, db.GetContractFragmentationsRow(row))
		}
		return mapContractFragmentations(mappedRows), nil
	}

	if isDefaultContractFragmentationList(params) {
		rows, err := r.queries.GetContractFragmentationsDefault(
			ctx,
			db.GetContractFragmentationsDefaultParams{
				YearID: params.YearIds[0], LimitCount: params.LimitCount,
				OffsetCount: params.OffsetCount,
			},
		)
		if err != nil {
			return nil, fmt.Errorf("%s: get default contract fragmentations: %w", op, err)
		}
		mappedRows := make([]db.GetContractFragmentationsRow, len(rows))
		for i := range rows {
			mappedRows[i] = db.GetContractFragmentationsRow(rows[i])
		}
		return mapContractFragmentations(mappedRows), nil
	}
	rows, err := r.queries.GetContractFragmentations(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return mapContractFragmentations(rows), nil
}

func isDefaultContractFragmentationList(params db.GetContractFragmentationsParams) bool {
	return params.ExactID == nil && len(params.YearIds) == 1 && len(params.MonthIds) == 0 &&
		len(params.RegionIds) == 0 && len(params.TradeMethodNames) == 0 &&
		params.TruCode == nil && params.CustomerSearch == nil &&
		params.SupplierSearch == nil && params.IDSearch == nil &&
		params.TenderIDSearch == nil && params.SortField != nil &&
		*params.SortField == "total_sum" && params.SortAsc != nil && !*params.SortAsc
}

func (r *Repository) Count(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "contract_fragmentation.Service.getTotalContractFragmentationsCount"

	if r.queries == nil {
		return 0, errors.New(errMissingQueries)
	}

	params := buildContractFragmentationsParams(filter)
	count, err := r.queries.CountContractFragmentations(ctx, db.CountContractFragmentationsParams{
		ExactID: params.ExactID, YearIds: params.YearIds, MonthIds: params.MonthIds, RegionIds: params.RegionIds,
		TradeMethodNames: params.TradeMethodNames, TruCode: params.TruCode,
		CustomerSearch: params.CustomerSearch, SupplierSearch: params.SupplierSearch,
		IDSearch: params.IDSearch, TenderIDSearch: params.TenderIDSearch,
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}

func (r *Repository) Contracts(
	ctx context.Context,
	ids []int64,
	minSum float64,
	maxSum float64,
) (map[int64][]analysis.ContractFragmentationContract, error) {
	const op = "contract_fragmentation.Service.getContractFragmentationContracts"

	if len(ids) == 0 {
		return map[int64][]analysis.ContractFragmentationContract{}, nil
	}
	if r.queries == nil {
		return nil, errors.New(errMissingQueries)
	}

	_ = minSum
	_ = maxSum

	rows, err := r.queries.ListContractFragmentationContracts(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("%s: query contract fragmentation contracts: %w", op, err)
	}

	contractsByID := make(map[int64][]analysis.ContractFragmentationContract)
	for _, row := range rows {
		var contracts []analysis.ContractFragmentationContract
		if unmarshalErr := json.Unmarshal(row.Contracts, &contracts); unmarshalErr != nil {
			return nil, fmt.Errorf("%s: unmarshal contract list: %w", op, unmarshalErr)
		}

		contractsByID[row.ID] = contracts
	}

	return contractsByID, nil
}

func (r *Repository) AvailableYears(ctx context.Context) ([]int32, error) {
	const op = "contract_fragmentation.Service.getAvailableYears"

	if r.queries == nil {
		return nil, errors.New(errMissingQueries)
	}

	years, err := r.queries.GetAvailableYearsContractFragmentation(
		ctx,
		contractFragmentationIndicator,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return years, nil
}

func (r *Repository) AvailableTradeMethods(_ context.Context) ([]string, error) {
	return fragmentationFaktTradeNames(), nil
}

func (r *Repository) LastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "contract_fragmentation.Service.getLastUpdatedAt"

	analyticsUpdatedAt, err := r.queries.GetIndicatorAnalyticsLastUpdatedAt(
		ctx,
		contractFragmentationIndicator,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: analytics last updated: %w", op, err)
	}
	if value := sqlcutil.TimestamptzPtr(analyticsUpdatedAt); value != nil {
		return value, nil
	}

	updatedAt, err := r.queries.GetContractFragmentationLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return sqlcutil.TimestamptzPtr(updatedAt), nil
}

func (r *Repository) LastProcessedID(ctx context.Context, entityType string) (int64, error) {
	const op = "contract_fragmentation.Service.getLastProcessedID"

	if r.queries == nil {
		return 0, errors.New(errMissingQueries)
	}

	lastID, err := r.queries.GetLastProcessedID(ctx, entityType)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("%s: get last processed id: %w", op, err)
	}
	if lastID == nil {
		return 0, nil
	}

	return *lastID, nil
}

func (r *Repository) UpdateLastProcessedID(ctx context.Context, entityType string, id int64) error {
	const op = "contract_fragmentation.Service.updateLastProcessedID"

	if r.queries == nil {
		return errors.New(errMissingQueries)
	}

	err := r.queries.UpsertLastProcessedID(ctx, db.UpsertLastProcessedIDParams{
		EntityType:      entityType,
		LastProcessedID: &id,
	})
	if err != nil {
		return fmt.Errorf("%s: update last processed id: %w", op, err)
	}

	return nil
}

func (r *Repository) MaxContractID(ctx context.Context) (int64, error) {
	const op = "contract_fragmentation.Service.getMaxContractID"

	if r.queries == nil {
		return 0, errors.New(errMissingQueries)
	}

	maxID, err := r.queries.GetMaxContractID(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: get max contract id: %w", op, err)
	}

	return maxID, nil
}

func (r *Repository) Process(
	ctx context.Context,
	monthRange int,
	minSum float64,
	maxSum float64,
) error {
	const op = "contract_fragmentation.Service.processContractFragmentations"

	if r.queries == nil {
		return errors.New(errMissingQueries)
	}

	start := time.Now()
	result, err := r.queries.ProcessContractFragmentations(
		ctx,
		db.ProcessContractFragmentationsParams{
			MonthRange: int32(monthRange),
			MinSum:     minSum,
			MaxSum:     maxSum,
			TradeNames: fragmentationFaktTradeNames(),
		},
	)
	if err != nil {
		return fmt.Errorf("%s: process contract fragmentation: %w", op, err)
	}

	logger.Info(ctx, "Processed contract fragmentation",
		"op", op,
		"hidden", result.HiddenCount,
		"upserted", result.UpsertedCount,
		"month_range", monthRange,
		"min_sum", minSum,
		"max_sum", maxSum,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}

func buildContractFragmentationsParams(
	filter export.GetIndicatorFilter,
) db.GetContractFragmentationsParams {
	sortField, sortAsc := sqlcutil.SelectSort(filter.SortCriteria, map[string]string{
		"id":             "id",
		"customer_bin":   "customer_bin",
		"supplier_bin":   "supplier_bin",
		"total_sum":      "total_sum",
		"months_count":   "months_count",
		"contract_count": "contract_count",
		"year":           "year",
		"region_id":      "region_id",
	})
	if sortField == nil {
		sortField = new("total_sum")
		sortAsc = new(false)
	}

	years := append([]int32{}, filter.Years...)
	if len(years) == 0 && filter.Year > 0 {
		years = []int32{filter.Year}
	}
	tradeMethods := append([]string{}, filter.TradeMethods...)
	if len(tradeMethods) == 0 && filter.FaktTradeMethod != "" {
		tradeMethods = []string{filter.FaktTradeMethod}
	}
	months := append([]int32{}, filter.Months...)
	regionIDs := append([]int32{}, filter.Regions.ToInt32s()...)

	return db.GetContractFragmentationsParams{
		ExactID: filter.ExactID, YearIds: years, MonthIds: months, RegionIds: regionIDs,
		TradeMethodNames: tradeMethods, TruCode: optionalSearch(filter.TruCode),
		CustomerSearch: optionalSearch(filter.SearchText.CustomerBIN, filter.SearchText.Customer),
		SupplierSearch: optionalSearch(filter.SearchText.SupplierBIN, filter.SearchText.Supplier),
		IDSearch:       optionalSearch(filter.SearchText.ContractID, filter.SearchText.ID),
		TenderIDSearch: optionalSearch(filter.SearchText.TenderID),
		SortField:      sortField, SortAsc: sortAsc, OffsetCount: filter.Offset, LimitCount: filter.Limit,
	}
}

func mapContractFragmentations(rows []db.GetContractFragmentationsRow) []analysis.ContractFragmentation {
	items := make([]analysis.ContractFragmentation, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapContractFragmentation(
			row.ID,
			row.CustomerBin,
			row.SupplierBin,
			row.RefEnstruCode,
			row.RefEnstruName,
			row.RefEnstruDesc,
			row.RefEnstruExtraDesc,
			row.FaktTradeName,
			row.RegionID,
			row.Year,
			row.MonthStart,
			row.MonthEnd,
			row.TotalSum,
			row.AvgMonthSum,
			row.MonthsCount,
			row.ContractCount,
			row.MonthSums,
		))
	}
	return items
}

func mapContractFragmentation(
	id int64,
	customerBin string,
	supplierBin string,
	refEnstruCode string,
	refEnstruName *string,
	refEnstruDesc *string,
	refEnstruExtraDesc *string,
	faktTradeName string,
	regionID int32,
	year int32,
	monthStart int32,
	monthEnd int32,
	totalSum float64,
	avgMonthSum float64,
	monthsCount int32,
	contractCount int32,
	monthSumsRaw []byte,
) analysis.ContractFragmentation {
	return analysis.ContractFragmentation{
		ID:                 id,
		CustomerBIN:        customerBin,
		SupplierBIN:        supplierBin,
		RefEnstruCode:      refEnstruCode,
		RefEnstruName:      refEnstruName,
		RefEnstruDesc:      refEnstruDesc,
		RefEnstruExtraDesc: refEnstruExtraDesc,
		FaktTradeName:      faktTradeName,
		RegionID:           regionID,
		Year:               year,
		MonthStart:         monthStart,
		MonthEnd:           monthEnd,
		TotalSum:           totalSum,
		AvgMonthSum:        avgMonthSum,
		MonthsCount:        monthsCount,
		ContractCount:      contractCount,
		MonthSums:          parseMonthSums(monthSumsRaw),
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

func parseMonthSums(monthSumsRaw []byte) map[int32]float64 {
	result := make(map[int32]float64)
	if len(monthSumsRaw) == 0 {
		return result
	}

	var raw map[string]float64
	if err := json.Unmarshal(monthSumsRaw, &raw); err != nil {
		return result
	}

	for key, value := range raw {
		month, err := strconv.Atoi(key)
		if err != nil {
			continue
		}
		result[int32(month)] = value
	}

	return result
}
