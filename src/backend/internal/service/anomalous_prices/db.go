package anomalousprices

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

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

	total, err := s.queries.CountAnomalousPrices(ctx, db.CountAnomalousPricesParams{
		Status:         queryParams.Status,
		Year:           queryParams.Year,
		RegionIds:      queryParams.RegionIds,
		DeviationType:  queryParams.DeviationType,
		CustomerSearch: queryParams.CustomerSearch,
		SupplierSearch: queryParams.SupplierSearch,
		IDSearchID:     queryParams.IDSearchID,
		IDSearchText:   queryParams.IDSearchText,
		TruCode:        queryParams.TruCode,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("%s: count anomalous prices: %w", op, err)
	}

	rows, err := s.queries.GetAnomalousPrices(ctx, queryParams)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: get anomalous prices: %w", op, err)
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
		Status:         intPtrToInt32Ptr(params.Status),
		Year:           intPtrToInt32Ptr(params.Year),
		RegionIds:      intSliceToInt32Slice(params.Regions),
		DeviationType:  intPtrToInt32Ptr(params.DeviationType),
		TruCode:        lo.EmptyableToPtr(lo.FromPtr(params.TruCode)),
		SortField:      normalizeSortField(params.SortField),
		SortAsc:        params.SortOrder != nil && *params.SortOrder == "ASC",
		LimitCount:     int32(limit),
		OffsetCount:    int32((page - 1) * limit),
		CustomerSearch: nil,
		SupplierSearch: nil,
		IDSearchID:     nil,
		IDSearchText:   nil,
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
