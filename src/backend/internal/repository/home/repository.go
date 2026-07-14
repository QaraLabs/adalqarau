package home

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

const (
	StatusPending    = 1
	StatusInProgress = 2
	StatusResolved   = 3
	StatusRejected   = 4
)

const (
	MVTenderCompetition        = "mv_tender_competition_by_year"
	MVPartnershipByTradeMethod = "mv_partnership_by_trade_method"
)

const (
	million  = 1000000
	thousand = 1000
)

// Repository handles database operations for the home/dashboard functionality.
type Repository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

// NewRepository creates a new home repository instance.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool, queries: db.New(pool)}
}

type IndicatorStatusCounts struct {
	Pending    int64
	InProgress int64
	Resolved   int64
	Rejected   int64
}

type IndicatorSummary struct {
	Indicator   string
	Label       string
	Route       string
	Counts      IndicatorStatusCounts
	LastUpdated *time.Time
}

type MyTask struct {
	Indicator   string
	EntityID    int64
	Description string
	MainValue   string
	AssignedAt  time.Time
	RegionID    int32
}

type ActivityItem struct {
	ID        int64
	Timestamp time.Time
	Action    string
	Indicator int32
	EntityID  int64
	Comment   *string
	Username  string
	RegionID  int32
}

type DecisionItem struct {
	Indicator      string
	IndicatorLabel string
	EntityID       int64
	Status         string
	ResolvedBy     string
	ResolvedAt     time.Time
	Comment        *string
	RegionID       int32
}

// indicatorTable defines an indicator table and its metadata.
type indicatorTable struct {
	TableName      string
	Indicator      string
	Label          string
	Route          string
	JobName        string
	DescColumn     string // Column for description
	MainValColumn  string // Column for main value (percentage, etc.)
	AssignedAtExpr string // SQL expression for task ordering (with timestamp fallback)
}

// getIndicatorTables returns indicator tables for dashboard summary.
// Excludes aggregated indicators (customer_supplier_pairs, frequent_cobidders)
// that don't have meaningful per-year data for dashboard display.
func getIndicatorTables() []indicatorTable {
	return []indicatorTable{
		{
			TableName:      "indicators.contract_sum_increase",
			Indicator:      "CONTRACT_SUM_INCREASE",
			Label:          "Увеличение суммы договора",
			Route:          "/indicators/CONTRACT_SUM_INCREASE",
			JobName:        "contract_sum_increase",
			DescColumn:     "supplier_bin",
			MainValColumn:  "contract_sum_diff_percent",
			AssignedAtExpr: "COALESCE(calculated_at, NOW())",
		},
		{
			TableName:      "indicators.super_dumping",
			Indicator:      "SUPER_DUMPING",
			Label:          "Сверх демпинговые договора",
			Route:          "/indicators/SUPER_DUMPING",
			JobName:        "super_dumping",
			DescColumn:     "supplier_bin",
			MainValColumn:  "dumping_percentage",
			AssignedAtExpr: "COALESCE(last_contract_date, NOW())",
		},
		{
			TableName:      "indicators.minimal_dumping",
			Indicator:      "MINIMAL_DUMPING",
			Label:          "Минимальные демпинговые договора",
			Route:          "/indicators/MINIMAL_DUMPING",
			JobName:        "minimal_dumping",
			DescColumn:     "supplier_bin",
			MainValColumn:  "dumping_percentage",
			AssignedAtExpr: "COALESCE(last_contract_date, created_at, NOW())",
		},
		{
			TableName:      "indicators.accelerated_payments",
			Indicator:      "ACCELERATED_PAYMENTS",
			Label:          "Ускоренное согласование оплаты",
			Route:          "/indicators/ACCELERATED_PAYMENTS",
			JobName:        "accelerated_payments",
			DescColumn:     "supplier_bin",
			MainValColumn:  "pay_sum",
			AssignedAtExpr: "COALESCE(pay_date, crdate, NOW())",
		},
		{
			TableName:      "indicators.anomalous_prices",
			Indicator:      "ANOMALOUS_PRICES",
			Label:          "Аномальные цены",
			Route:          "/indicators/ANOMALOUS_PRICES",
			JobName:        "anomalous_prices",
			DescColumn:     "ref_enstru_code",
			MainValColumn:  "enstru_deviation_pct",
			AssignedAtExpr: "NOW()",
		},
		{
			TableName:      "indicators.contract_fragmentation",
			Indicator:      "CONTRACT_FRAGMENTATION",
			Label:          "Фрагментация договора",
			Route:          "/indicators/CONTRACT_FRAGMENTATION",
			JobName:        "contract_fragmentation",
			DescColumn:     "ref_enstru_code",
			MainValColumn:  "total_sum",
			AssignedAtExpr: "COALESCE(assigned_at, NOW())",
		},
	}
}

// getAggregatedIndicatorTables returns indicator tables backed by yearly aggregate tables.
func getAggregatedIndicatorTables() []indicatorTable {
	return []indicatorTable{
		{
			TableName:      "partnerships.partnership_intensity_years",
			Indicator:      "PARTNERSHIP_INTENSITY",
			Label:          "Анализ интенсивности партнерства",
			Route:          "/indicators/PARTNERSHIP_INTENSITY",
			JobName:        "partnership_intensity",
			DescColumn:     "supplier_bin",
			MainValColumn:  "count",
			AssignedAtExpr: "COALESCE(updated_at, created_at, NOW())",
		},
		{
			TableName:      "partnerships.joint_bidders_2_years",
			Indicator:      "JOINT_BIDDERS",
			Label:          "Совместные участия в тендерах",
			Route:          "/indicators/JOINT_BIDDERS",
			JobName:        "joint_bidders",
			DescColumn:     "participant_bin_1",
			MainValColumn:  "max_percentage",
			AssignedAtExpr: "COALESCE(updated_at, created_at, NOW())",
		},
	}
}

func getAdminVisualizationIndicatorTables() []indicatorTable {
	return []indicatorTable{
		{
			TableName:      "indicators.seasonal_year_end_spike",
			Indicator:      "SEASONAL_YEAR_END_SPIKE",
			Label:          "Сезонный всплеск в конце года",
			DescColumn:     "supplier_bin",
			MainValColumn:  "december_sum",
			AssignedAtExpr: "calculated_at",
		},
		{
			TableName:      "indicators.duplicate_plan_costs",
			Indicator:      "DUPLICATE_PLAN_COSTS",
			Label:          "Дублирование затрат в планах",
			DescColumn:     "ref_enstru_code",
			MainValColumn:  "duplicate_sum",
			AssignedAtExpr: "calculated_at",
		},
		{
			TableName:      "indicators.unit_quantity_anomalies",
			Indicator:      "UNIT_QUANTITY_ANOMALIES",
			Label:          "Аномалии цены за единицу ТРУ",
			DescColumn:     "ref_enstru_code",
			MainValColumn:  "unit_price",
			AssignedAtExpr: "calculated_at",
		},
	}
}

