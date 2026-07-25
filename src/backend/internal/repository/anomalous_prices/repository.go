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
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	serviceanomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/retry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

const (
	indicatorAnomalousPrices = 8
	anomalousPricesJobName   = "process_anomalous_prices"

	defaultDeviationSortField = "DEVIATION_PERCENTAGE"

	searchVariantCustomer = "CUSTOMER"
	searchVariantSupplier = "SUPPLIER"
	searchVariantID       = "ID"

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
		Status: query.Status, Year: query.Year, RegionIds: query.RegionIds,
		CustomerSearch: query.CustomerSearch, SupplierSearch: query.SupplierSearch,
		IDSearchID: query.IDSearchID, IDSearchText: query.IDSearchText, TruCode: query.TruCode,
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
	if isDefaultAnomalousPricesList(queryParams) {
		rows, total, err := s.getDefaultAnomalousPricesRows(ctx, queryParams)
		if err == nil {
			return rows, total, nil
		}
		return nil, 0, err
	}

	total, err := s.queries.CountAnomalousPrices(ctx, db.CountAnomalousPricesParams{
		Status:                    queryParams.Status,
		Year:                      queryParams.Year,
		RegionIds:                 queryParams.RegionIds,
		DeviationType:             queryParams.DeviationType,
		CustomerSearch:            queryParams.CustomerSearch,
		SupplierSearch:            queryParams.SupplierSearch,
		IDSearchID:                queryParams.IDSearchID,
		IDSearchText:              queryParams.IDSearchText,
		TruCode:                   queryParams.TruCode,
		ExtremeDeviationThreshold: queryParams.ExtremeDeviationThreshold,
		GoszakupSource:            priceSourceGoszakup,
		EnstruSource:              priceSourceEnstru,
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

func isDefaultAnomalousPricesList(params db.GetAnomalousPricesParams) bool {
	return params.Status != nil &&
		params.Year != nil &&
		(params.DeviationType == nil || *params.DeviationType == 0) &&
		params.CustomerSearch == nil &&
		params.SupplierSearch == nil &&
		params.IDSearchID == nil &&
		params.IDSearchText == nil &&
		params.TruCode == nil &&
		params.SortField == defaultDeviationSortField &&
		!params.SortAsc
}

func (s *Repository) getDefaultAnomalousPricesRows(
	ctx context.Context,
	params db.GetAnomalousPricesParams,
) ([]db.GetAnomalousPricesRow, int64, error) {
	countParams := db.CountDefaultAnomalousPricesParams{
		Status:                    *params.Status,
		Year:                      *params.Year,
		RegionIds:                 params.RegionIds,
		ExtremeDeviationThreshold: params.ExtremeDeviationThreshold,
		GoszakupSource:            priceSourceGoszakup,
		EnstruSource:              priceSourceEnstru,
	}
	total, err := s.queries.CountDefaultAnomalousPrices(ctx, countParams)
	if err != nil {
		return nil, 0, fmt.Errorf("count default anomalous prices: %w", err)
	}

	rows, err := s.queries.ListDefaultAnomalousPrices(ctx, db.ListDefaultAnomalousPricesParams{
		Status:                    *params.Status,
		Year:                      *params.Year,
		RegionIds:                 params.RegionIds,
		ExtremeDeviationThreshold: params.ExtremeDeviationThreshold,
		GoszakupSource:            priceSourceGoszakup,
		EnstruSource:              priceSourceEnstru,
		LimitCount:                params.LimitCount,
		OffsetCount:               params.OffsetCount,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("get default anomalous prices: %w", err)
	}

	items := make([]db.GetAnomalousPricesRow, 0, len(rows))
	for _, row := range rows {
		items = append(items, db.GetAnomalousPricesRow(row))
	}
	return items, total, nil
}

func (s *Repository) UpdateStatus(ctx context.Context, request common.UpdateRequest) error {
	const op = "anomalous_prices.Service.updateStatus"

	err := s.queries.UpdateAnomalousPriceStatus(ctx, db.UpdateAnomalousPriceStatusParams{
		Indicator: indicatorAnomalousPrices,
		ID:        request.IndicatorID,
		Status:    int32(request.Status),
		Username:  request.Login,
		Reason:    request.Reason,
		ReasonSet: request.Reason != nil,
		E2eRunID:  context_info.E2ERunIDPtr(ctx),
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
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
			ComparedPrice:    lo.ToPtr(row.ActualComparedPrice),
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
			ComparedPrice:    lo.ToPtr(row.MedianContractPrice),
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
		sqlcYear = lo.ToPtr(int32(*year))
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

func (s *Repository) DeleteResponseCache(ctx context.Context) error {
	return s.queries.DeleteIndicatorResponseCacheByIndicator(ctx, "anomalous_prices")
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
		GoszakupSource:            priceSourceGoszakup,
		EnstruSource:              priceSourceEnstru,
		Status:                    intPtrToInt32Ptr(params.Status),
		Year:                      intPtrToInt32Ptr(params.Year),
		RegionIds:                 intSliceToInt32Slice(params.Regions),
		DeviationType:             intPtrToInt32Ptr(params.DeviationType),
		TruCode:                   lo.EmptyableToPtr(lo.FromPtr(params.TruCode)),
		SortField:                 normalizeSortField(params.SortField),
		SortAsc:                   params.SortOrder != nil && *params.SortOrder == "ASC",
		ExtremeDeviationThreshold: numeric(params.ExtremeDeviationThreshold),
		LimitCount:                int32(limit),
		OffsetCount:               int32((page - 1) * limit),
		CustomerSearch:            nil,
		SupplierSearch:            nil,
		IDSearchID:                nil,
		IDSearchText:              nil,
	}

	search := strings.TrimSpace(lo.FromPtr(params.Search))
	if search == "" {
		return queryParams
	}

	switch lo.FromPtr(params.SearchVariant) {
	case searchVariantCustomer:
		queryParams.CustomerSearch = lo.EmptyableToPtr(search)
	case searchVariantSupplier:
		queryParams.SupplierSearch = lo.EmptyableToPtr(search)
	case searchVariantID:
		if id, err := strconv.ParseInt(search, 10, 64); err == nil {
			queryParams.IDSearchID = lo.ToPtr(id)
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
		Status:               int(row.Status),
		Reason:               row.Reason,
		AssignedTo:           row.AssignedTo,
		AssignedToName:       row.AssignedToName,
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

	return lo.ToPtr(floatValue.Float64), nil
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
	return lo.ToPtr(int32(*value))
}

func intSliceToInt32Slice(values []int) []int32 {
	if len(values) == 0 {
		return nil
	}
	return lo.Map(values, func(value int, _ int) int32 {
		return int32(value)
	})
}
