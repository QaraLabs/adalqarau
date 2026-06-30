package anomalousprices

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

const (
	indicatorAnomalousPrices = 8
	anomalousPricesJobName   = "process_anomalous_prices"

	defaultDeviationSortField = "DEVIATION_PERCENTAGE"

	searchVariantCustomer = "CUSTOMER"
	searchVariantSupplier = "SUPPLIER"
	searchVariantID       = "ID"
)

func (s *Service) getAnomalousPrices(
	ctx context.Context,
	params GetParams,
) ([]AnomalousPrice, int, error) {
	const op = "anomalous_prices.Service.getAnomalousPrices"

	queryParams := buildQueryParams(params)

	rows, total, err := s.getAnomalousPricesRows(ctx, queryParams)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	results := make([]AnomalousPrice, 0, len(rows))
	for _, row := range rows {
		item, mapErr := mapAnomalousPrice(row)
		if mapErr != nil {
			return nil, 0, fmt.Errorf("%s: map anomalous price: %w", op, mapErr)
		}
		results = append(results, item)
	}

	return results, int(total), nil
}

func (s *Service) getAnomalousPricesRows(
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

func (s *Service) getDefaultAnomalousPricesRows(
	ctx context.Context,
	params db.GetAnomalousPricesParams,
) ([]db.GetAnomalousPricesRow, int64, error) {
	countSQL := `
		SELECT COUNT(*)
		FROM indicators.anomalous_prices
		WHERE hidden = false
			AND status = $1
			AND year = $2
			AND (cardinality($3::int[]) = 0 OR region_id = ANY($3::int[]))
			AND ($4::numeric IS NULL OR COALESCE(
				CASE compared_to_source
					WHEN 'goszakup' THEN goszakup_deviation_pct
					WHEN 'enstru' THEN enstru_deviation_pct
					ELSE COALESCE(goszakup_deviation_pct, enstru_deviation_pct)
				END,
				0
			) <= $4::numeric)
	`
	listSQL := `
		SELECT
			ap.id,
			ap.contract_id,
			ap.contract_plan_id,
			ap.ref_enstru_code,
			ap.ref_enstru_name,
			ap.ref_units_code,
			ap.actual_price,
			ap.compared_price,
			ap.enstru_median_price,
			ap.enstru_deviation_pct,
			ap.goszakup_median_price,
			ap.goszakup_deviation_pct,
			ap.compared_unit_code,
			ap.compared_to_source,
			ap.compared_to,
			ap.customer_bin,
			ap.supplier_bin,
			ap.region_id,
			ap.year,
			ap.status,
			ap.reason,
			ap.assigned_to,
			u.name AS assigned_to_name
		FROM indicators.anomalous_prices ap
		LEFT JOIN users u ON ap.assigned_to = u.username
		WHERE ap.hidden = false
			AND ap.status = $1
			AND ap.year = $2
			AND (cardinality($3::int[]) = 0 OR ap.region_id = ANY($3::int[]))
			AND ($6::numeric IS NULL OR COALESCE(
				CASE ap.compared_to_source
					WHEN 'goszakup' THEN ap.goszakup_deviation_pct
					WHEN 'enstru' THEN ap.enstru_deviation_pct
					ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
				END,
				0
			) <= $6::numeric)
		ORDER BY
			CASE ap.compared_to_source
				WHEN 'goszakup' THEN ap.goszakup_deviation_pct
				WHEN 'enstru' THEN ap.enstru_deviation_pct
				ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
			END DESC NULLS LAST
		LIMIT $4
		OFFSET $5
	`

	batch := &pgx.Batch{}
	batch.Queue(
		countSQL,
		*params.Status,
		*params.Year,
		params.RegionIds,
		params.ExtremeDeviationThreshold,
	)
	batch.Queue(
		listSQL,
		*params.Status,
		*params.Year,
		params.RegionIds,
		params.LimitCount,
		params.OffsetCount,
		params.ExtremeDeviationThreshold,
	)
	results := s.pool.SendBatch(ctx, batch)
	defer results.Close()

	var total int64
	if err := results.QueryRow().Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count default anomalous prices: %w", err)
	}

	rows, err := results.Query()
	if err != nil {
		return nil, 0, fmt.Errorf("get default anomalous prices: %w", err)
	}
	defer rows.Close()

	items := make([]db.GetAnomalousPricesRow, 0, params.LimitCount)
	for rows.Next() {
		var item db.GetAnomalousPricesRow
		if err = rows.Scan(
			&item.ID,
			&item.ContractID,
			&item.ContractPlanID,
			&item.RefEnstruCode,
			&item.RefEnstruName,
			&item.RefUnitsCode,
			&item.ActualPrice,
			&item.ComparedPrice,
			&item.EnstruMedianPrice,
			&item.EnstruDeviationPct,
			&item.GoszakupMedianPrice,
			&item.GoszakupDeviationPct,
			&item.ComparedUnitCode,
			&item.ComparedToSource,
			&item.ComparedTo,
			&item.CustomerBin,
			&item.SupplierBin,
			&item.RegionID,
			&item.Year,
			&item.Status,
			&item.Reason,
			&item.AssignedTo,
			&item.AssignedToName,
		); err != nil {
			return nil, 0, fmt.Errorf("scan default anomalous price: %w", err)
		}
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate default anomalous prices: %w", err)
	}

	return items, total, nil
}