func getAllIndicatorTables() []indicatorTable {
	tables := getIndicatorTables()
	tables = append(tables, getAggregatedIndicatorTables()...)
	return tables
}

// GetIndicatorsSummary returns status counts for all indicators.
func (r *Repository) GetIndicatorsSummary(
	ctx context.Context,
	regions region.Regions,
	year int32,
) ([]IndicatorSummary, error) {
	const op = "home.Repository.GetIndicatorsSummary"

	tables := getIndicatorTables()

	countsMap, lastUpdatedMap, err := r.batchGetSummaryData(ctx, tables, regions, year)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	results := make([]IndicatorSummary, 0, len(tables))
	for _, table := range tables {
		results = append(results, IndicatorSummary{
			Indicator:   table.Indicator,
			Label:       table.Label,
			Route:       table.Route,
			Counts:      countsMap[table.Indicator],
			LastUpdated: lastUpdatedMap[table.JobName],
		})
	}

	return results, nil
}

func (r *Repository) batchGetSummaryData(
	ctx context.Context,
	tables []indicatorTable,
	regions region.Regions,
	year int32,
) (map[string]IndicatorStatusCounts, map[string]*time.Time, error) {
	statusSQL, statusArgs := buildStatusCountsQuery(tables, regions, year)
	indicators, jobByIndicator := lastUpdatedIndicatorMap(tables)

	batch := &pgx.Batch{}
	batch.Queue(statusSQL, statusArgs...)
	batch.Queue(`
		SELECT indicator, MAX(updated_at)::timestamptz
		FROM analytics_indicators_by_year
		WHERE indicator = ANY($1)
		GROUP BY indicator
	`, indicators)

	results := r.pool.SendBatch(ctx, batch)
	defer results.Close()

	statusRows, err := results.Query()
	if err != nil {
		return nil, nil, err
	}
	counts, err := scanStatusCounts(statusRows, len(tables))
	statusRows.Close()
	if err != nil {
		return nil, nil, err
	}

	lastUpdatedRows, err := results.Query()
	if err != nil {
		return nil, nil, err
	}
	lastUpdated, err := scanLastUpdated(lastUpdatedRows, len(tables), jobByIndicator)
	lastUpdatedRows.Close()
	if err != nil {
		return nil, nil, err
	}

	return counts, lastUpdated, nil
}

func buildStatusCountsQuery(
	tables []indicatorTable,
	regions region.Regions,
	year int32,
) (string, []any) {
	var args []any
	var arms []string

	paramIdx := 1
	for _, table := range tables {
		arm := fmt.Sprintf(
			`SELECT '%s' AS indicator,`+
				` COALESCE(SUM(CASE WHEN status = %d THEN 1 ELSE 0 END), 0) AS pending,`+
				` COALESCE(SUM(CASE WHEN status = %d THEN 1 ELSE 0 END), 0) AS in_progress,`+
				` COALESCE(SUM(CASE WHEN status = %d THEN 1 ELSE 0 END), 0) AS resolved,`+
				` COALESCE(SUM(CASE WHEN status = %d THEN 1 ELSE 0 END), 0) AS rejected`+
				` FROM %s WHERE hidden = false AND year = $%d`,
			table.Indicator,
			StatusPending, StatusInProgress, StatusResolved, StatusRejected,
			table.TableName,
			paramIdx,
		)
		args = append(args, year)
		paramIdx++

		if len(regions) > 0 {
			arm += fmt.Sprintf(` AND region_id = ANY($%d)`, paramIdx)
			args = append(args, regions.ToInt32s())
			paramIdx++
		}

		arms = append(arms, arm)
	}

	sql := strings.Join(arms, " UNION ALL ")

	return sql, args
}

func scanStatusCounts(rows pgx.Rows, capacity int) (map[string]IndicatorStatusCounts, error) {
	result := make(map[string]IndicatorStatusCounts, capacity)
	for rows.Next() {
		var indicator string
		var counts IndicatorStatusCounts
		if scanErr := rows.Scan(
			&indicator,
			&counts.Pending,
			&counts.InProgress,
			&counts.Resolved,
			&counts.Rejected,
		); scanErr != nil {
			return nil, scanErr
		}
		result[indicator] = counts
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, rowsErr
	}

	return result, nil
}

func lastUpdatedIndicatorMap(tables []indicatorTable) ([]string, map[string]string) {
	indicators := make([]string, 0, len(tables))
	jobByIndicator := make(map[string]string, len(tables))
	for _, table := range tables {
		indicators = append(indicators, table.Indicator)
		jobByIndicator[table.Indicator] = table.JobName
	}
	return indicators, jobByIndicator
}

func scanLastUpdated(
	rows pgx.Rows,
	capacity int,
	jobByIndicator map[string]string,
) (map[string]*time.Time, error) {
	result := make(map[string]*time.Time, capacity)
	for rows.Next() {
		var indicator string
		var updatedAt *time.Time
		if scanErr := rows.Scan(&indicator, &updatedAt); scanErr != nil {
			return result, scanErr
		}
		if jobName, ok := jobByIndicator[indicator]; ok {
			result[jobName] = updatedAt
		}
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		return result, rowsErr
	}
	return result, nil
}

// GetMyTasks returns tasks in progress assigned to a specific user.
// Uses all indicator tables (including aggregated ones).
func (r *Repository) GetMyTasks(
	ctx context.Context,
	username string,
	regions region.Regions,
	limit int32,
) ([]MyTask, int64, error) {
	const op = "home.Repository.GetMyTasks"

	tables := getAllIndicatorTables()
	args := []any{username}
	regionClause := ""
	limitParam := 2
	if len(regions) > 0 {
		args = append(args, regions.ToInt32s())
		regionClause = " AND region_id = ANY($2)"
		limitParam = 3
	}
	args = append(args, int(limit)+1)

	arms := make([]string, 0, len(tables))
	for _, table := range tables {
		arms = append(arms, fmt.Sprintf(
			`SELECT '%s' AS indicator, id::bigint AS entity_id, %s::text AS description,`+
				` %s::double precision AS main_value, %s AS assigned_at, region_id::integer AS region_id`+
				` FROM %s WHERE hidden = false AND status = %d AND assigned_to = $1%s`,
			table.Indicator,
			table.DescColumn,
			table.MainValColumn,
			table.AssignedAtExpr,
			table.TableName,
			StatusInProgress,
			regionClause,
		))
	}

	sql := fmt.Sprintf(
		`SELECT indicator, entity_id, description, main_value, assigned_at, region_id`+
			` FROM (%s) tasks ORDER BY assigned_at DESC LIMIT $%d`,
		strings.Join(arms, " UNION ALL "),
		limitParam,
	)

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	tasks := make([]MyTask, 0, limit)
	for rows.Next() {
		var task MyTask
		var mainVal float64

		if scanErr := rows.Scan(
			&task.Indicator,
			&task.EntityID,
			&task.Description,
			&mainVal,
			&task.AssignedAt,
			&task.RegionID,
		); scanErr != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, scanErr)
		}

		task.MainValue = formatMainValue(mainVal, task.Indicator)

		tasks = append(tasks, task)
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, rowsErr)
	}

	if len(tasks) > int(limit) {
		tasks = tasks[:limit]
	}

	return tasks, int64(len(tasks)), nil
}

