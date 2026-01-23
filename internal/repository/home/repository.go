package home

import (
	"context"
	"strconv"
	"time"

	sq "github.com/Masterminds/squirrel"

	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/region"
	"github.com/DACA-Project/daca-api/internal/tools/database"
)

// Status constants for indicator records.
const (
	StatusPending    = 1
	StatusInProgress = 2
	StatusResolved   = 3
	StatusRejected   = 4
)

// Materialized view names.
const (
	MVTenderCompetition        = "mv_tender_competition_by_year"
	MVPartnershipByTradeMethod = "mv_partnership_by_trade_method"
)

// Money formatting thresholds.
const (
	million  = 1000000
	thousand = 1000
)

// Repository handles database operations for the home/dashboard functionality.
type Repository struct {
	pool database.DBPool
}

// NewRepository creates a new home repository instance.
func NewRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}

// IndicatorStatusCounts holds the count of records by status for an indicator.
type IndicatorStatusCounts struct {
	Pending    int64
	InProgress int64
	Resolved   int64
	Rejected   int64
}

// IndicatorSummary contains summary data for an indicator.
type IndicatorSummary struct {
	Indicator   string
	Label       string
	Route       string
	Counts      IndicatorStatusCounts
	LastUpdated *time.Time
}

// MyTask represents a task in progress assigned to the current user.
type MyTask struct {
	Indicator   string
	EntityID    int64
	Description string
	MainValue   string
	AssignedAt  time.Time
	RegionID    int32
}

// ActivityItem represents an activity event.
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

// DecisionItem represents a resolved or rejected record.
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
	TableName     string
	Indicator     string
	Label         string
	Route         string
	JobName       string
	DescColumn    string // Column for description
	MainValColumn string // Column for main value (percentage, etc.)
	IsAggregated  bool   // True for aggregated tables that use year=0 filter
}

// getIndicatorTables returns indicator tables for dashboard summary.
// Excludes aggregated indicators (customer_supplier_pairs, frequent_cobidders)
// that don't have meaningful per-year data for dashboard display.
func getIndicatorTables() []indicatorTable {
	return []indicatorTable{
		{
			TableName:     "indicators.contract_sum_increase",
			Indicator:     "CONTRACT_SUM_INCREASE",
			Label:         "Увеличение суммы договора",
			Route:         "/indicators/CONTRACT_SUM_INCREASE",
			JobName:       "contract_sum_increase",
			DescColumn:    "supplier_bin",
			MainValColumn: "contract_sum_diff_percent",
		},
		{
			TableName:     "indicators.super_dumping",
			Indicator:     "SUPER_DUMPING",
			Label:         "Сверх демпинговые договора",
			Route:         "/indicators/SUPER_DUMPING",
			JobName:       "super_dumping",
			DescColumn:    "supplier_bin",
			MainValColumn: "dumping_percentage",
		},
		{
			TableName:     "indicators.minimal_dumping",
			Indicator:     "MINIMAL_DUMPING",
			Label:         "Минимальные демпинговые договора",
			Route:         "/indicators/MINIMAL_DUMPING",
			JobName:       "minimal_dumping",
			DescColumn:    "supplier_bin",
			MainValColumn: "dumping_percentage",
		},
		{
			TableName:     "indicators.accelerated_payments",
			Indicator:     "ACCELERATED_PAYMENTS",
			Label:         "Ускоренное согласование оплаты",
			Route:         "/indicators/ACCELERATED_PAYMENTS",
			JobName:       "accelerated_payments",
			DescColumn:    "supplier_bin",
			MainValColumn: "pay_sum",
		},
		{
			TableName:     "indicators.anomalous_prices",
			Indicator:     "ANOMALOUS_PRICES",
			Label:         "Аномальные цены",
			Route:         "/indicators/ANOMALOUS_PRICES",
			JobName:       "anomalous_prices",
			DescColumn:    "ref_enstru_code",
			MainValColumn: "enstru_deviation_pct",
		},
		{
			TableName:     "indicators.contract_fragmentation",
			Indicator:     "CONTRACT_FRAGMENTATION",
			Label:         "Фрагментация договора",
			Route:         "/indicators/CONTRACT_FRAGMENTATION",
			JobName:       "contract_fragmentation",
			DescColumn:    "ref_enstru_code",
			MainValColumn: "total_sum",
		},
	}
}

// getAggregatedIndicatorTables returns aggregated indicator tables
// that are analyzed over all time periods (uses _years tables with year=0).
func getAggregatedIndicatorTables() []indicatorTable {
	return []indicatorTable{
		{
			TableName:     "partnerships.partnership_intensity_years",
			Indicator:     "PARTNERSHIP_INTENSITY",
			Label:         "Анализ интенсивности партнерства",
			Route:         "/indicators/PARTNERSHIP_INTENSITY",
			JobName:       "partnership_intensity",
			DescColumn:    "supplier_bin",
			MainValColumn: "count",
			IsAggregated:  true,
		},
		{
			TableName:     "partnerships.joint_bidders_2_years",
			Indicator:     "JOINT_BIDDERS",
			Label:         "Частые совместные участники",
			Route:         "/indicators/JOINT_BIDDERS",
			JobName:       "joint_bidders",
			DescColumn:    "participant_bin_1",
			MainValColumn: "max_percentage",
			IsAggregated:  true,
		},
	}
}