func (s *Service) updateStatus(
	ctx context.Context,
	id int64,
	status int,
	reason *string,
	username string,
) error {
	const op = "anomalous_prices.Service.updateStatus"

	err := s.queries.UpdateAnomalousPriceStatus(ctx, db.UpdateAnomalousPriceStatusParams{
		Indicator: indicatorAnomalousPrices,
		ID:        id,
		Status:    int32(status),
		Username:  username,
		Reason:    reason,
		ReasonSet: reason != nil,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) getAnomalousPriceComparison(
	ctx context.Context,
	id int64,
) (PriceComparison, error) {
	const op = "anomalous_prices.Service.getAnomalousPriceComparison"

	row, err := s.queries.GetAnomalousPriceComparison(ctx, id)
	if err != nil {
		return PriceComparison{}, fmt.Errorf("%s: query comparison: %w", op, err)
	}

	result := PriceComparison{
		Actual: PriceContract{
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
		result.Median = &PriceContract{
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

func (s *Service) processAnomalousPrices(
	ctx context.Context,
	threshold float64,
	minPrice float64,
	year *int,
) error {
	const op = "anomalous_prices.Service.processAnomalousPrices"

	start := time.Now()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: begin anomalous prices transaction: %w", op, err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	queries := s.queries.WithTx(tx)
	if err = queries.SetAnomalousPricesStatementTimeout(ctx); err != nil {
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

func (s *Service) ListAnomalousPricesYears(ctx context.Context) ([]int, error) {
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

func (s *Service) getLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "anomalous_prices.getLastUpdatedAt"

	var analyticsUpdatedAt *time.Time
	if err := s.pool.QueryRow(ctx, `
		SELECT MAX(updated_at)::timestamptz
		FROM analytics_indicators_by_year
		WHERE indicator = 'ANOMALOUS_PRICES'
	`).Scan(&analyticsUpdatedAt); err != nil {
		return nil, fmt.Errorf("%s: analytics last updated: %w", op, err)
	}
	if analyticsUpdatedAt != nil {
		return analyticsUpdatedAt, nil
	}

	updatedAt, err := s.queries.GetAnomalousPricesLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return sqlcutil.TimestamptzPtr(updatedAt), nil
}

func buildQueryParams(params GetParams) db.GetAnomalousPricesParams {
	page := max(params.Page, 1)
	limit := max(params.Limit, 1)

	queryParams := db.GetAnomalousPricesParams{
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

func mapAnomalousPrice(row db.GetAnomalousPricesRow) (AnomalousPrice, error) {
	comparedPrice, err := numericPtr(row.ComparedPrice)
	if err != nil {
		return AnomalousPrice{}, fmt.Errorf("compared price: %w", err)
	}
	enstruMedianPrice, err := numericPtr(row.EnstruMedianPrice)
	if err != nil {
		return AnomalousPrice{}, fmt.Errorf("enstru median price: %w", err)
	}
	enstruDeviationPct, err := numericPtr(row.EnstruDeviationPct)
	if err != nil {
		return AnomalousPrice{}, fmt.Errorf("enstru deviation pct: %w", err)
	}
	goszakupMedianPrice, err := numericPtr(row.GoszakupMedianPrice)
	if err != nil {
		return AnomalousPrice{}, fmt.Errorf("goszakup median price: %w", err)
	}
	goszakupDeviationPct, err := numericPtr(row.GoszakupDeviationPct)
	if err != nil {
		return AnomalousPrice{}, fmt.Errorf("goszakup deviation pct: %w", err)
	}

	return AnomalousPrice{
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