// GetMyActivity returns activity history for a specific user.
func (r *Repository) GetMyActivity(
	ctx context.Context,
	username string,
	limit int32,
) ([]ActivityItem, error) {
	const op = "home.Repository.GetMyActivity"

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	sql, args, err := psql.Select(
		"id",
		"created_at",
		"status",
		"indicator",
		"indicator_id",
		"reason",
	).
		From("indicator_events").
		Where(sq.Eq{"login": username}).
		OrderBy("created_at DESC").
		Limit(uint64(limit)).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var items []ActivityItem
	for rows.Next() {
		var item ActivityItem
		var status int32

		if scanErr := rows.Scan(
			&item.ID,
			&item.Timestamp,
			&status,
			&item.Indicator,
			&item.EntityID,
			&item.Comment,
		); scanErr != nil {
			return nil, fmt.Errorf("%s: %w", op, scanErr)
		}

		item.Username = username
		item.Action = statusToAction(status)

		items = append(items, item)
	}

	return items, nil
}

// GetRecentDecisions returns recent resolved/rejected records.
func (r *Repository) GetRecentDecisions(
	ctx context.Context,
	_ region.Regions,
	limit int32,
) ([]DecisionItem, error) {
	const op = "home.Repository.GetRecentDecisions"

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query := psql.Select(
		"ie.id",
		"ie.indicator",
		"ie.indicator_id",
		"ie.status",
		"ie.login",
		"ie.created_at",
		"ie.reason",
	).
		From("indicator_events ie").
		Where(sq.Or{sq.Eq{"ie.status": StatusResolved}, sq.Eq{"ie.status": StatusRejected}}).
		OrderBy("ie.created_at DESC").
		Limit(uint64(limit))

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	tables := getIndicatorTables()
	indicatorMap := make(map[int32]indicatorTable)
	for i, t := range tables {
		indicatorMap[int32(i+1)] = t
	}

	var items []DecisionItem
	for rows.Next() {
		var id int64
		var indicator int32
		var indicatorID int64
		var status int32
		var login string
		var createdAt time.Time
		var reason *string

		if scanErr := rows.Scan(
			&id,
			&indicator,
			&indicatorID,
			&status,
			&login,
			&createdAt,
			&reason,
		); scanErr != nil {
			return nil, fmt.Errorf("%s: %w", op, scanErr)
		}

		item := DecisionItem{
			EntityID:   indicatorID,
			ResolvedBy: login,
			ResolvedAt: createdAt,
			Comment:    reason,
		}

		if status == StatusResolved {
			item.Status = "RESOLVED"
		} else {
			item.Status = "REJECTED"
		}

		if t, ok := indicatorMap[indicator]; ok {
			item.Indicator = t.Indicator
			item.IndicatorLabel = t.Label
		}

		items = append(items, item)
	}

	return items, nil
}

// GetAllTasks returns all in-progress tasks across all users (admin only).
func (r *Repository) GetAllTasks(
	ctx context.Context,
	regions region.Regions,
	assignedTo *string,
	limit int32,
) ([]MyTask, int64, error) {
	const op = "home.Repository.GetAllTasks"

	tables := getAllIndicatorTables()
	var allTasks []MyTask
	var total int64

	for _, table := range tables {
		tasks, count, err := r.getAllTasksFromTable(ctx, table, regions, assignedTo, limit)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, err)
		}
		allTasks = append(allTasks, tasks...)
		total += count
	}

	if len(allTasks) > int(limit) {
		allTasks = allTasks[:limit]
	}

	return allTasks, total, nil
}

