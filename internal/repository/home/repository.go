package home

import (
	"context"
	"strconv"
	"time"

	sq "github.com/Masterminds/squirrel"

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
}

// getIndicatorTables returns all indicator tables with their metadata.
func getIndicatorTables() []indicatorTable {
	return []indicatorTable{
		{
			TableName:     "contract_diffs",
			Indicator:     "CONTRACT_DIFF",
			Label:         "Увеличение суммы договора",
			Route:         "/indicators/contract-diff",
			JobName:       "contract_diff",
			DescColumn:    "supplier_bin",
			MainValColumn: "contract_sum_diff_percent",
		},
		{
			TableName:     "dumping_contracts",
			Indicator:     "DUMPING_CONTRACT",
			Label:         "Сверх демпинговые договора",
			Route:         "/indicators/dumping-contracts",
			JobName:       "dumping_contracts",
			DescColumn:    "supplier_bin",
			MainValColumn: "dumping_percentage",
		},
		{
			TableName:     "minimal_dumping_contracts",
			Indicator:     "MINIMAL_DUMPING_CONTRACT",
			Label:         "Минимальные демпинговые договора",
			Route:         "/indicators/minimal-dumping-contracts",
			JobName:       "minimal_dumping_contracts",
			DescColumn:    "supplier_bin",
			MainValColumn: "dumping_percentage",
		},
		{
			TableName:     "problematic_contracts",
			Indicator:     "PROBLEMATIC_CONTRACT",
			Label:         "Ускоренное согласование оплаты",
			Route:         "/indicators/problematic-contracts",
			JobName:       "problematic_contracts",
			DescColumn:    "supplier_bin",
			MainValColumn: "pay_sum",
		},
		{
			TableName:     "customer_supplier_pairs",
			Indicator:     "CUSTOMER_SUPPLIER_PAIR",
			Label:         "Анализ интенсивности партнерства",
			Route:         "/indicators/customer-supplier-pair",
			JobName:       "customer_supplier_pair",
			DescColumn:    "supplier_bin",
			MainValColumn: "count",
		},
		{
			TableName:     "frequent_cobidders",
			Indicator:     "FREQUENT_COBIDDERS",
			Label:         "Частые совместные участники",
			Route:         "/indicators/frequent-cobidders",
			JobName:       "frequent_cobidders",
			DescColumn:    "participant_bin_1",
			MainValColumn: "max_percentage",
		},
		{
			TableName:     "anomalous_prices",
			Indicator:     "ANOMALOUS_PRICES",
			Label:         "Аномальные цены",
			Route:         "/indicators/anomalous-prices",
			JobName:       "anomalous_prices",
			DescColumn:    "ref_enstru_code",
			MainValColumn: "enstru_deviation_pct",
		},
	}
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
	).From(tableName)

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
func (r *Repository) GetMyTasks(
	ctx context.Context,
	username string,
	regions region.Regions,
	limit int32,
) ([]MyTask, int64, error) {
	tables := getIndicatorTables()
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
	tables := getIndicatorTables()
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
		From("contract_diffs").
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
	case "CONTRACT_DIFF",
		"DUMPING_CONTRACT",
		"MINIMAL_DUMPING_CONTRACT",
		"ANOMALOUS_PRICES",
		"FREQUENT_COBIDDERS":
		return formatPercent(val)
	case "PROBLEMATIC_CONTRACT":
		return formatMoney(val)
	case "CUSTOMER_SUPPLIER_PAIR":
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
	RegionID       int32
	RegionName     string
	Indicators     []IndicatorCount
	TotalContracts int64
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
	tables := getIndicatorTables()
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
	// First, get all regions from the regions table
	regions, err := r.getAllRegions(ctx)
	if err != nil {
		return nil, err
	}

	tables := getIndicatorTables()
	results := make([]RegionIndicatorData, 0, len(regions))

	for _, reg := range regions {
		indicators := make([]IndicatorCount, 0, len(tables))

		for _, table := range tables {
			count, err := r.getRegionCountForTable(ctx, table.TableName, reg.RegionID, year)
			if err != nil {
				return nil, err
			}
			indicators = append(indicators, IndicatorCount{
				Indicator: table.Indicator,
				Label:     table.Label,
				Count:     count,
			})
		}

		totalContracts, err := r.getRegionContractsCount(ctx, reg.RegionID, year)
		if err != nil {
			return nil, err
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
	tableName string,
	regionID int32,
	year *int32,
) (int64, error) {
	psql := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)

	query := psql.Select("COUNT(*)").
		From(tableName).
		Where(sq.Eq{"status": StatusPending}).
		Where(sq.Eq{"region_id": regionID})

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
