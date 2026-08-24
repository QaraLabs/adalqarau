package anomalousprices

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	serviceanomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/retry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

const (
	defaultDeviationSortField = "DEVIATION_PERCENTAGE"

	priceSourceGoszakup             = "goszakup"
	priceSourceEnstru               = "enstru"
	anomalousPriceIndicator         = "ANOMALOUS_PRICES"
	anomalousPricesStatementTimeout = "0"
)

type Repository struct {
	queries  Queries
	txSource interface {
		Begin(context.Context) (pgx.Tx, error)
	}
	queriesForTx func(pgx.Tx) Queries
}

func NewRepository(
	queries Queries,
	txSource interface {
		Begin(context.Context) (pgx.Tx, error)
	},
	queriesForTx func(pgx.Tx) Queries,
) *Repository {
	return &Repository{queries: queries, txSource: txSource, queriesForTx: queriesForTx}
}

func (s *Repository) ListExportBatch(
	ctx context.Context,
	params serviceanomalousprices.GetParams,
	afterID int64,
	limit int32,
) ([]serviceanomalousprices.AnomalousPrice, error) {
	query := buildQueryParams(params)
	rows, err := s.queries.ListAnomalousPricesExportBatch(ctx, db.ListAnomalousPricesExportBatchParams{
		AfterID: afterID, GoszakupSource: priceSourceGoszakup, EnstruSource: priceSourceEnstru,
		YearIds: query.YearIds, MonthIds: query.MonthIds, RegionIds: query.RegionIds,
		TradeMethodNames: query.TradeMethodNames, DeviationType: query.DeviationType,
		CustomerSearch: query.CustomerSearch, SupplierSearch: query.SupplierSearch,
		IDSearchID: query.IDSearchID, IDSearchText: query.IDSearchText, TruCode: query.TruCode,
		MinDeviation: query.MinDeviation, MaxDeviation: query.MaxDeviation,
		LimitCount: limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list anomalous prices export batch: %w", err)
	}
	items := make([]serviceanomalousprices.AnomalousPrice, 0, len(rows))
	for _, row := range rows {
		item, mapErr := mapAnomalousPrice(db.GetAnomalousPricesRow(row))
		if mapErr != nil {
			return nil, fmt.Errorf("map anomalous price export row: %w", mapErr)
		}
		items = append(items, item)
	}
	return items, nil
}

func (s *Repository) List(
	ctx context.Context,
	params serviceanomalousprices.GetParams,
) ([]serviceanomalousprices.AnomalousPrice, int, error) {
	const op = "anomalous_prices.Service.getAnomalousPrices"

	queryParams := buildQueryParams(params)

	rows, total, err := s.getAnomalousPricesRows(ctx, queryParams)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	results := make([]serviceanomalousprices.AnomalousPrice, 0, len(rows))
	for _, row := range rows {
		item, mapErr := mapAnomalousPrice(row)
		if mapErr != nil {
			return nil, 0, fmt.Errorf("%s: map anomalous price: %w", op, mapErr)
		}
		results = append(results, item)
	}

	return results, int(total), nil
}

func (s *Repository) getAnomalousPricesRows(
	ctx context.Context,
	queryParams db.GetAnomalousPricesParams,
) ([]db.GetAnomalousPricesRow, int64, error) {
	if isDefaultFastPath(queryParams) {
		return s.getDefaultAnomalousPricesRows(ctx, queryParams)
	}

	total, err := s.queries.CountAnomalousPrices(ctx, db.CountAnomalousPricesParams{
		YearIds: queryParams.YearIds, MonthIds: queryParams.MonthIds,
		RegionIds: queryParams.RegionIds, TradeMethodNames: queryParams.TradeMethodNames,
		DeviationType: queryParams.DeviationType, CustomerSearch: queryParams.CustomerSearch,
		CustomerBinSearch: queryParams.CustomerBinSearch,
		SupplierSearch:    queryParams.SupplierSearch, SupplierBinSearch: queryParams.SupplierBinSearch,
		IDSearchID: queryParams.IDSearchID, IDSearchText: queryParams.IDSearchText,
		ContractIDSearch: queryParams.ContractIDSearch, TruCode: queryParams.TruCode,
		MinDeviation: queryParams.MinDeviation, MaxDeviation: queryParams.MaxDeviation,
		GoszakupSource: priceSourceGoszakup, EnstruSource: priceSourceEnstru,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count anomalous prices: %w", err)
	}

	rows, err := s.queries.GetAnomalousPrices(ctx, queryParams)
	if err != nil {
		return nil, 0, fmt.Errorf("get anomalous prices: %w", err)
	}

	return rows, total, nil
}

func (s *Repository) getDefaultAnomalousPricesRows(
	ctx context.Context,
	params db.GetAnomalousPricesParams,
) ([]db.GetAnomalousPricesRow, int64, error) {
	yearID := params.YearIds[0]
	if len(params.RegionIds) == 0 {
		total, err := s.queries.CountAnomalousPricesByYear(ctx, yearID)
		if err != nil {
			return nil, 0, fmt.Errorf("count anomalous prices by year: %w", err)
		}
		rows, err := s.queries.GetAnomalousPricesByYear(ctx, db.GetAnomalousPricesByYearParams{
			YearID: yearID, LimitCount: params.LimitCount, OffsetCount: params.OffsetCount,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("get anomalous prices by year: %w", err)
		}
		items := make([]db.GetAnomalousPricesRow, len(rows))
		for i := range rows {
			items[i] = db.GetAnomalousPricesRow(rows[i])
		}
		return items, total, nil
	}

	regionID := params.RegionIds[0]
	if len(params.RegionIds) > 1 {
		countParams := db.CountAnomalousPricesByYearRegionsParams{
			YearID: yearID, RegionIds: params.RegionIds,
		}
		total, err := s.queries.CountAnomalousPricesByYearRegions(ctx, countParams)
		if err != nil {
			return nil, 0, fmt.Errorf("count anomalous prices by year and regions: %w", err)
		}
		rows, err := s.queries.GetAnomalousPricesByYearRegions(
			ctx,
			db.GetAnomalousPricesByYearRegionsParams{
				YearID: yearID, RegionIds: params.RegionIds,
				LimitCount: params.LimitCount, OffsetCount: params.OffsetCount,
			},
		)
		if err != nil {
			return nil, 0, fmt.Errorf("get anomalous prices by year and regions: %w", err)
		}
		items := make([]db.GetAnomalousPricesRow, len(rows))
		for i := range rows {
			items[i] = db.GetAnomalousPricesRow(rows[i])
		}
		return items, total, nil
	}

	countParams := db.CountAnomalousPricesByYearRegionParams{
		YearID: yearID, RegionID: regionID,
	}
	total, err := s.queries.CountAnomalousPricesByYearRegion(ctx, countParams)
	if err != nil {
		return nil, 0, fmt.Errorf("count anomalous prices by year and region: %w", err)
	}
	rows, err := s.queries.GetAnomalousPricesByYearRegion(
		ctx,
		db.GetAnomalousPricesByYearRegionParams{
			YearID: yearID, RegionID: regionID,
			LimitCount: params.LimitCount, OffsetCount: params.OffsetCount,
		},
	)
	if err != nil {
		return nil, 0, fmt.Errorf("get anomalous prices by year and region: %w", err)
	}
	items := make([]db.GetAnomalousPricesRow, len(rows))
	for i := range rows {
		items[i] = db.GetAnomalousPricesRow(rows[i])
	}
	return items, total, nil
}

func isDefaultFastPath(params db.GetAnomalousPricesParams) bool {
	return len(params.YearIds) == 1 &&
		len(params.MonthIds) == 0 && len(params.TradeMethodNames) == 0 &&
		params.DeviationType == nil && params.CustomerSearch == nil &&
		params.CustomerBinSearch == nil && params.SupplierSearch == nil &&
		params.SupplierBinSearch == nil && params.IDSearchID == nil &&
		params.IDSearchText == nil && params.ContractIDSearch == nil &&
		params.TruCode == nil && !params.MinDeviation.Valid && !params.MaxDeviation.Valid &&
		params.SortField == defaultDeviationSortField && !params.SortAsc
}

func (s *Repository) Comparison(
	ctx context.Context,
	id int64,
) (serviceanomalousprices.PriceComparison, error) {
	const op = "anomalous_prices.Service.getAnomalousPriceComparison"

	row, err := s.queries.GetAnomalousPriceComparison(
		ctx,
		db.GetAnomalousPriceComparisonParams{
			ID:             id,
			GoszakupSource: priceSourceGoszakup,
			EnstruSource:   priceSourceEnstru,
		},
	)
	if err != nil {
		return serviceanomalousprices.PriceComparison{}, fmt.Errorf("%s: query comparison: %w", op, err)
	}

	result := serviceanomalousprices.PriceComparison{
		Actual: serviceanomalousprices.PriceContract{
			ContractID:       row.ActualContractID,
			ContractPlanID:   row.ActualContractPlanID,
			CustomerBin:      row.ActualCustomerBin,
			SupplierBin:      row.ActualSupplierBin,
			RefEnstruCode:    row.ActualRefEnstruCode,
			RefUnitsCode:     row.ActualRefUnitsCode,
			RefEnstruName:    row.ActualRefEnstruName,
			Price:            row.ActualPrice,
			ComparedPrice:    new(row.ActualComparedPrice),
			ComparedTo:       row.ActualComparedTo,
			ComparedUnitCode: lo.EmptyableToPtr(row.ActualComparedUnitCode),
			Year:             int(row.ActualYear),
		},
		ComparedToSource:    row.SelectedSource,
		MedianPrice:         row.MedianPrice,
		DeviationPercentage: row.DeviationPercentage,
		ComparedTo:          row.ActualComparedTo,
	}

	if row.MedianContractID > 0 && row.MedianContractPlanID > 0 {
		result.Median = &serviceanomalousprices.PriceContract{
			ContractID:       row.MedianContractID,
			ContractPlanID:   row.MedianContractPlanID,
			CustomerBin:      row.MedianCustomerBin,
			SupplierBin:      row.MedianSupplierBin,
			RefEnstruCode:    row.MedianRefEnstruCode,
			RefUnitsCode:     row.MedianRefUnitsCode,
			RefEnstruName:    lo.EmptyableToPtr(row.MedianRefEnstruName),
			Price:            row.MedianContractPrice,
			ComparedPrice:    new(row.MedianContractPrice),
			ComparedUnitCode: lo.EmptyableToPtr(row.MedianRefUnitsCode),
			Year:             int(row.MedianYear),
		}
	}

	return result, nil
}

func (s *Repository) Process(
	ctx context.Context,
	threshold float64,
	minPrice float64,
	year *int,
) error {
	const op = "anomalous_prices.Service.ProcessAnomalousPricesForYear"

	retrier := retry.New(retry.Config{
		MaxRetries:    retry.DefaultMaxRetries,
		BaseDelay:     retry.DefaultBaseDelayMs,
		MaxDelay:      retry.DefaultMaxDelaySeconds,
		BackoffFactor: retry.DefaultBackoffFactor,
		OnRetry: func(n uint, err error) {
			logger.Warn(ctx, "Retrying process anomalous prices",
				slog.String("operation", op),
				"attempt", n,
				"error", err.Error(),
			)
		},
	})

	if err := retrier.Do(ctx, func(ctx context.Context) error {
		return s.processOnce(ctx, threshold, minPrice, year)
	}); err != nil {
		return fmt.Errorf("process anomalous prices: %w", err)
	}
	return nil
}

func (s *Repository) processOnce(
	ctx context.Context,
	threshold float64,
	minPrice float64,
	year *int,
) error {
	const op = "anomalous_prices.Service.processAnomalousPrices"

	start := time.Now()
	tx, err := s.txSource.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: begin anomalous prices transaction: %w", op, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	queries := s.queriesForTx(tx)
	if err = queries.SetAnomalousPricesStatementTimeout(ctx, anomalousPricesStatementTimeout); err != nil {
		return fmt.Errorf("%s: set anomalous prices statement timeout: %w", op, err)
	}

	var sqlcYear *int32
	if year != nil {
		sqlcYear = new(int32(*year))
	}

	err = queries.ProcessAnomalousPrices(ctx, db.ProcessAnomalousPricesParams{
		Year:      sqlcYear,
		MinPrice:  minPrice,
		Threshold: threshold,
	})
	if err != nil {
		return fmt.Errorf("%s: failed to process anomalous prices: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit anomalous prices transaction: %w", op, err)
	}

	logger.Info(ctx, "Processed anomalous prices",
		"op", op,
		"threshold", threshold,
		"min_price", minPrice,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return nil
}

func (s *Repository) AvailableYears(ctx context.Context) ([]int32, error) {
	years, err := s.queries.ListAvailableAnomalousPriceYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("list available anomalous price years: %w", err)
	}
	return years, nil
}

func (s *Repository) ListAnomalousPricesYears(ctx context.Context) ([]int, error) {
	const op = "anomalous_prices.Service.ListAnomalousPricesYears"

	rows, err := s.queries.ListAnomalousPricesYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: list anomalous years: %w", op, err)
	}

	years := make([]int, 0, len(rows))
	for _, year := range rows {
		years = append(years, int(year))
	}

	return years, nil
}

func (s *Repository) LastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "anomalous_prices.getLastUpdatedAt"

	analyticsUpdatedAt, err := s.queries.GetIndicatorAnalyticsLastUpdatedAt(
		ctx,
		anomalousPriceIndicator,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: analytics last updated: %w", op, err)
	}
	if value := sqlcutil.TimestamptzPtr(analyticsUpdatedAt); value != nil {
		return value, nil
	}

	updatedAt, err := s.queries.GetAnomalousPricesLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return sqlcutil.TimestamptzPtr(updatedAt), nil
}

func buildQueryParams(params serviceanomalousprices.GetParams) db.GetAnomalousPricesParams {
	page := max(params.Page, 1)
	limit := max(params.Limit, 1)

	queryParams := db.GetAnomalousPricesParams{
		GoszakupSource: priceSourceGoszakup, EnstruSource: priceSourceEnstru,
		YearIds: nonNilInt32s(params.Years), MonthIds: nonNilInt32s(params.Months),
		RegionIds: intSliceToInt32Slice(params.Regions), TradeMethodNames: nonNilStrings(params.TradeMethods),
		DeviationType: intPtrToInt32Ptr(params.DeviationType),
		TruCode:       lo.EmptyableToPtr(lo.FromPtr(params.TruCode)),
		SortField:     normalizeSortField(params.SortField),
		SortAsc:       params.SortOrder != nil && *params.SortOrder == "ASC",
		MinDeviation:  numeric(params.MinDeviation), MaxDeviation: numeric(params.MaxDeviation),
		LimitCount: int32(limit), OffsetCount: int32((page - 1) * limit),
		CustomerSearch: nil,
		SupplierSearch: nil,
		IDSearchID:     nil,
		IDSearchText:   nil,
	}
	if len(queryParams.YearIds) == 0 && params.Year != nil {
		queryParams.YearIds = []int32{int32(*params.Year)}
	}

	queryParams.CustomerSearch = lo.EmptyableToPtr(strings.TrimSpace(params.CustomerSearch))
	queryParams.CustomerBinSearch = lo.EmptyableToPtr(strings.TrimSpace(params.CustomerBIN))
	queryParams.SupplierSearch = lo.EmptyableToPtr(strings.TrimSpace(params.SupplierSearch))
	queryParams.SupplierBinSearch = lo.EmptyableToPtr(strings.TrimSpace(params.SupplierBIN))
	queryParams.ContractIDSearch = lo.EmptyableToPtr(strings.TrimSpace(params.ContractID))
	if search := strings.TrimSpace(params.IDSearch); search != "" {
		if id, err := strconv.ParseInt(search, 10, 64); err == nil {
			queryParams.IDSearchID = new(id)
		} else {
			queryParams.IDSearchText = lo.EmptyableToPtr(search)
		}
	}

	return queryParams
}

func normalizeSortField(sortField *string) string {
	supported := map[string]struct{}{
		defaultDeviationSortField:       {},
		"ENSTRU_DEVIATION_PERCENTAGE":   {},
		"GOSZAKUP_DEVIATION_PERCENTAGE": {},
		"ACTUAL_PRICE":                  {},
		"ENSTRU_MEDIAN_PRICE":           {},
		"GOSZAKUP_MEDIAN_PRICE":         {},
		"ID":                            {},
	}
	if sortField == nil {
		return defaultDeviationSortField
	}
	if _, ok := supported[*sortField]; ok {
		return *sortField
	}
	return defaultDeviationSortField
}

func mapAnomalousPrice(row db.GetAnomalousPricesRow) (serviceanomalousprices.AnomalousPrice, error) {
	comparedPrice, err := numericPtr(row.ComparedPrice)
	if err != nil {
		return serviceanomalousprices.AnomalousPrice{}, fmt.Errorf("compared price: %w", err)
	}
	enstruMedianPrice, err := numericPtr(row.EnstruMedianPrice)
	if err != nil {
		return serviceanomalousprices.AnomalousPrice{}, fmt.Errorf("enstru median price: %w", err)
	}
	enstruDeviationPct, err := numericPtr(row.EnstruDeviationPct)
	if err != nil {
		return serviceanomalousprices.AnomalousPrice{}, fmt.Errorf("enstru deviation pct: %w", err)
	}
	goszakupMedianPrice, err := numericPtr(row.GoszakupMedianPrice)
	if err != nil {
		return serviceanomalousprices.AnomalousPrice{}, fmt.Errorf("goszakup median price: %w", err)
	}
	goszakupDeviationPct, err := numericPtr(row.GoszakupDeviationPct)
	if err != nil {
		return serviceanomalousprices.AnomalousPrice{}, fmt.Errorf("goszakup deviation pct: %w", err)
	}

	return serviceanomalousprices.AnomalousPrice{
		ID:                   row.ID,
		ContractID:           row.ContractID,
		ContractPlanID:       row.ContractPlanID,
		RefEnstruCode:        row.RefEnstruCode,
		RefEnstruName:        row.RefEnstruName,
		RefUnitsCode:         row.RefUnitsCode,
		ActualPrice:          row.ActualPrice,
		ComparedPrice:        comparedPrice,
		ComparedUnitCode:     row.ComparedUnitCode,
		ComparedToSource:     row.ComparedToSource,
		ComparedTo:           row.ComparedTo,
		EnstruMedianPrice:    enstruMedianPrice,
		EnstruDeviationPct:   enstruDeviationPct,
		GoszakupMedianPrice:  goszakupMedianPrice,
		GoszakupDeviationPct: goszakupDeviationPct,
		CustomerBin:          row.CustomerBin,
		SupplierBin:          row.SupplierBin,
		RegionID:             int(row.RegionID),
		Year:                 int(row.Year),
	}, nil
}

func numericPtr(value pgtype.Numeric) (*float64, error) {
	if !value.Valid {
		return nil, nil
	}

	floatValue, err := value.Float64Value()
	if err != nil {
		return nil, err
	}
	if !floatValue.Valid {
		return nil, nil
	}

	return new(floatValue.Float64), nil
}

func numeric(value *float64) pgtype.Numeric {
	if value == nil {
		return pgtype.Numeric{}
	}

	var result pgtype.Numeric
	_ = result.Scan(strconv.FormatFloat(*value, 'f', -1, 64))
	return result
}

func intPtrToInt32Ptr(value *int) *int32 {
	if value == nil {
		return nil
	}
	return new(int32(*value))
}

func intSliceToInt32Slice(values []int) []int32 {
	if len(values) == 0 {
		return []int32{}
	}
	return lo.Map(values, func(value int, _ int) int32 {
		return int32(value)
	})
}

func nonNilInt32s(values []int32) []int32 {
	if values == nil {
		return []int32{}
	}
	return values
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