// getAllIndicatorTables returns all indicator tables (both regular and aggregated).
func getAllIndicatorTables() []indicatorTable {
	tables := getIndicatorTables()
	tables = append(tables, getAggregatedIndicatorTables()...)
	return tables
}

// getIndicatorTablesWithYear returns indicator tables that have a year column.
// This includes regular indicator tables and _years versions of aggregated tables.
func getIndicatorTablesWithYear() []indicatorTable {
	tables := getIndicatorTables()
	// Add _years versions of aggregated tables
	tables = append(tables, []indicatorTable{
		{
			TableName:     "partnerships.partnership_intensity_years",
			Indicator:     "PARTNERSHIP_INTENSITY",
			Label:         "Анализ интенсивности партнерства",
			Route:         "/indicators/PARTNERSHIP_INTENSITY",
			JobName:       "partnership_intensity",
			DescColumn:    "supplier_bin",
			MainValColumn: "count",
		},
		{
			TableName:     "partnerships.joint_bidders_2_years",
			Indicator:     "JOINT_BIDDERS",
			Label:         "Частые совместные участники",
			Route:         "/indicators/JOINT_BIDDERS",
			JobName:       "joint_bidders",
			DescColumn:    "participant_bin_1",
			MainValColumn: "max_percentage",
		},
	}...)
	return tables
}

// GetIndicatorsSummary returns status counts for all indicators.
func (r *Repository) GetIndicatorsSummary(
	ctx context.Context,
	regions region.Regions,
	year int32,
) ([]IndicatorSummary, error) {
	tables := getIndicatorTables()
	results := make([]IndicatorSummary, 0, len(tables))

	for _, table := range tables {
		counts, err := r.getStatusCountsForTable(ctx, table.TableName, regions, year)
		if err != nil {
			return nil, err
		}

		lastUpdated, err := r.getLastUpdatedForJob(ctx, table.JobName)
		if err != nil {
			// Don't fail if job telemetry not found
			lastUpdated = nil
		}

		results = append(results, IndicatorSummary{
			Indicator:   table.Indicator,
			Label:       table.Label,
			Route:       table.Route,
			Counts:      counts,
			LastUpdated: lastUpdated,
		})
	}

	return results, nil
}

// getStatusCountsForTable returns status counts for a specific indicator table.
func (r *Repository) getStatusCountsForTable(
	ctx context.Context,
	tableName string,
	regions region.Regions,
	year int32,
) (IndicatorStatusCounts, error) {
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query := psql.Select(
		"COALESCE(SUM(CASE WHEN status = "+strconv.Itoa(
			StatusPending,
		)+" THEN 1 ELSE 0 END), 0) as pending",
		"COALESCE(SUM(CASE WHEN status = "+strconv.Itoa(
			StatusInProgress,
		)+" THEN 1 ELSE 0 END), 0) as in_progress",
		"COALESCE(SUM(CASE WHEN status = "+strconv.Itoa(
			StatusResolved,
		)+" THEN 1 ELSE 0 END), 0) as resolved",
		"COALESCE(SUM(CASE WHEN status = "+strconv.Itoa(
			StatusRejected,
		)+" THEN 1 ELSE 0 END), 0) as rejected",
	).From(tableName).
		Where(sq.Eq{"hidden": false})

	if len(regions) > 0 {
		query = query.Where(sq.Eq{"region_id": regions.ToInt32s()})
	}

	if year > 0 {
		query = query.Where(sq.Eq{"year": year})
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return IndicatorStatusCounts{}, err
	}

	var counts IndicatorStatusCounts
	err = r.pool.QueryRow(ctx, sql, args...).Scan(
		&counts.Pending,
		&counts.InProgress,
		&counts.Resolved,
		&counts.Rejected,
	)
	if err != nil {
		return IndicatorStatusCounts{}, err
	}

	return counts, nil
}

// getLastUpdatedForJob returns the last successful job completion time.
func (r *Repository) getLastUpdatedForJob(ctx context.Context, jobName string) (*time.Time, error) {
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	sql, args, err := psql.Select("end_time").
		From("job_telemetry").
		Where(sq.Eq{"job_name": jobName, "status": "completed"}).
		OrderBy("end_time DESC").
		Limit(1).
		ToSql()
	if err != nil {
		return nil, err
	}

	var lastUpdated time.Time
	err = r.pool.QueryRow(ctx, sql, args...).Scan(&lastUpdated)
	if err != nil {
		return nil, err
	}

	return &lastUpdated, nil
}

// GetMyTasks returns tasks in progress assigned to a specific user.
// Uses all indicator tables (including aggregated ones).
func (r *Repository) GetMyTasks(
	ctx context.Context,
	username string,
	regions region.Regions,
	limit int32,
) ([]MyTask, int64, error) {
	tables := getAllIndicatorTables()
	var allTasks []MyTask
	var total int64

	for _, table := range tables {
		tasks, count, err := r.getTasksFromTable(ctx, table, username, regions, limit)
		if err != nil {
			return nil, 0, err
		}
		allTasks = append(allTasks, tasks...)
		total += count
	}

	// Sort by assigned_at descending and limit
	if len(allTasks) > int(limit) {
		allTasks = allTasks[:limit]
	}

	return allTasks, total, nil
}

