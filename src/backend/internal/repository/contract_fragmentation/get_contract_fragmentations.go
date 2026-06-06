package contract_fragmentation

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/repository/sqlcutil"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"
)

func (r *Repository) GetContractFragmentations(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractFragmentation, error) {
	const op = "contract_fragmentation.Repository.GetContractFragmentations"

	params := buildContractFragmentationsParams(filter)

	if filter.IsFetchAll {
		rows, err := r.queries.GetContractFragmentationsAll(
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
		return r.getContractFragmentationsDefaultSort(ctx, filter)
	}

	rows, err := r.queries.GetContractFragmentations(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return mapContractFragmentations(rows)
}

func (r *Repository) getContractFragmentationsDefaultSort(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractFragmentation, error) {
	const op = "contract_fragmentation.Repository.getContractFragmentationsDefaultSort"

	query, args := buildContractFragmentationsDefaultSortQuery(filter)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	items := make([]analysis.ContractFragmentation, 0, filter.Limit)
	for rows.Next() {
		var (
			id                 int64
			customerBin        string
			supplierBin        string
			refEnstruCode      string
			refEnstruName      *string
			refEnstruDesc      *string
			refEnstruExtraDesc *string
			faktTradeName      string
			regionID           int32
			year               int32
			monthStart         int32
			monthEnd           int32
			totalSum           float64
			avgMonthSum        float64
			monthsCount        int32
			contractCount      int32
			monthSumsRaw       []byte
			status             int32
			reason             *string
			assignedTo         *string
			assignedAt         pgtype.Timestamptz
			assignedToName     *string
		)

		if err = rows.Scan(
			&id,
			&customerBin,
			&supplierBin,
			&refEnstruCode,
			&refEnstruName,
			&refEnstruDesc,
			&refEnstruExtraDesc,
			&faktTradeName,
			&regionID,
			&year,
			&monthStart,
			&monthEnd,
			&totalSum,
			&avgMonthSum,
			&monthsCount,
			&contractCount,
			&monthSumsRaw,
			&status,
			&reason,
			&assignedTo,
			&assignedAt,
			&assignedToName,
		); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		var item analysis.ContractFragmentation
		item, err = mapContractFragmentation(
			id,
			customerBin,
			supplierBin,
			refEnstruCode,
			refEnstruName,
			refEnstruDesc,
			refEnstruExtraDesc,
			faktTradeName,
			regionID,
			year,
			monthStart,
			monthEnd,
			totalSum,
			avgMonthSum,
			monthsCount,
			contractCount,
			monthSumsRaw,
			status,
			reason,
			assignedTo,
			assignedAt,
			assignedToName,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return items, nil
}

func buildContractFragmentationsDefaultSortQuery(
	filter export.GetIndicatorFilter,
) (string, []any) {
	query := `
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
			u.name AS assigned_to_name
		FROM indicators.contract_fragmentation cf
		LEFT JOIN users u ON cf.assigned_to = u.username
		WHERE cf.hidden = false
	`
	var args []any
	argPos := 1

	addFilter := func(condition string, value any) {
		query += " AND " + strings.ReplaceAll(
			condition,
			"$?",
			fmt.Sprintf("$%d", argPos),
		)
		args = append(args, value)
		argPos++
	}

	if filter.Status > 0 {
		addFilter("cf.status = $?", filter.Status)
	}
	if filter.Year > 0 {
		addFilter("cf.year = $?", filter.Year)
	}
	regions := filter.Regions.ToInt32s()
	if len(regions) > 0 {
		addFilter("cf.region_id = ANY($?::int[])", regions)
	}
	if filter.FaktTradeMethod != "" {
		addFilter("cf.fakt_trade_name = $?", filter.FaktTradeMethod)
	}
	if filter.TruCode != "" {
		addFilter("cf.ref_enstru_code ILIKE $? || '%'", filter.TruCode)
	}
	if filter.SearchText.Customer != "" {
		addFilter("cf.customer_bin ILIKE $? || '%'", filter.SearchText.Customer)
	}
	if filter.SearchText.Supplier != "" {
		addFilter("cf.supplier_bin ILIKE $? || '%'", filter.SearchText.Supplier)
	}
	if filter.SearchText.ID != "" {
		id, err := strconv.ParseInt(strings.TrimSpace(filter.SearchText.ID), 10, 64)
		if err == nil {
			addFilter("cf.id = $?", id)
		} else {
			addFilter("CAST(cf.id AS TEXT) ILIKE $? || '%'", filter.SearchText.ID)
		}
	}

	query += fmt.Sprintf(
		" ORDER BY cf.has_invalid_bins ASC, cf.total_sum DESC, cf.id ASC LIMIT $%d OFFSET $%d",
		argPos,
		argPos+1,
	)
	args = append(args, filter.Limit, filter.Offset)

	return query, args
}

func isContractFragmentationDefaultSort(criteria []string) bool {
	if len(criteria) != 2 {
		return false
	}
	return strings.Contains(criteria[0], "cf.has_invalid_bins") &&
		strings.Contains(criteria[1], "cf.total_sum")
}

func (r *Repository) GetTotalContractFragmentationsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	const op = "contract_fragmentation.Repository.GetTotalContractFragmentationsCount"

	count, err := r.queries.CountContractFragmentations(ctx, db.CountContractFragmentationsParams{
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