func (r *Repository) getAllTasksFromTable(
	ctx context.Context,
	table indicatorTable,
	regions region.Regions,
	assignedTo *string,
	limit int32,
) ([]MyTask, int64, error) {
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query := psql.Select(
		"id",
		table.DescColumn,
		table.MainValColumn,
		fmt.Sprintf("%s as assigned_at", table.AssignedAtExpr),
		"region_id",
		"COALESCE(assigned_to, '') as assigned_to",
	).
		From(table.TableName).
		Where(sq.Eq{"status": StatusInProgress}).
		OrderBy("assigned_at DESC").
		Limit(uint64(limit))

	if len(regions) > 0 {
		query = query.Where(sq.Eq{"region_id": regions.ToInt32s()})
	}

	if assignedTo != nil && *assignedTo != "" {
		query = query.Where(sq.Eq{"assigned_to": *assignedTo})
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var tasks []MyTask
	for rows.Next() {
		var task MyTask
		var desc string
		var mainVal float64
		var assignedToVal string

		if scanErr := rows.Scan(
			&task.EntityID,
			&desc,
			&mainVal,
			&task.AssignedAt,
			&task.RegionID,
			&assignedToVal,
		); scanErr != nil {
			return nil, 0, scanErr
		}

		task.Indicator = table.Indicator
		task.Description = desc
		task.MainValue = formatMainValue(mainVal, table.Indicator)

		tasks = append(tasks, task)
	}

	countQuery := psql.Select("COUNT(*)").
		From(table.TableName).
		Where(sq.Eq{"status": StatusInProgress})

	if len(regions) > 0 {
		countQuery = countQuery.Where(sq.Eq{"region_id": regions.ToInt32s()})
	}

	if assignedTo != nil && *assignedTo != "" {
		countQuery = countQuery.Where(sq.Eq{"assigned_to": *assignedTo})
	}

	countSQL, countArgs, countErr := countQuery.ToSql()
	if countErr != nil {
		return nil, 0, countErr
	}

	var count int64
	if scanErr := r.pool.QueryRow(ctx, countSQL, countArgs...).Scan(&count); scanErr != nil {
		return nil, 0, scanErr
	}

	return tasks, count, nil
}

// GetTeamActivity returns activity for all team members (admin).
func (r *Repository) GetTeamActivity(
	ctx context.Context,
	username *string,
	limit int32,
) ([]ActivityItem, error) {
	const op = "home.Repository.GetTeamActivity"

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query := psql.Select(
		"id",
		"created_at",
		"status",
		"indicator",
		"indicator_id",
		"reason",
		"login",
	).
		From("indicator_events").
		OrderBy("created_at DESC").
		Limit(uint64(limit))

	if username != nil && *username != "" {
		query = query.Where(sq.Eq{"login": *username})
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var items []ActivityItem
	for rows.Next() {
		var item ActivityItem
		var status int32

		if scanErr := rows.Scan(
			&item.ID,
			&item.Timestamp,
			&status,
			&item.Indicator,
			&item.EntityID,
			&item.Comment,
			&item.Username,
		); scanErr != nil {
			return nil, fmt.Errorf("%s: %w", op, scanErr)
		}

		item.Action = statusToAction(status)
		items = append(items, item)
	}

	return items, nil
}

// GetAvailableYears returns available financial years from contract_diffs.
func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "home.Repository.GetAvailableYears"

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	sql, args, err := psql.Select("DISTINCT year").
		From("indicators.contract_sum_increase").
		Where(sq.Eq{"hidden": false}).
		Where(sq.Gt{"year": 0}).
		OrderBy("year DESC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var years []int32
	for rows.Next() {
		var year int32
		if scanErr := rows.Scan(&year); scanErr != nil {
			return nil, fmt.Errorf("%s: %w", op, scanErr)
		}
		years = append(years, year)
	}

	return years, nil
}

func formatMainValue(val float64, indicator string) string {
	switch indicator {
	case "CONTRACT_SUM_INCREASE",
		"SUPER_DUMPING",
		"MINIMAL_DUMPING",
		"ANOMALOUS_PRICES",
		"JOINT_BIDDERS":
		return formatPercent(val)
	case "ACCELERATED_PAYMENTS":
		return formatMoney(val)
	case "CONTRACT_FRAGMENTATION":
		return formatMoney(val)
	case "PARTNERSHIP_INTENSITY":
		return formatCount(int(val))
	default:
		return formatPercent(val)
	}
}

func formatPercent(val float64) string {
	sign := ""
	if val > 0 {
		sign = "+"
	}
	return sign + formatFloatValue(val) + "%"
}

func formatFloatValue(val float64) string {
	return strconv.FormatFloat(val, 'f', 1, 64)
}

func formatMoney(val float64) string {
	if val >= million {
		return formatFloatValue(val/million) + "M ₸"
	}
	if val >= thousand {
		return formatFloatValue(val/thousand) + "K ₸"
	}
	return formatFloatValue(val) + " ₸"
}

func formatCount(count int) string {
	return strconv.Itoa(count) + " контр."
}

func statusToAction(status int32) string {
	switch status {
	case StatusPending:
		return "created"
	case StatusInProgress:
		return "took_in_progress"
	case StatusResolved:
		return "resolved"
	case StatusRejected:
		return "rejected"
	default:
		return "unknown"
	}
}

type IndicatorYearData struct {
	Indicator string
	Label     string
	Years     []YearCount
}

type YearCount struct {
	Year  int32
	Count int64
}

type RegionIndicatorData struct {
	RegionID             int32
	RegionName           string
	Indicators           []IndicatorCount
	TotalContracts       int64
	Contracts10MCount    int64
	DirectContractsCount int64
	Items100KCount       int64
	UniquePairsCount     int64
}

type IndicatorCount struct {
	Indicator string
	Label     string
	Count     int64
}

// GetIndicatorsByYear returns aggregated indicator counts grouped by year.
func (r *Repository) GetIndicatorsByYear(
	ctx context.Context,
	fromYear, toYear int32,
) ([]IndicatorYearData, error) {
	if result := r.tryIndicatorsByYearFromCache(ctx, fromYear, toYear); result != nil {
		return result, nil
	}

	return nil, nil
}

func (r *Repository) tryIndicatorsByYearFromCache(
	ctx context.Context,
	fromYear, toYear int32,
) []IndicatorYearData {
	query := `
		SELECT indicator, label, fin_year, pending_count
		FROM analytics_indicators_by_year
		WHERE fin_year >= $1 AND fin_year <= $2
		ORDER BY indicator, fin_year
	`

	rows, err := r.pool.Query(ctx, query, fromYear, toYear)
	if err != nil {
		return nil
	}
	defer rows.Close()

	indicatorMap := make(map[string]*IndicatorYearData)
	var indicatorOrder []string

	for rows.Next() {
		var indicator, label string
		var finYear int32
		var pendingCount int64

		if scanErr := rows.Scan(&indicator, &label, &finYear, &pendingCount); scanErr != nil {
			return nil
		}

		if _, exists := indicatorMap[indicator]; !exists {
			indicatorMap[indicator] = &IndicatorYearData{
				Indicator: indicator,
				Label:     label,
				Years:     nil,
			}
			indicatorOrder = append(indicatorOrder, indicator)
		}

		indicatorMap[indicator].Years = append(indicatorMap[indicator].Years, YearCount{
			Year:  finYear,
			Count: pendingCount,
		})
	}

	if len(indicatorMap) == 0 {
		return nil
	}

	results := make([]IndicatorYearData, 0, len(indicatorOrder))
	for _, ind := range indicatorOrder {
		results = append(results, *indicatorMap[ind])
	}

	return results
}

// GetIndicatorsByRegion returns aggregated indicator counts grouped by region.
func (r *Repository) GetIndicatorsByRegion(
	ctx context.Context,
	year *int32,
) ([]RegionIndicatorData, error) {
	const op = "home.Repository.GetIndicatorsByRegion"

	if result := r.tryIndicatorsByRegionFromCache(ctx, year); result != nil {
		return result, nil
	}
	if year == nil {
		return nil, nil
	}

	regions, err := r.getAllRegions(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	tables := append(getAllIndicatorTables(), getAdminVisualizationIndicatorTables()...)
	results := make([]RegionIndicatorData, 0, len(regions))

	for _, reg := range regions {
		indicators := make([]IndicatorCount, 0, len(tables))

		for _, table := range tables {
			count, countErr := r.getRegionCountForTable(ctx, table, reg.RegionID, year)
			if countErr != nil {
				return nil, fmt.Errorf("%s: %w", op, countErr)
			}
			indicators = append(indicators, IndicatorCount{
				Indicator: table.Indicator,
				Label:     table.Label,
				Count:     count,
			})
		}

		totalContracts, totalErr := r.getRegionContractsCount(ctx, reg.RegionID, year)
		if totalErr != nil {
			return nil, fmt.Errorf("%s: %w", op, totalErr)
		}

		results = append(results, RegionIndicatorData{
			RegionID:       reg.RegionID,
			RegionName:     reg.RegionName,
			Indicators:     indicators,
			TotalContracts: totalContracts,
		})
	}

	return results, nil
}

func (r *Repository) tryIndicatorsByRegionFromCache(
	ctx context.Context,
	year *int32,
) []RegionIndicatorData {
	if year == nil || *year <= 0 {
		return nil
	}

	query := `
		SELECT region_id, region_name, indicator, label, pending_count, total_contracts,
			   COALESCE(contracts_10m_count, 0), COALESCE(direct_contracts_count, 0),
			   COALESCE(items_100k_count, 0), COALESCE(unique_pairs_count, 0)
		FROM analytics_indicators_by_region
		WHERE fin_year = $1
		ORDER BY region_id, indicator
	`

	rows, err := r.pool.Query(ctx, query, *year)
	if err != nil {
		return nil
	}
	defer rows.Close()

	regionMap := make(map[int32]*RegionIndicatorData)
	var regionOrder []int32

	for rows.Next() {
		var regionID int32
		var regionName, indicator, label string
		var pendingCount, totalContracts int64
		var contracts10M, directContracts, items100K, uniquePairs int64

		if scanErr := rows.Scan(
			&regionID, &regionName, &indicator, &label, &pendingCount, &totalContracts,
			&contracts10M, &directContracts, &items100K, &uniquePairs,
		); scanErr != nil {
			return nil
		}

		if _, exists := regionMap[regionID]; !exists {
			regionMap[regionID] = &RegionIndicatorData{
				RegionID:             regionID,
				RegionName:           regionName,
				Indicators:           make([]IndicatorCount, 0),
				TotalContracts:       totalContracts,
				Contracts10MCount:    contracts10M,
				DirectContractsCount: directContracts,
				Items100KCount:       items100K,
				UniquePairsCount:     uniquePairs,
			}
			regionOrder = append(regionOrder, regionID)
		}

		regionMap[regionID].Indicators = append(regionMap[regionID].Indicators, IndicatorCount{
			Indicator: indicator,
			Label:     label,
			Count:     pendingCount,
		})
	}

	if len(regionMap) == 0 {
		return nil
	}

	results := make([]RegionIndicatorData, 0, len(regionOrder))
	for _, regionID := range regionOrder {
		results = append(results, *regionMap[regionID])
	}

	return results
}

type regionInfo struct {
	RegionID   int32
	RegionName string
}

func (r *Repository) getAllRegions(ctx context.Context) ([]regionInfo, error) {
	query := `SELECT region_id, values[1] as region_name
	          FROM regions
	          WHERE region_id > 0
	          ORDER BY region_id`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var regions []regionInfo
	for rows.Next() {
		var ri regionInfo
		if scanErr := rows.Scan(&ri.RegionID, &ri.RegionName); scanErr != nil {
			return nil, scanErr
		}
		regions = append(regions, ri)
	}

	return regions, nil
}

func (r *Repository) getRegionCountForTable(
	ctx context.Context,
	table indicatorTable,
	regionID int32,
	year *int32,
) (int64, error) {
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query := psql.Select("COUNT(*)").
		From(table.TableName).
		Where(sq.Eq{"status": StatusPending}).
		Where(sq.Eq{"region_id": regionID}).
		Where(sq.Eq{"hidden": false})

	if year != nil && *year > 0 {
		query = query.Where(sq.Eq{"year": *year})
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return 0, err
	}

	var count int64
	if scanErr := r.pool.QueryRow(ctx, sql, args...).Scan(&count); scanErr != nil {
		return 0, scanErr
	}

	return count, nil
}

// getRegionContractsCount returns total contracts count for a region.
func (r *Repository) getRegionContractsCount(
	ctx context.Context,
	regionID int32,
	year *int32,
) (int64, error) {
	if year != nil && *year > 0 {
		query := `
			SELECT COALESCE(contracts_count, 0)
			FROM analytics_regional_trends
			WHERE region_id = $1 AND fin_year = $2
		`
		var count int64
		scanErr := r.pool.QueryRow(ctx, query, regionID, *year).Scan(&count)
		if scanErr != nil {
			if errors.Is(scanErr, pgx.ErrNoRows) {
				return 0, nil
			}
			return 0, scanErr
		}
		return count, nil
	}

	query := `
		SELECT COALESCE(total_contracts, 0)
		FROM analytics_indicators_by_region
		WHERE region_id = $1
		LIMIT 1
	`
	var count int64
	scanErr := r.pool.QueryRow(ctx, query, regionID).Scan(&count)
	if scanErr != nil {
		if errors.Is(scanErr, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, scanErr
	}
	return count, nil
}

// MarketYearStats holds market statistics for a single year.
type MarketYearStats struct {
	Year                 int32
	ContractCount        int64
	UniqueSuppliers      int64
	UniqueCustomers      int64
	Contracts10MCount    int64
	DirectContractsCount int64
	Items100KCount       int64
	UniquePairsCount     int64
}

type MarketStatsResult struct {
	Years          []MarketYearStats
	TotalContracts int64
	TotalCustomers int64
	TotalSuppliers int64
}

// GetMarketStatsByYear returns contract and supplier/customer counts by year.
func (r *Repository) GetMarketStatsByYear(
	ctx context.Context,
	fromYear, toYear int32,
) (*MarketStatsResult, error) {
	if result := r.tryMarketStatsFromCache(ctx, fromYear, toYear); result != nil {
		return result, nil
	}

	return &MarketStatsResult{
		Years:          []MarketYearStats{},
		TotalContracts: 0,
		TotalCustomers: 0,
		TotalSuppliers: 0,
	}, nil
}

func (r *Repository) tryMarketStatsFromCache(
	ctx context.Context,
	fromYear, toYear int32,
) *MarketStatsResult {
	query := `
		SELECT fin_year, contract_count, unique_suppliers, unique_customers,
			   COALESCE(contracts_10m_count, 0), COALESCE(direct_contracts_count, 0),
			   COALESCE(items_100k_count, 0), COALESCE(unique_pairs_count, 0)
		FROM analytics_market_stats
		WHERE fin_year >= $1 AND fin_year <= $2
		ORDER BY fin_year ASC
	`

	rows, err := r.pool.Query(ctx, query, fromYear, toYear)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var years []MarketYearStats
	var totalContracts, totalSuppliers, totalCustomers int64

	for rows.Next() {
		var ys MarketYearStats
		if scanErr := rows.Scan(
			&ys.Year,
			&ys.ContractCount,
			&ys.UniqueSuppliers,
			&ys.UniqueCustomers,
			&ys.Contracts10MCount,
			&ys.DirectContractsCount,
			&ys.Items100KCount,
			&ys.UniquePairsCount,
		); scanErr != nil {
			return nil
		}
		years = append(years, ys)
		totalContracts += ys.ContractCount
		totalSuppliers += ys.UniqueSuppliers
		totalCustomers += ys.UniqueCustomers
	}

	if len(years) == 0 {
		return nil
	}

	return &MarketStatsResult{
		Years:          years,
		TotalContracts: totalContracts,
		TotalCustomers: totalCustomers,
		TotalSuppliers: totalSuppliers,
	}
}

// TenderCompetitionYearStats holds tender competition stats for a single year.
type TenderCompetitionYearStats struct {
	Year            int32
	AvgParticipants float64
	TotalTenders    int64
}

// GetTenderCompetitionByYear returns average participants per tender by year.
// First tries cache table, then materialized view, finally direct query.
// If excludeDirectProcurement is true, excludes direct procurement methods from calculation.
func (r *Repository) GetTenderCompetitionByYear(
	ctx context.Context,
	fromYear, toYear int32,
	excludeDirectProcurement bool,
) ([]TenderCompetitionYearStats, error) {
	if stats := r.tryTenderCompetitionFromCache(
		ctx,
		fromYear,
		toYear,
		excludeDirectProcurement,
	); len(
		stats,
	) > 0 {
		return stats, nil
	}

	return nil, nil
}

func (r *Repository) tryTenderCompetitionFromCache(
	ctx context.Context,
	fromYear, toYear int32,
	excludeDirectProcurement bool,
) []TenderCompetitionYearStats {
	query := `
		SELECT fin_year, avg_participants, total_tenders
		FROM analytics_tender_competition
		WHERE exclude_direct_procurement = $1
			AND fin_year >= $2 AND fin_year <= $3
		ORDER BY fin_year ASC
	`

	rows, err := r.pool.Query(ctx, query, excludeDirectProcurement, fromYear, toYear)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var stats []TenderCompetitionYearStats
	for rows.Next() {
		var s TenderCompetitionYearStats
		if scanErr := rows.Scan(&s.Year, &s.AvgParticipants, &s.TotalTenders); scanErr != nil {
			return nil
		}
		stats = append(stats, s)
	}
	return stats
}

// === Tender Participant Distribution ===

// ParticipantCountBucket holds tender count for a participant count bucket.
type ParticipantCountBucket struct {
	ParticipantCount int32
	TenderCount      int64
	Label            string
}

type TenderParticipantDistributionResult struct {
	Buckets      []ParticipantCountBucket
	TotalTenders int64
}

// GetTenderParticipantDistribution returns distribution of tenders by participant count.
// If excludeDirectProcurement is true, excludes direct procurement methods from distribution.
// First tries to read from cache table, falls back to direct query if cache is empty.
func (r *Repository) GetTenderParticipantDistribution(
	ctx context.Context,
	year *int32,
	maxParticipants int32,
	excludeDirectProcurement bool,
) (*TenderParticipantDistributionResult, error) {
	if maxParticipants <= 0 {
		maxParticipants = 10
	}
	_ = maxParticipants
	_ = year

	if result := r.tryParticipantDistributionFromCache(
		ctx,
		excludeDirectProcurement,
	); result != nil {
		return result, nil
	}

	return &TenderParticipantDistributionResult{
		Buckets:      []ParticipantCountBucket{},
		TotalTenders: 0,
	}, nil
}

func (r *Repository) tryParticipantDistributionFromCache(
	ctx context.Context,
	excludeDirectProcurement bool,
) *TenderParticipantDistributionResult {
	query := `
		SELECT participant_count, tender_count, label, total_tenders
		FROM analytics_participant_distribution
		WHERE exclude_direct_procurement = $1
		ORDER BY participant_count ASC
	`

	rows, err := r.pool.Query(ctx, query, excludeDirectProcurement)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var buckets []ParticipantCountBucket
	var totalTenders int64

	for rows.Next() {
		var bucket ParticipantCountBucket
		var total int64
		if scanErr := rows.Scan(
			&bucket.ParticipantCount,
			&bucket.TenderCount,
			&bucket.Label,
			&total,
		); scanErr != nil {
			return nil
		}
		buckets = append(buckets, bucket)
		totalTenders = total
	}

	if len(buckets) == 0 {
		return nil
	}

	return &TenderParticipantDistributionResult{
		Buckets:      buckets,
		TotalTenders: totalTenders,
	}
}

// === High-Risk Cobidders ===

// HighRiskCobiddersYearStats holds count of high-risk pairs for a single year.
type HighRiskCobiddersYearStats struct {
	Year      int32
	PairCount int64
}

// GetHighRiskCobiddersByYear returns count of high-risk cobidder groups by year.
// participantCount determines which table to query: 2, 3, or 4.
func (r *Repository) GetHighRiskCobiddersByYear(
	ctx context.Context,
	fromYear, toYear int32,
	threshold float64,
	participantCount int32,
) ([]HighRiskCobiddersYearStats, error) {
	const op = "home.Repository.GetHighRiskCobiddersByYear"

	if threshold <= 0 {
		threshold = 70
	}

	tableName := "partnerships.joint_bidders_2_years"
	switch participantCount {
	case common.ParticipantCountTriples:
		tableName = "partnerships.joint_bidders_3_years"
	case common.ParticipantCountQuadruples:
		tableName = "partnerships.joint_bidders_4_years"
	}

	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query := psql.Select("year", "COUNT(*) as pair_count").
		From(tableName).
		Where(sq.GtOrEq{"year": fromYear}).
		Where(sq.LtOrEq{"year": toYear}).
		Where(sq.GtOrEq{"max_percentage": threshold}).
		GroupBy("year").
		OrderBy("year ASC")

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var stats []HighRiskCobiddersYearStats
	for rows.Next() {
		var s HighRiskCobiddersYearStats
		if scanErr := rows.Scan(&s.Year, &s.PairCount); scanErr != nil {
			return nil, fmt.Errorf("%s: %w", op, scanErr)
		}
		stats = append(stats, s)
	}

	return stats, nil
}

// TradeMethodPartnershipData holds partnership data for a single trade method.
type TradeMethodPartnershipData struct {
	TradeMethod   string
	TradeMethodKk string
	Years         []PartnershipYearData
}

type PartnershipYearData struct {
	Year  int32
	Count int64
}

type PartnershipByTradeMethodResult struct {
	TradeMethods          []TradeMethodPartnershipData
	AvailableTradeMethods []string
}

func buildPartnershipResult(
	tradeMethodMap map[string][]PartnershipYearData,
	tradeMethodKkMap map[string]string,
	availableTradeMethods []string,
) *PartnershipByTradeMethodResult {
	tradeMethods := make([]TradeMethodPartnershipData, 0, len(availableTradeMethods))
	for _, tm := range availableTradeMethods {
		years := tradeMethodMap[tm]
		if years == nil {
			years = nil
		}
		tradeMethods = append(tradeMethods, TradeMethodPartnershipData{
			TradeMethod:   tm,
			TradeMethodKk: tradeMethodKkMap[tm],
			Years:         years,
		})
	}
	return &PartnershipByTradeMethodResult{
		TradeMethods:          tradeMethods,
		AvailableTradeMethods: availableTradeMethods,
	}
}

func (r *Repository) queryPartnershipData(
	ctx context.Context, query string, fromYear, toYear int32,
) (*PartnershipByTradeMethodResult, bool) {
	rows, err := r.pool.Query(ctx, query, fromYear, toYear)
	if err != nil {
		return nil, false
	}
	defer rows.Close()

	tradeMethodMap := make(map[string][]PartnershipYearData)
	tradeMethodKkMap := make(map[string]string)
	availableMethodsSet := make(map[string]bool)

	for rows.Next() {
		var tm string
		var tmKk string
		var year int32
		var count int64
		if scanErr := rows.Scan(&tm, &tmKk, &year, &count); scanErr != nil {
			return nil, false
		}
		availableMethodsSet[tm] = true
		if tmKk != "" {
			tradeMethodKkMap[tm] = tmKk
		}
		tradeMethodMap[tm] = append(
			tradeMethodMap[tm],
			PartnershipYearData{Year: year, Count: count},
		)
	}

	if len(tradeMethodMap) == 0 {
		return nil, false
	}

	availableTradeMethods := make([]string, 0, len(availableMethodsSet))
	for tm := range availableMethodsSet {
		availableTradeMethods = append(availableTradeMethods, tm)
	}
	return buildPartnershipResult(tradeMethodMap, tradeMethodKkMap, availableTradeMethods), true
}

// GetPartnershipByTradeMethod returns partnership indicators grouped by trade method and year.
func (r *Repository) GetPartnershipByTradeMethod(
	ctx context.Context, fromYear, toYear int32,
) (*PartnershipByTradeMethodResult, error) {
	if result, ok := r.getPartnershipFromCache(ctx, fromYear, toYear); ok {
		return result, nil
	}

	return &PartnershipByTradeMethodResult{
		TradeMethods:          nil,
		AvailableTradeMethods: nil,
	}, nil
}

func (r *Repository) getPartnershipFromCache(
	ctx context.Context, fromYear, toYear int32,
) (*PartnershipByTradeMethodResult, bool) {
	const cacheQuery = `
		SELECT trade_method, trade_method_kk, fin_year, pair_count
		FROM analytics_partnership_by_trade_method
		WHERE fin_year >= $1 AND fin_year <= $2
		ORDER BY trade_method, fin_year`
	return r.queryPartnershipData(ctx, cacheQuery, fromYear, toYear)
}

// RefreshAnalyticsMaterializedViews refreshes all analytics materialized views.
// This should be called periodically by a cronjob.
func (r *Repository) RefreshAnalyticsMaterializedViews(ctx context.Context) error {
	const op = "home.Repository.RefreshAnalyticsMaterializedViews"

	views := []string{MVTenderCompetition, MVPartnershipByTradeMethod}

	for _, view := range views {
		// CONCURRENTLY allows reads during refresh but requires a unique index on the view.
		query := "REFRESH MATERIALIZED VIEW CONCURRENTLY " + view
		if _, err := r.pool.Exec(ctx, query); err != nil {
			query = "REFRESH MATERIALIZED VIEW " + view
			if _, err = r.pool.Exec(ctx, query); err != nil {
				return fmt.Errorf("%s: %w", op, err)
			}
		}
	}

	return nil
}

// RegionalTrendsResult holds indicator trends and contract counts for a specific region.
type RegionalTrendsResult struct {
	RegionID               int32
	RegionName             string
	Indicators             []IndicatorYearData
	ContractsByYear        []YearCount
	Contracts10MByYears    []YearCount
	DirectContractsByYears []YearCount
	Items100KByYears       []YearCount
	UniquePairsByYears     []YearCount
}

// GetIndicatorsByYearAndRegion returns aggregated indicator counts by year for a specific region.
// Optimized to use cache table for normalization bases.
func (r *Repository) GetIndicatorsByYearAndRegion(
	ctx context.Context,
	regionID int32,
	fromYear, toYear int32,
) (*RegionalTrendsResult, error) {
	const op = "home.Repository.GetIndicatorsByYearAndRegion"

	indicators, err := r.getRegionalIndicatorCounts(ctx, regionID, fromYear, toYear)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	cached := r.tryRegionalTrendsFromCache(ctx, regionID, fromYear, toYear)
	if cached != nil {
		return &RegionalTrendsResult{
			RegionID:               regionID,
			RegionName:             r.getRegionName(regionID),
			Indicators:             indicators,
			ContractsByYear:        cached.ContractsByYear,
			Contracts10MByYears:    cached.Contracts10MByYears,
			DirectContractsByYears: cached.DirectContractsByYears,
			Items100KByYears:       cached.Items100KByYears,
			UniquePairsByYears:     cached.UniquePairsByYears,
		}, nil
	}

	return &RegionalTrendsResult{
		RegionID:               regionID,
		RegionName:             r.getRegionName(regionID),
		Indicators:             indicators,
		ContractsByYear:        []YearCount{},
		Contracts10MByYears:    []YearCount{},
		DirectContractsByYears: []YearCount{},
		Items100KByYears:       []YearCount{},
		UniquePairsByYears:     []YearCount{},
	}, nil
}

func (r *Repository) tryRegionalTrendsFromCache(
	ctx context.Context,
	regionID int32,
	fromYear, toYear int32,
) *RegionalTrendsResult {
	query := `
		SELECT fin_year, contracts_count, contracts_10m_count,
		       direct_contracts_count, items_100k_count, unique_pairs_count
		FROM analytics_regional_trends
		WHERE region_id = $1 AND fin_year >= $2 AND fin_year <= $3
		ORDER BY fin_year ASC
	`

	rows, err := r.pool.Query(ctx, query, regionID, fromYear, toYear)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var contractsByYear, contracts10M, directContracts, items100K, uniquePairs []YearCount

	for rows.Next() {
		var finYear int32
		var contracts, c10m, direct, i100k, pairs int64
		if scanErr := rows.Scan(
			&finYear,
			&contracts,
			&c10m,
			&direct,
			&i100k,
			&pairs,
		); scanErr != nil {
			return nil
		}
		contractsByYear = append(contractsByYear, YearCount{Year: finYear, Count: contracts})
		contracts10M = append(contracts10M, YearCount{Year: finYear, Count: c10m})
		directContracts = append(directContracts, YearCount{Year: finYear, Count: direct})
		items100K = append(items100K, YearCount{Year: finYear, Count: i100k})
		uniquePairs = append(uniquePairs, YearCount{Year: finYear, Count: pairs})
	}

	if len(contractsByYear) == 0 {
		return nil
	}

	return &RegionalTrendsResult{
		ContractsByYear:        contractsByYear,
		Contracts10MByYears:    contracts10M,
		DirectContractsByYears: directContracts,
		Items100KByYears:       items100K,
		UniquePairsByYears:     uniquePairs,
	}
}

func (r *Repository) getRegionalIndicatorCounts(
	ctx context.Context,
	regionID int32,
	fromYear, toYear int32,
) ([]IndicatorYearData, error) {
	query := getRegionalIndicatorsQuery()

	rows, err := r.pool.Query(ctx, query, StatusPending, regionID, fromYear, toYear)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	indicatorMap := make(map[string]*IndicatorYearData)
	for rows.Next() {
		var indicator, label string
		var year int32
		var count int64
		if scanErr := rows.Scan(&indicator, &label, &year, &count); scanErr != nil {
			return nil, scanErr
		}

		if _, exists := indicatorMap[indicator]; !exists {
			indicatorMap[indicator] = &IndicatorYearData{
				Indicator: indicator,
				Label:     label,
				Years:     []YearCount{},
			}
		}
		indicatorMap[indicator].Years = append(
			indicatorMap[indicator].Years,
			YearCount{Year: year, Count: count},
		)
	}

	indicatorOrder := []string{
		"CONTRACT_SUM_INCREASE", "SUPER_DUMPING", "MINIMAL_DUMPING",
		"ACCELERATED_PAYMENTS", "ANOMALOUS_PRICES", "CONTRACT_FRAGMENTATION",
		"PARTNERSHIP_INTENSITY", "JOINT_BIDDERS",
	}
	result := make([]IndicatorYearData, 0, len(indicatorOrder))
	for _, ind := range indicatorOrder {
		if data, exists := indicatorMap[ind]; exists {
			result = append(result, *data)
		}
	}
	return result, nil
}

func getRegionalIndicatorsQuery() string {
	return `
		WITH all_indicators AS (
			SELECT 'CONTRACT_SUM_INCREASE' as indicator, 'Увеличение суммы договора' as label, year, COUNT(*) as count
			FROM indicators.contract_sum_increase WHERE status = $1 AND region_id = $2 AND year >= $3 AND year <= $4 AND hidden = false GROUP BY year
			UNION ALL
			SELECT 'SUPER_DUMPING', 'Сверх демпинговые договора', year, COUNT(*) FROM indicators.super_dumping WHERE status = $1 AND region_id = $2 AND year >= $3 AND year <= $4 AND hidden = false GROUP BY year
			UNION ALL
			SELECT 'MINIMAL_DUMPING', 'Минимальные демпинговые договора', year, COUNT(*) FROM indicators.minimal_dumping WHERE status = $1 AND region_id = $2 AND year >= $3 AND year <= $4 AND hidden = false GROUP BY year
			UNION ALL
			SELECT 'ACCELERATED_PAYMENTS', 'Ускоренное согласование оплаты', year, COUNT(*) FROM indicators.accelerated_payments WHERE status = $1 AND region_id = $2 AND year >= $3 AND year <= $4 AND hidden = false GROUP BY year
			UNION ALL
			SELECT 'ANOMALOUS_PRICES', 'Аномальные цены', year, COUNT(*) FROM indicators.anomalous_prices WHERE status = $1 AND region_id = $2 AND year >= $3 AND year <= $4 AND hidden = false GROUP BY year
			UNION ALL
			SELECT 'CONTRACT_FRAGMENTATION', 'Фрагментация договора', year, COUNT(*) FROM indicators.contract_fragmentation WHERE status = $1 AND region_id = $2 AND year >= $3 AND year <= $4 AND hidden = false GROUP BY year
			UNION ALL
			SELECT 'SEASONAL_YEAR_END_SPIKE', 'Сезонный всплеск в конце года', year, COUNT(*) FROM indicators.seasonal_year_end_spike WHERE status = $1 AND region_id = $2 AND year >= $3 AND year <= $4 AND hidden = false GROUP BY year
			UNION ALL
			SELECT 'DUPLICATE_PLAN_COSTS', 'Дублирование затрат в планах', year, COUNT(*) FROM indicators.duplicate_plan_costs WHERE status = $1 AND region_id = $2 AND year >= $3 AND year <= $4 AND hidden = false GROUP BY year
			UNION ALL
			SELECT 'UNIT_QUANTITY_ANOMALIES', 'Аномалии цены за единицу ТРУ', year, COUNT(*) FROM indicators.unit_quantity_anomalies WHERE status = $1 AND region_id = $2 AND year >= $3 AND year <= $4 AND hidden = false GROUP BY year
			UNION ALL
			SELECT 'PARTNERSHIP_INTENSITY', 'Анализ интенсивности партнерства', year, COUNT(*) FROM partnerships.partnership_intensity_years WHERE status = $1 AND region_id = $2 AND year >= $3 AND year <= $4 AND hidden = false GROUP BY year
			UNION ALL
			SELECT 'JOINT_BIDDERS', 'Совместные участия в тендерах', year, COUNT(*) FROM partnerships.joint_bidders_2_years WHERE status = $1 AND region_id = $2 AND year >= $3 AND year <= $4 AND hidden = false GROUP BY year
		)
		SELECT indicator, label, year, count FROM all_indicators ORDER BY indicator, year
	`
}

// getRegionName returns the Russian name for a region ID.
func (r *Repository) getRegionName(regionID int32) string {
	names := map[int32]string{
		1:  "г. Астана",
		2:  "г. Алматы",
		3:  "г. Шымкент",
		4:  "Область Абай",
		5:  "Акмолинская обл.",
		6:  "Актюбинская обл.",
		7:  "Алматинская обл.",
		8:  "Атырауская обл.",
		9:  "ВКО",
		10: "Жамбылская обл.",
		11: "Жетісу",
		12: "ЗКО",
		13: "Карагандинская обл.",
		14: "Костанайская обл.",
		15: "Кызылординская обл.",
		16: "Мангистауская обл.",
		17: "Павлодарская обл.",
		18: "СКО",
		19: "Туркестанская обл.",
		20: "Ұлытау",
	}
	if name, ok := names[regionID]; ok {
		return name
	}
	return ""
}
