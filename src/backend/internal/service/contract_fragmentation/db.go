package contractfragmentation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

const (
	errMissingQueries = "contract_fragmentation.Service: database queries are not configured"
)

func fragmentationFaktTradeNames() []string {
	return []string{
		"Из одного источника путем прямого заключения договора",
		"Из одного источника путем прямого заключения договора (не ГЗ)",
		"Из одного источника путем прямого заключения договора по питанию обучающихся",
	}
}

func (s *Service) getContractFragmentations(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractFragmentation, error) {
	const op = "contract_fragmentation.Service.getContractFragmentations"

	if s.queries == nil {
		return nil, errors.New(errMissingQueries)
	}

	params := buildContractFragmentationsParams(filter)

	if filter.IsFetchAll {
		rows, err := s.queries.GetContractFragmentationsAll(
			ctx,
			db.GetContractFragmentationsAllParams{
				Status:          params.Status,
				Year:            params.Year,
				RegionIds:       params.RegionIds,
				TradeMethodName: params.TradeMethodName,
				TruCode:         params.TruCode,
				CustomerSearch:  params.CustomerSearch,
				SupplierSearch:  params.SupplierSearch,
				IDSearch:        params.IDSearch,
			},
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return mapContractFragmentationsAll(rows)
	}

	if isContractFragmentationDefaultSort(filter.SortCriteria) {
		return s.getContractFragmentationsDefaultSort(ctx, filter)
	}

	rows, err := s.queries.GetContractFragmentations(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return mapContractFragmentations(rows)
}

func (s *Service) getContractFragmentationsDefaultSort(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractFragmentation, error) {
	const op = "contract_fragmentation.Service.getContractFragmentationsDefaultSort"

	if s.queries == nil {
		return nil, errors.New(errMissingQueries)
	}

	params := buildContractFragmentationsDefaultSortParams(filter)
	rows, err := s.queries.GetContractFragmentationsDefaultSort(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return mapContractFragmentationsDefaultSort(rows)
}

func (s *Service) getDefaultContractFragmentations(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractFragmentation, int, error) {
	const op = "contract_fragmentation.Service.getDefaultContractFragmentations"

	rows, err := s.pool.Query(ctx, `
		SELECT
			cf.id,
			cf.customer_bin,
			cf.supplier_bin,
			cf.ref_enstru_code,
			cf.ref_enstru_name,
			cf.ref_enstru_desc,
			cf.ref_enstru_extra_desc,
			cf.fakt_trade_name,
			cf.region_id,
			cf.year,
			cf.month_start,
			cf.month_end,
			cf.total_sum,
			cf.avg_month_sum,
			cf.months_count,
			cf.contract_count,
			cf.month_sums,
			cf.status,
			cf.reason,
			cf.assigned_to,
			cf.assigned_at,
			u.name AS assigned_to_name,
			COALESCE(cf.contracts, '[]'::jsonb) AS contracts,
			COUNT(*) OVER()::bigint AS total_count
		FROM indicators.contract_fragmentation cf
		LEFT JOIN users u ON cf.assigned_to = u.username
		WHERE cf.hidden = false
			AND cf.status = $1
			AND cf.year = $2
			AND (cardinality($3::int[]) = 0 OR cf.region_id = ANY($3::int[]))
		ORDER BY cf.has_invalid_bins ASC, cf.total_sum DESC, cf.id ASC
		LIMIT $4
		OFFSET $5
	`, filter.Status, filter.Year, filter.Regions.ToInt32s(), filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: query default contract fragmentations: %w", op, err)
	}
	defer rows.Close()

	items := make([]analysis.ContractFragmentation, 0, filter.Limit)
	var total int64
	for rows.Next() {
		var (
			row           db.GetContractFragmentationsDefaultSortRow
			contractsJSON []byte
		)
		if scanErr := rows.Scan(
			&row.ID,
			&row.CustomerBin,
			&row.SupplierBin,
			&row.RefEnstruCode,
			&row.RefEnstruName,
			&row.RefEnstruDesc,
			&row.RefEnstruExtraDesc,
			&row.FaktTradeName,
			&row.RegionID,
			&row.Year,
			&row.MonthStart,
			&row.MonthEnd,
			&row.TotalSum,
			&row.AvgMonthSum,
			&row.MonthsCount,
			&row.ContractCount,
			&row.MonthSums,
			&row.Status,
			&row.Reason,
			&row.AssignedTo,
			&row.AssignedAt,
			&row.AssignedToName,
			&contractsJSON,
			&total,
		); scanErr != nil {
			return nil, 0, fmt.Errorf("%s: scan default contract fragmentation: %w", op, scanErr)
		}

		item, mapErr := mapContractFragmentation(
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
			row.Status,
			row.Reason,
			row.AssignedTo,
			row.AssignedAt,
			row.AssignedToName,
		)
		if mapErr != nil {
			return nil, 0, fmt.Errorf("%s: map default contract fragmentation: %w", op, mapErr)
		}
		if unmarshalErr := json.Unmarshal(contractsJSON, &item.Contracts); unmarshalErr != nil {
			return nil, 0, fmt.Errorf("%s: unmarshal contract list: %w", op, unmarshalErr)
		}
		items = append(items, item)
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, 0, fmt.Errorf("%s: iterate default contract fragmentations: %w", op, rowsErr)
	}

	return items, int(total), nil
}

func (s *Service) getTotalContractFragmentationsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "contract_fragmentation.Service.getTotalContractFragmentationsCount"

	if s.queries == nil {
		return 0, errors.New(errMissingQueries)
	}

	count, err := s.queries.CountContractFragmentations(ctx, db.CountContractFragmentationsParams{
		Status:          lo.EmptyableToPtr(filter.Status),
		Year:            lo.EmptyableToPtr(filter.Year),
		RegionIds:       filter.Regions.ToInt32s(),
		TradeMethodName: lo.EmptyableToPtr(filter.FaktTradeMethod),
		TruCode:         lo.EmptyableToPtr(filter.TruCode),
		CustomerSearch:  lo.EmptyableToPtr(filter.SearchText.Customer),
		SupplierSearch:  lo.EmptyableToPtr(filter.SearchText.Supplier),
		IDSearch:        lo.EmptyableToPtr(filter.SearchText.ID),
	})
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return count, nil
}

func (s *Service) getContractFragmentationContracts(
	ctx context.Context,
	ids []int64,
	minSum float64,
	maxSum float64,
) (map[int64][]analysis.ContractFragmentationContract, error) {
	const op = "contract_fragmentation.Service.getContractFragmentationContracts"

	if len(ids) == 0 {
		return map[int64][]analysis.ContractFragmentationContract{}, nil
	}
	if s.queries == nil {
		return nil, errors.New(errMissingQueries)
	}

	_ = minSum
	_ = maxSum

	rows, err := s.queries.ListContractFragmentationContracts(ctx, ids)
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

func (s *Service) getAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "contract_fragmentation.Service.getAvailableYears"

	if s.queries == nil {
		return nil, errors.New(errMissingQueries)
	}

	years, err := s.queries.GetAvailableYearsContractFragmentation(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return years, nil
}

func (s *Service) getAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	const op = "contract_fragmentation.Service.getAvailableFaktTradeMethods"

	if s.queries == nil {
		return nil, errors.New(errMissingQueries)
	}

	methods, err := s.queries.GetAvailableTradeMethodsContractFragmentation(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return methods, nil
}

func (s *Service) getLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "contract_fragmentation.Service.getLastUpdatedAt"

	if s.pool != nil {
		var analyticsUpdatedAt *time.Time
		if err := s.pool.QueryRow(ctx, `
			SELECT MAX(updated_at)::timestamptz
			FROM analytics_indicators_by_year
			WHERE indicator = 'CONTRACT_FRAGMENTATION'
		`).Scan(&analyticsUpdatedAt); err != nil {
			return nil, fmt.Errorf("%s: analytics last updated: %w", op, err)
		}
		if analyticsUpdatedAt != nil {
			return analyticsUpdatedAt, nil
		}
	}

	updatedAt, err := s.queries.GetContractFragmentationLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return sqlcutil.TimestamptzPtr(updatedAt), nil
}

func (s *Service) getLastProcessedID(ctx context.Context, entityType string) (int64, error) {
	const op = "contract_fragmentation.Service.getLastProcessedID"

	if s.queries == nil {
		return 0, errors.New(errMissingQueries)
	}

	lastID, err := s.queries.GetLastProcessedID(ctx, entityType)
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

func (s *Service) updateLastProcessedID(ctx context.Context, entityType string, id int64) error {
	const op = "contract_fragmentation.Service.updateLastProcessedID"

	if s.queries == nil {
		return errors.New(errMissingQueries)
	}

	err := s.queries.UpsertLastProcessedID(ctx, db.UpsertLastProcessedIDParams{
		EntityType:      entityType,
		LastProcessedID: &id,
	})
	if err != nil {
		return fmt.Errorf("%s: update last processed id: %w", op, err)
	}

	return nil
}

func (s *Service) getMaxContractID(ctx context.Context) (int64, error) {
	const op = "contract_fragmentation.Service.getMaxContractID"

	if s.queries == nil {
		return 0, errors.New(errMissingQueries)
	}

	maxID, err := s.queries.GetMaxContractID(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: get max contract id: %w", op, err)
	}

	return maxID, nil
}

func (s *Service) processContractFragmentations(
	ctx context.Context,
	monthRange int,
	minSum float64,
	maxSum float64,
) error {
	const op = "contract_fragmentation.Service.processContractFragmentations"

	if s.queries == nil {
		return errors.New(errMissingQueries)
	}

	start := time.Now()
	result, err := s.queries.ProcessContractFragmentations(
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

func (s *Service) updateContractFragmentation(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "contract_fragmentation.Service.updateContractFragmentation"

	if s.queries == nil {
		return errors.New(errMissingQueries)
	}

	err := s.queries.UpdateContractFragmentationStatus(
		ctx,
		db.UpdateContractFragmentationStatusParams{
			Status:           int32(updateRequest.Status),
			IndicatorID:      updateRequest.IndicatorID,
			Indicator:        int32(updateRequest.Indicator),
			Login:            updateRequest.Login,
			CreatedAt:        pgtype.Timestamptz{Time: updateRequest.CreatedAt, Valid: true},
			Reason:           updateRequest.Reason,
			InProgressStatus: int32(common.InProgress),
			AssignedTo:       updateRequest.AssignedTo,
			InReviewStatus:   int32(common.InReview),
		},
	)
	if err != nil {
		return fmt.Errorf(
			"%s: update contract_fragmentation and insert indicator_event: %w",
			op,
			err,
		)
	}

	return nil
}

func buildContractFragmentationsParams(
	filter export.GetIndicatorFilter,
) db.GetContractFragmentationsParams {
	sortField, sortAsc := sqlcutil.SelectSort(filter.SortCriteria, map[string]string{
		"id":             "id",
		"customer_bin":   "customer_bin",
		"supplier_bin":   "supplier_bin",
		"status":         "status",
		"total_sum":      "total_sum",
		"months_count":   "months_count",
		"contract_count": "contract_count",
	})

	return db.GetContractFragmentationsParams{
		Status:          lo.EmptyableToPtr(filter.Status),
		Year:            lo.EmptyableToPtr(filter.Year),
		RegionIds:       filter.Regions.ToInt32s(),
		TradeMethodName: lo.EmptyableToPtr(filter.FaktTradeMethod),
		TruCode:         lo.EmptyableToPtr(filter.TruCode),
		CustomerSearch:  lo.EmptyableToPtr(filter.SearchText.Customer),
		SupplierSearch:  lo.EmptyableToPtr(filter.SearchText.Supplier),
		IDSearch:        lo.EmptyableToPtr(filter.SearchText.ID),
		SortField:       sortField,
		SortAsc:         sortAsc,
		OffsetCount:     filter.Offset,
		LimitCount:      filter.Limit,
	}
}

func buildContractFragmentationsDefaultSortParams(
	filter export.GetIndicatorFilter,
) db.GetContractFragmentationsDefaultSortParams {
	var (
		idSearchID   *int64
		idSearchText *string
	)
	if filter.SearchText.ID != "" {
		id, err := strconv.ParseInt(strings.TrimSpace(filter.SearchText.ID), 10, 64)
		if err == nil {
			idSearchID = &id
		} else {
			idSearchText = &filter.SearchText.ID
		}
	}

	return db.GetContractFragmentationsDefaultSortParams{
		Status:          lo.EmptyableToPtr(filter.Status),
		Year:            lo.EmptyableToPtr(filter.Year),
		RegionIds:       filter.Regions.ToInt32s(),
		TradeMethodName: lo.EmptyableToPtr(filter.FaktTradeMethod),
		TruCode:         lo.EmptyableToPtr(filter.TruCode),
		CustomerSearch:  lo.EmptyableToPtr(filter.SearchText.Customer),
		SupplierSearch:  lo.EmptyableToPtr(filter.SearchText.Supplier),
		IDSearchID:      idSearchID,
		IDSearchText:    idSearchText,
		OffsetCount:     filter.Offset,
		LimitCount:      filter.Limit,
	}
}

func isContractFragmentationDefaultSort(criteria []string) bool {
	if len(criteria) != 2 {
		return false
	}
	return strings.Contains(criteria[0], "cf.has_invalid_bins") &&
		strings.Contains(criteria[1], "cf.total_sum")
}

func isDefaultContractFragmentationList(filter export.GetIndicatorFilter) bool {
	return !filter.IsFetchAll &&
		filter.Status != 0 &&
		filter.Year != 0 &&
		filter.FaktTradeMethod == "" &&
		filter.TruCode == "" &&
		filter.SearchText.IsEmpty() &&
		isContractFragmentationDefaultSort(filter.SortCriteria)
}

func mapContractFragmentations(
	rows []db.GetContractFragmentationsRow,
) ([]analysis.ContractFragmentation, error) {
	items := make([]analysis.ContractFragmentation, 0, len(rows))
	for _, row := range rows {
		item, err := mapContractFragmentation(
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
			row.Status,
			row.Reason,
			row.AssignedTo,
			row.AssignedAt,
			row.AssignedToName,
		)
		if err != nil {
			return nil, fmt.Errorf("map contract fragmentation %d: %w", row.ID, err)
		}
		items = append(items, item)
	}
	return items, nil
}

func mapContractFragmentationsDefaultSort(
	rows []db.GetContractFragmentationsDefaultSortRow,
) ([]analysis.ContractFragmentation, error) {
	items := make([]analysis.ContractFragmentation, 0, len(rows))
	for _, row := range rows {
		item, err := mapContractFragmentation(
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
			row.Status,
			row.Reason,
			row.AssignedTo,
			row.AssignedAt,
			row.AssignedToName,
		)
		if err != nil {
			return nil, fmt.Errorf("map contract fragmentation %d: %w", row.ID, err)
		}
		items = append(items, item)
	}
	return items, nil
}

func mapContractFragmentationsAll(
	rows []db.GetContractFragmentationsAllRow,
) ([]analysis.ContractFragmentation, error) {
	items := make([]analysis.ContractFragmentation, 0, len(rows))
	for _, row := range rows {
		item, err := mapContractFragmentation(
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
			row.Status,
			row.Reason,
			row.AssignedTo,
			row.AssignedAt,
			row.AssignedToName,
		)
		if err != nil {
			return nil, fmt.Errorf("map contract fragmentation %d: %w", row.ID, err)
		}
		items = append(items, item)
	}
	return items, nil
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
	status int32,
	reason *string,
	assignedTo *string,
	assignedAt pgtype.Timestamptz,
	assignedToName *string,
) (analysis.ContractFragmentation, error) {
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
		Status:             common.IndicatorStatus(status),
		Reason:             reason,
		AssignedTo:         assignedTo,
		AssignedAt:         sqlcutil.TimestamptzPtr(assignedAt),
		AssignedToName:     assignedToName,
	}, nil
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