// getTasksFromTable returns tasks from a specific indicator table.
func (r *Repository) getTasksFromTable(
	ctx context.Context,
	table indicatorTable,
	username string,
	regions region.Regions,
	limit int32,
) ([]MyTask, int64, error) {
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	// Build query for tasks
	query := psql.Select(
		"id",
		table.DescColumn,
		table.MainValColumn,
		"COALESCE(assigned_at, NOW()) as assigned_at",
		"region_id",
	).
		From(table.TableName).
		Where(sq.Eq{"status": StatusInProgress}).
		Where(sq.Eq{"assigned_to": username}).
		OrderBy("assigned_at DESC").
		Limit(uint64(limit))

	if len(regions) > 0 {
		query = query.Where(sq.Eq{"region_id": regions.ToInt32s()})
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

		if scanErr := rows.Scan(&task.EntityID, &desc, &mainVal, &task.AssignedAt, &task.RegionID); scanErr != nil {
			return nil, 0, scanErr
		}

		task.Indicator = table.Indicator
		task.Description = desc
		task.MainValue = formatMainValue(mainVal, table.Indicator)

		tasks = append(tasks, task)
	}

	// Get total count
	countQuery := psql.Select("COUNT(*)").
		From(table.TableName).
		Where(sq.Eq{"status": StatusInProgress}).
		Where(sq.Eq{"assigned_to": username})

	if len(regions) > 0 {
		countQuery = countQuery.Where(sq.Eq{"region_id": regions.ToInt32s()})
	}

	countSQL, countArgs, err := countQuery.ToSql()
	if err != nil {
		return nil, 0, err
	}

	var count int64
	err = r.pool.QueryRow(ctx, countSQL, countArgs...).Scan(&count)
	if err != nil {
		return nil, 0, err
	}

	return tasks, count, nil
}

// GetMyActivity returns activity history for a specific user.
func (r *Repository) GetMyActivity(
	ctx context.Context,
	username string,
	limit int32,
) ([]ActivityItem, error) {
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
		return nil, err
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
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
			return nil, scanErr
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
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	// Query indicator_events for status 3 (Done/Resolved) and 4 (Cancelled/Rejected)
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
		return nil, err
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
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

		if scanErr := rows.Scan(&id, &indicator, &indicatorID, &status, &login, &createdAt, &reason); scanErr != nil {
			return nil, scanErr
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
	tables := getAllIndicatorTables()
	var allTasks []MyTask
	var total int64

	for _, table := range tables {
		tasks, count, err := r.getAllTasksFromTable(ctx, table, regions, assignedTo, limit)
		if err != nil {
			return nil, 0, err
		}
		allTasks = append(allTasks, tasks...)
		total += count
	}

	if len(allTasks) > int(limit) {
		allTasks = allTasks[:limit]
	}

	return allTasks, total, nil
}

// getAllTasksFromTable returns all tasks from a specific table (admin).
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
		"COALESCE(assigned_at, NOW()) as assigned_at",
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

		if scanErr := rows.Scan(&task.EntityID, &desc, &mainVal, &task.AssignedAt, &task.RegionID, &assignedToVal); scanErr != nil {
			return nil, 0, scanErr
		}

		task.Indicator = table.Indicator
		task.Description = desc
		task.MainValue = formatMainValue(mainVal, table.Indicator)

		tasks = append(tasks, task)
	}

	// Count total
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
		return nil, err
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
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
			return nil, scanErr
		}

		item.Action = statusToAction(status)
		items = append(items, item)
	}

	return items, nil
}

// GetAvailableYears returns available financial years from contract_diffs.
func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	sql, args, err := psql.Select("DISTINCT year").
		From("indicators.contract_sum_increase").
		Where(sq.Eq{"hidden": false}).
		Where(sq.Gt{"year": 0}).
		OrderBy("year DESC").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var years []int32
	for rows.Next() {
		var year int32
		if scanErr := rows.Scan(&year); scanErr != nil {
			return nil, scanErr
		}
		years = append(years, year)
	}

	return years, nil
}

// formatMainValue formats the main value based on indicator type.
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

// statusToAction converts status code to action string.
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

// IndicatorYearData holds counts per year for an indicator.
type IndicatorYearData struct {
	Indicator string
	Label     string
	Years     []YearCount
}

// YearCount holds the count for a specific year.
type YearCount struct {
	Year  int32
	Count int64
}

// RegionIndicatorData holds indicator counts for a region.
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

// IndicatorCount holds count for a specific indicator.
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
	// Try cache table first
	if result := r.tryIndicatorsByYearFromCache(ctx, fromYear, toYear); result != nil {
		return result, nil
	}

	// Fall back to direct query - use tables that have year column
	tables := getIndicatorTablesWithYear()
	results := make([]IndicatorYearData, 0, len(tables))

	for _, table := range tables {
		yearCounts, err := r.getYearCountsForTable(ctx, table.TableName, fromYear, toYear)
		if err != nil {
			return nil, err
		}

		results = append(results, IndicatorYearData{
			Indicator: table.Indicator,
			Label:     table.Label,
			Years:     yearCounts,
		})
	}

	return results, nil
}

// tryIndicatorsByYearFromCache tries to get indicator by year data from cache table.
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

	// Group by indicator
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
				Years:     make([]YearCount, 0),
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

	// Build result in order
	results := make([]IndicatorYearData, 0, len(indicatorOrder))
	for _, ind := range indicatorOrder {
		results = append(results, *indicatorMap[ind])
	}

	return results
}

// getYearCountsForTable returns counts by year for a specific indicator table.
func (r *Repository) getYearCountsForTable(
	ctx context.Context,
	tableName string,
	fromYear, toYear int32,
) ([]YearCount, error) {
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query := psql.Select("year", "COUNT(*) as count").
		From(tableName).
		Where(sq.Eq{"status": StatusPending}).
		Where(sq.Eq{"hidden": false}).
		Where(sq.GtOrEq{"year": fromYear}).
		Where(sq.LtOrEq{"year": toYear}).
		GroupBy("year").
		OrderBy("year ASC")

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var counts []YearCount
	for rows.Next() {
		var yc YearCount
		if scanErr := rows.Scan(&yc.Year, &yc.Count); scanErr != nil {
			return nil, scanErr
		}
		counts = append(counts, yc)
	}

	return counts, nil
}

// GetIndicatorsByRegion returns aggregated indicator counts grouped by region.
func (r *Repository) GetIndicatorsByRegion(
	ctx context.Context,
	year *int32,
) ([]RegionIndicatorData, error) {
	// Try cache table first (only for queries without year filter)
	if year == nil {
		if result := r.tryIndicatorsByRegionFromCache(ctx); result != nil {
			return result, nil
		}
	}

	// Fall back to direct query
	// First, get all regions from the regions table
	regions, err := r.getAllRegions(ctx)
	if err != nil {
		return nil, err
	}

	tables := getAllIndicatorTables()
	results := make([]RegionIndicatorData, 0, len(regions))

	for _, reg := range regions {
		indicators := make([]IndicatorCount, 0, len(tables))

		for _, table := range tables {
			count, countErr := r.getRegionCountForTable(ctx, table, reg.RegionID, year)
			if countErr != nil {
				return nil, countErr
			}
			indicators = append(indicators, IndicatorCount{
				Indicator: table.Indicator,
				Label:     table.Label,
				Count:     count,
			})
		}

		totalContracts, totalErr := r.getRegionContractsCount(ctx, reg.RegionID, year)
		if totalErr != nil {
			return nil, totalErr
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

// tryIndicatorsByRegionFromCache tries to get indicator by region data from cache table.
func (r *Repository) tryIndicatorsByRegionFromCache(ctx context.Context) []RegionIndicatorData {
	query := `
		SELECT region_id, region_name, indicator, label, pending_count, total_contracts,
			   COALESCE(contracts_10m_count, 0), COALESCE(direct_contracts_count, 0),
			   COALESCE(items_100k_count, 0), COALESCE(unique_pairs_count, 0)
		FROM analytics_indicators_by_region
		ORDER BY region_id, indicator
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil
	}
	defer rows.Close()

	// Group by region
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

	// Build result in order
	results := make([]RegionIndicatorData, 0, len(regionOrder))
	for _, regionID := range regionOrder {
		results = append(results, *regionMap[regionID])
	}

	return results
}

// regionInfo holds region ID and name.
type regionInfo struct {
	RegionID   int32
	RegionName string
}

// getAllRegions returns all regions from the regions table.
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

// getRegionCountForTable returns count for a specific indicator in a specific region.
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

	// For aggregated tables, use year=0 for all-time data
	if table.IsAggregated {
		query = query.Where(sq.Eq{"year": 0})
	} else if year != nil && *year > 0 {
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
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query := psql.Select("COUNT(*)").
		From("contracts").
		Where(sq.Eq{"region_id": regionID})

	if year != nil && *year > 0 {
		query = query.Where(sq.Eq{"fin_year": *year})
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

// === Market Statistics ===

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

// MarketStatsResult holds the full market statistics result.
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
	// Try cache table first
	if result := r.tryMarketStatsFromCache(ctx, fromYear, toYear); result != nil {
		return result, nil
	}

	// Fall back to direct query
	query := `
		SELECT
			fin_year,
			COUNT(*) as contract_count,
			COUNT(DISTINCT supplier_bin) as unique_suppliers,
			COUNT(DISTINCT customer_bin) as unique_customers
		FROM contracts
		WHERE fin_year >= $1 AND fin_year <= $2
		GROUP BY fin_year
		ORDER BY fin_year ASC
	`

	rows, err := r.pool.Query(ctx, query, fromYear, toYear)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var years []MarketYearStats
	for rows.Next() {
		var ys MarketYearStats
		if scanErr := rows.Scan(&ys.Year, &ys.ContractCount, &ys.UniqueSuppliers, &ys.UniqueCustomers); scanErr != nil {
			return nil, scanErr
		}
		years = append(years, ys)
	}

	// Query for totals across all years
	totalsQuery := `
		SELECT
			COUNT(*) as total_contracts,
			COUNT(DISTINCT customer_bin) as total_customers,
			COUNT(DISTINCT supplier_bin) as total_suppliers
		FROM contracts
		WHERE fin_year >= $1 AND fin_year <= $2
	`

	var totalContracts, totalCustomers, totalSuppliers int64
	err = r.pool.QueryRow(ctx, totalsQuery, fromYear, toYear).
		Scan(&totalContracts, &totalCustomers, &totalSuppliers)
	if err != nil {
		return nil, err
	}

	return &MarketStatsResult{
		Years:          years,
		TotalContracts: totalContracts,
		TotalCustomers: totalCustomers,
		TotalSuppliers: totalSuppliers,
	}, nil
}

// tryMarketStatsFromCache tries to get market stats from cache table.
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
			&ys.Year, &ys.ContractCount, &ys.UniqueSuppliers, &ys.UniqueCustomers,
			&ys.Contracts10MCount, &ys.DirectContractsCount, &ys.Items100KCount, &ys.UniquePairsCount,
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

// === Tender Competition ===

// TenderCompetitionYearStats holds tender competition stats for a single year.
type TenderCompetitionYearStats struct {
	Year            int32
	AvgParticipants float64
	TotalTenders    int64
}

// directProcurementFilter is a SQL filter clause to exclude direct procurement methods.
const directProcurementFilter = `
	AND c.fakt_trade_name NOT IN (
		'Из одного источника по несостоявшимся закупкам',
		'Из одного источника по несостоявшимся закупкам не ГЗ',
		'Из одного источника путем прямого заключения договора',
		'Из одного источника путем прямого заключения договора (не ГЗ)',
		'Из одного источника путем прямого заключения договора по питанию обучающихся'
	)`

// GetTenderCompetitionByYear returns average participants per tender by year.
// First tries cache table, then materialized view, finally direct query.
// If excludeDirectProcurement is true, excludes direct procurement methods from calculation.
func (r *Repository) GetTenderCompetitionByYear(
	ctx context.Context,
	fromYear, toYear int32,
	excludeDirectProcurement bool,
) ([]TenderCompetitionYearStats, error) {
	// Try cache table first (fast path)
	if stats := r.tryTenderCompetitionFromCache(ctx, fromYear, toYear, excludeDirectProcurement); len(
		stats,
	) > 0 {
		return stats, nil
	}

	// Try materialized view (medium path) - only if not filtering
	if !excludeDirectProcurement {
		if stats := r.tryTenderCompetitionFromMV(ctx, fromYear, toYear); len(stats) > 0 {
			return stats, nil
		}
	}

	return r.getTenderCompetitionDirect(ctx, fromYear, toYear, excludeDirectProcurement)
}

// tryTenderCompetitionFromCache tries to get competition data from cache table.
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

// tryTenderCompetitionFromMV tries to get competition data from materialized view.
func (r *Repository) tryTenderCompetitionFromMV(
	ctx context.Context,
	fromYear, toYear int32,
) []TenderCompetitionYearStats {
	mvQuery := `
		SELECT fin_year, avg_participants, total_tenders
		FROM mv_tender_competition_by_year
		WHERE fin_year >= $1 AND fin_year <= $2
		ORDER BY fin_year ASC
	`

	rows, err := r.pool.Query(ctx, mvQuery, fromYear, toYear)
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

// getTenderCompetitionDirect gets competition data directly from tables.
func (r *Repository) getTenderCompetitionDirect(
	ctx context.Context,
	fromYear, toYear int32,
	excludeDirectProcurement bool,
) ([]TenderCompetitionYearStats, error) {
	filter := ""
	if excludeDirectProcurement {
		filter = directProcurementFilter
	}

	query := `
		WITH tender_counts AS (
			SELECT
				c.fin_year,
				tp.trd_buy_id,
				COUNT(DISTINCT tp.supplier_bin) as participant_count
			FROM tender_participants tp
			JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
			WHERE c.fin_year >= $1 AND c.fin_year <= $2
			` + filter + `
			GROUP BY c.fin_year, tp.trd_buy_id
		)
		SELECT
			fin_year,
			AVG(participant_count) as avg_participants,
			COUNT(DISTINCT trd_buy_id) as total_tenders
		FROM tender_counts
		GROUP BY fin_year
		ORDER BY fin_year ASC
	`

	rows, err := r.pool.Query(ctx, query, fromYear, toYear)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []TenderCompetitionYearStats
	for rows.Next() {
		var s TenderCompetitionYearStats
		if scanErr := rows.Scan(&s.Year, &s.AvgParticipants, &s.TotalTenders); scanErr != nil {
			return nil, scanErr
		}
		stats = append(stats, s)
	}

	return stats, nil
}

// === Tender Participant Distribution ===

// ParticipantCountBucket holds tender count for a participant count bucket.
type ParticipantCountBucket struct {
	ParticipantCount int32
	TenderCount      int64
	Label            string
}

// TenderParticipantDistributionResult holds the distribution result.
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

	// Try cache first (only for queries without year filter)
	if year == nil {
		if result := r.tryParticipantDistributionFromCache(ctx, excludeDirectProcurement); result != nil {
			return result, nil
		}
	}

	// Fall back to direct query
	query, args := r.buildParticipantDistributionQuery(
		year,
		maxParticipants,
		excludeDirectProcurement,
	)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var buckets []ParticipantCountBucket
	var totalTenders int64

	for rows.Next() {
		var bucket int32
		var count int64
		if scanErr := rows.Scan(&bucket, &count); scanErr != nil {
			return nil, scanErr
		}

		label := strconv.Itoa(int(bucket))
		if bucket >= maxParticipants {
			label = strconv.Itoa(int(maxParticipants)) + "+"
		}

		buckets = append(buckets, ParticipantCountBucket{
			ParticipantCount: bucket,
			TenderCount:      count,
			Label:            label,
		})
		totalTenders += count
	}

	return &TenderParticipantDistributionResult{
		Buckets:      buckets,
		TotalTenders: totalTenders,
	}, nil
}

// tryParticipantDistributionFromCache tries to get distribution from cache table.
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
		if scanErr := rows.Scan(&bucket.ParticipantCount, &bucket.TenderCount, &bucket.Label, &total); scanErr != nil {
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

// buildParticipantDistributionQuery builds query for participant distribution.
func (r *Repository) buildParticipantDistributionQuery(
	year *int32,
	maxParticipants int32,
	excludeDirectProcurement bool,
) (string, []any) {
	filter := ""
	if excludeDirectProcurement {
		filter = directProcurementFilter
	}

	// With year filter
	if year != nil && *year > 0 {
		query := `
			WITH tender_counts AS (
				SELECT
					tp.trd_buy_id,
					COUNT(DISTINCT tp.supplier_bin) as participant_count
				FROM tender_participants tp
				JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
				WHERE c.fin_year = $1
				` + filter + `
				GROUP BY tp.trd_buy_id
			),
			bucketed AS (
				SELECT
					CASE
						WHEN participant_count >= $2 THEN $2
						ELSE participant_count::int
					END as bucket,
					COUNT(*) as tender_count
				FROM tender_counts
				GROUP BY bucket
			)
			SELECT bucket, tender_count
			FROM bucketed
			ORDER BY bucket ASC
		`
		return query, []any{*year, maxParticipants}
	}

	// Without year filter, need to join with contracts if filtering
	if excludeDirectProcurement {
		query := `
			WITH tender_counts AS (
				SELECT
					tp.trd_buy_id,
					COUNT(DISTINCT tp.supplier_bin) as participant_count
				FROM tender_participants tp
				JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
				WHERE 1=1
				` + filter + `
				GROUP BY tp.trd_buy_id
			),
			bucketed AS (
				SELECT
					CASE
						WHEN participant_count >= $1 THEN $1
						ELSE participant_count::int
					END as bucket,
					COUNT(*) as tender_count
				FROM tender_counts
				GROUP BY bucket
			)
			SELECT bucket, tender_count
			FROM bucketed
			ORDER BY bucket ASC
		`
		return query, []any{maxParticipants}
	}

	// Simple query without contract join
	query := `
		WITH tender_counts AS (
			SELECT
				trd_buy_id,
				COUNT(DISTINCT supplier_bin) as participant_count
			FROM tender_participants
			GROUP BY trd_buy_id
		),
		bucketed AS (
			SELECT
				CASE
					WHEN participant_count >= $1 THEN $1
					ELSE participant_count::int
				END as bucket,
				COUNT(*) as tender_count
			FROM tender_counts
			GROUP BY bucket
		)
		SELECT bucket, tender_count
		FROM bucketed
		ORDER BY bucket ASC
	`
	return query, []any{maxParticipants}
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
	if threshold <= 0 {
		threshold = 70
	}

	// Select the appropriate _years table based on participant count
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
		return nil, err
	}

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []HighRiskCobiddersYearStats
	for rows.Next() {
		var s HighRiskCobiddersYearStats
		if scanErr := rows.Scan(&s.Year, &s.PairCount); scanErr != nil {
			return nil, scanErr
		}
		stats = append(stats, s)
	}

	return stats, nil
}

// === Partnership by Trade Method ===

// TradeMethodPartnershipData holds partnership data for a single trade method.
type TradeMethodPartnershipData struct {
	TradeMethod string
	Years       []PartnershipYearData
}

// PartnershipYearData holds partnership count for a single year.
type PartnershipYearData struct {
	Year  int32
	Count int64
}

// PartnershipByTradeMethodResult holds the full result.
type PartnershipByTradeMethodResult struct {
	TradeMethods          []TradeMethodPartnershipData
	AvailableTradeMethods []string
}

// buildPartnershipResult constructs the result from trade method map.
func buildPartnershipResult(
	tradeMethodMap map[string][]PartnershipYearData,
	availableTradeMethods []string,
) *PartnershipByTradeMethodResult {
	tradeMethods := make([]TradeMethodPartnershipData, 0, len(availableTradeMethods))
	for _, tm := range availableTradeMethods {
		years := tradeMethodMap[tm]
		if years == nil {
			years = []PartnershipYearData{}
		}
		tradeMethods = append(tradeMethods, TradeMethodPartnershipData{
			TradeMethod: tm,
			Years:       years,
		})
	}
	return &PartnershipByTradeMethodResult{
		TradeMethods:          tradeMethods,
		AvailableTradeMethods: availableTradeMethods,
	}
}

// queryPartnershipData executes a partnership query and returns the result.
func (r *Repository) queryPartnershipData(
	ctx context.Context, query string, fromYear, toYear int32,
) (*PartnershipByTradeMethodResult, bool) {
	rows, err := r.pool.Query(ctx, query, fromYear, toYear)
	if err != nil {
		return nil, false
	}
	defer rows.Close()

	tradeMethodMap := make(map[string][]PartnershipYearData)
	availableMethodsSet := make(map[string]bool)

	for rows.Next() {
		var tm string
		var year int32
		var count int64
		if scanErr := rows.Scan(&tm, &year, &count); scanErr != nil {
			return nil, false
		}
		availableMethodsSet[tm] = true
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
	return buildPartnershipResult(tradeMethodMap, availableTradeMethods), true
}

// getPartnershipFromMV tries to get partnership data from materialized view.
func (r *Repository) getPartnershipFromMV(
	ctx context.Context, fromYear, toYear int32,
) (*PartnershipByTradeMethodResult, bool) {
	const mvQuery = `
		SELECT trade_method, year, pair_count
		FROM mv_partnership_by_trade_method
		WHERE year >= $1 AND year <= $2
		ORDER BY trade_method, year`
	return r.queryPartnershipData(ctx, mvQuery, fromYear, toYear)
}

// GetPartnershipByTradeMethod returns partnership indicators grouped by trade method and year.
func (r *Repository) GetPartnershipByTradeMethod(
	ctx context.Context, fromYear, toYear int32,
) (*PartnershipByTradeMethodResult, error) {
	// Try cache table first (fast path)
	if result, ok := r.getPartnershipFromCache(ctx, fromYear, toYear); ok {
		return result, nil
	}

	// Fallback: materialized view
	if result, ok := r.getPartnershipFromMV(ctx, fromYear, toYear); ok {
		return result, nil
	}

	// Fallback: direct query (slowest, use only if cache and MV are empty)
	availableTradeMethods, err := r.getAvailableTradeMethods(ctx, fromYear, toYear)
	if err != nil {
		return nil, err
	}

	tradeMethodMap, err := r.getPartnershipCounts(ctx, fromYear, toYear)
	if err != nil {
		return nil, err
	}

	return buildPartnershipResult(tradeMethodMap, availableTradeMethods), nil
}

// getPartnershipFromCache tries to get partnership data from cache table.
func (r *Repository) getPartnershipFromCache(
	ctx context.Context, fromYear, toYear int32,
) (*PartnershipByTradeMethodResult, bool) {
	const cacheQuery = `
		SELECT trade_method, fin_year, pair_count
		FROM analytics_partnership_by_trade_method
		WHERE fin_year >= $1 AND fin_year <= $2
		ORDER BY trade_method, fin_year`
	return r.queryPartnershipData(ctx, cacheQuery, fromYear, toYear)
}

// getAvailableTradeMethods returns distinct trade methods for the year range.
func (r *Repository) getAvailableTradeMethods(
	ctx context.Context, fromYear, toYear int32,
) ([]string, error) {
	const query = `
		SELECT DISTINCT fakt_trade_name FROM contracts
		WHERE fakt_trade_name != '' AND fin_year >= $1 AND fin_year <= $2
		ORDER BY fakt_trade_name`

	rows, err := r.pool.Query(ctx, query, fromYear, toYear)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var methods []string
	for rows.Next() {
		var tm string
		if scanErr := rows.Scan(&tm); scanErr != nil {
			return nil, scanErr
		}
		methods = append(methods, tm)
	}
	return methods, nil
}

// getPartnershipCounts returns partnership counts by trade method and year.
func (r *Repository) getPartnershipCounts(
	ctx context.Context, fromYear, toYear int32,
) (map[string][]PartnershipYearData, error) {
	const query = `
		WITH pair_contracts AS (
			SELECT DISTINCT pi.id as pair_id, pi.year, c.fakt_trade_name
			FROM partnerships.partnership_intensity_years pi
			JOIN contracts c ON c.customer_bin = pi.customer_bin
				AND c.supplier_bin = pi.supplier_bin AND c.fin_year = pi.year
			WHERE pi.year >= $1 AND pi.year <= $2 AND c.fakt_trade_name != ''
		)
		SELECT fakt_trade_name, year, COUNT(DISTINCT pair_id) as pair_count
		FROM pair_contracts GROUP BY fakt_trade_name, year ORDER BY fakt_trade_name, year`

	rows, err := r.pool.Query(ctx, query, fromYear, toYear)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string][]PartnershipYearData)
	for rows.Next() {
		var tm string
		var year int32
		var count int64
		if scanErr := rows.Scan(&tm, &year, &count); scanErr != nil {
			return nil, scanErr
		}
		result[tm] = append(result[tm], PartnershipYearData{Year: year, Count: count})
	}
	return result, nil
}

// RefreshAnalyticsMaterializedViews refreshes all analytics materialized views.
// This should be called periodically by a cronjob.
func (r *Repository) RefreshAnalyticsMaterializedViews(ctx context.Context) error {
	views := []string{MVTenderCompetition, MVPartnershipByTradeMethod}

	for _, view := range views {
		// REFRESH MATERIALIZED VIEW CONCURRENTLY allows reads during refresh
		// but requires a unique index on the view
		query := "REFRESH MATERIALIZED VIEW CONCURRENTLY " + view
		if _, err := r.pool.Exec(ctx, query); err != nil {
			// Try non-concurrent refresh if concurrent fails
			query = "REFRESH MATERIALIZED VIEW " + view
			if _, err = r.pool.Exec(ctx, query); err != nil {
				return err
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
	indicators, err := r.getRegionalIndicatorCounts(ctx, regionID, fromYear, toYear)
	if err != nil {
		return nil, err
	}

	// Try cache table first for contract stats (fast path)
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

	// Fallback to direct queries (slow path)
	contractsByYear, err := r.getContractsByYearForRegion(ctx, regionID, fromYear, toYear)
	if err != nil {
		return nil, err
	}

	contracts10M, err := r.getContracts10MByYearForRegion(ctx, regionID, fromYear, toYear)
	if err != nil {
		return nil, err
	}

	directContracts, err := r.getDirectContractsByYearForRegion(ctx, regionID, fromYear, toYear)
	if err != nil {
		return nil, err
	}

	// Skip items100K in fallback - too slow without cache
	items100K := []YearCount{}

	uniquePairs, err := r.getUniquePairsByYearForRegion(ctx, regionID, fromYear, toYear)
	if err != nil {
		return nil, err
	}

	return &RegionalTrendsResult{
		RegionID:               regionID,
		RegionName:             r.getRegionName(regionID),
		Indicators:             indicators,
		ContractsByYear:        contractsByYear,
		Contracts10MByYears:    contracts10M,
		DirectContractsByYears: directContracts,
		Items100KByYears:       items100K,
		UniquePairsByYears:     uniquePairs,
	}, nil
}

// tryRegionalTrendsFromCache tries to get regional trends from cache table.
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
		if scanErr := rows.Scan(&finYear, &contracts, &c10m, &direct, &i100k, &pairs); scanErr != nil {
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

// getRegionalIndicatorCounts fetches all indicator counts for a region using a single UNION ALL query.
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

	// Build ordered result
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

// getRegionalIndicatorsQuery returns the UNION ALL query for regional indicator counts.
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
			SELECT 'PARTNERSHIP_INTENSITY', 'Анализ интенсивности партнерства', year, COUNT(*) FROM partnerships.partnership_intensity_years WHERE status = $1 AND region_id = $2 AND year >= $3 AND year <= $4 AND hidden = false GROUP BY year
			UNION ALL
			SELECT 'JOINT_BIDDERS', 'Частые совместные участники', year, COUNT(*) FROM partnerships.joint_bidders_2_years WHERE status = $1 AND region_id = $2 AND year >= $3 AND year <= $4 AND hidden = false GROUP BY year
		)
		SELECT indicator, label, year, count FROM all_indicators ORDER BY indicator, year
	`
}

// getContractsByYearForRegion returns contract counts by year for a specific region.
func (r *Repository) getContractsByYearForRegion(
	ctx context.Context,
	regionID int32,
	fromYear, toYear int32,
) ([]YearCount, error) {
	query := `
		SELECT fin_year, COUNT(*) as count
		FROM contracts
		WHERE region_id = $1 AND fin_year >= $2 AND fin_year <= $3
		GROUP BY fin_year
		ORDER BY fin_year ASC
	`

	rows, err := r.pool.Query(ctx, query, regionID, fromYear, toYear)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var counts []YearCount
	for rows.Next() {
		var yc YearCount
		if scanErr := rows.Scan(&yc.Year, &yc.Count); scanErr != nil {
			return nil, scanErr
		}
		counts = append(counts, yc)
	}

	return counts, nil
}

// getContracts10MByYearForRegion returns contracts >= 10M by year for a region.
func (r *Repository) getContracts10MByYearForRegion(
	ctx context.Context,
	regionID int32,
	fromYear, toYear int32,
) ([]YearCount, error) {
	query := `
		SELECT fin_year, COUNT(*) as count
		FROM contracts
		WHERE region_id = $1 AND fin_year >= $2 AND fin_year <= $3
		  AND (contract_sum >= 10000000 OR fakt_sum >= 10000000)
		GROUP BY fin_year
		ORDER BY fin_year ASC
	`
	return r.queryYearCounts(ctx, query, regionID, fromYear, toYear)
}

// getDirectContractsByYearForRegion returns direct procurement contracts by year for a region.
func (r *Repository) getDirectContractsByYearForRegion(
	ctx context.Context,
	regionID int32,
	fromYear, toYear int32,
) ([]YearCount, error) {
	query := `
		SELECT fin_year, COUNT(*) as count
		FROM contracts
		WHERE region_id = $1 AND fin_year >= $2 AND fin_year <= $3
		  AND (fakt_trade_name ILIKE '%прямо%' OR fakt_trade_name ILIKE '%одного источника%')
		GROUP BY fin_year
		ORDER BY fin_year ASC
	`
	return r.queryYearCounts(ctx, query, regionID, fromYear, toYear)
}

// getUniquePairsByYearForRegion returns unique customer-supplier pairs by year for a region.
func (r *Repository) getUniquePairsByYearForRegion(
	ctx context.Context,
	regionID int32,
	fromYear, toYear int32,
) ([]YearCount, error) {
	query := `
		SELECT fin_year, COUNT(DISTINCT (customer_bin, supplier_bin)) as count
		FROM contracts
		WHERE region_id = $1 AND fin_year >= $2 AND fin_year <= $3
		  AND customer_bin IS NOT NULL AND supplier_bin IS NOT NULL
		GROUP BY fin_year
		ORDER BY fin_year ASC
	`
	return r.queryYearCounts(ctx, query, regionID, fromYear, toYear)
}

// queryYearCounts is a helper to query year counts.
func (r *Repository) queryYearCounts(
	ctx context.Context,
	query string,
	regionID int32,
	fromYear, toYear int32,
) ([]YearCount, error) {
	rows, err := r.pool.Query(ctx, query, regionID, fromYear, toYear)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var counts []YearCount
	for rows.Next() {
		var yc YearCount
		if scanErr := rows.Scan(&yc.Year, &yc.Count); scanErr != nil {
			return nil, scanErr
		}
		counts = append(counts, yc)
	}
	return counts, nil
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
