package refresh_analytics_cache

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

const (
	defaultFromYear = 2016
	defaultToYear   = 2030

	// Status constants for indicator records.
	statusPending = 1
)

// indicatorTable defines an indicator table for cache population.
type indicatorTable struct {
	TableName string
	Indicator string
	Label     string
}

// directProcurementFilter is the SQL filter for excluding direct procurement.
const directProcurementFilter = `
	AND c.fakt_trade_name NOT IN (
		'Из одного источника по несостоявшимся закупкам',
		'Из одного источника по несостоявшимся закупкам не ГЗ',
		'Из одного источника путем прямого заключения договора',
		'Из одного источника путем прямого заключения договора (не ГЗ)',
		'Из одного источника путем прямого заключения договора по питанию обучающихся'
	)
`

func RunRefreshAnalyticsCacheCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	taskCtx, cancel := context.WithTimeout(ctx, config.MaxCronJobTimeout)
	defer cancel()

	if !cfg.Cron.Jobs.RefreshAnalyticsCache.Enabled {
		logger.Error(ctx, "Cron job disabled: refresh analytics cache")
		return
	}

	logger.Info(ctx, "Cron job started: refresh analytics cache")

	// Refresh all cache tables
	refreshers := []struct {
		name string
		fn   func(context.Context, database.DBPool) error
	}{
		{"market_stats", refreshMarketStats},
		{"tender_competition", refreshTenderCompetition},
		{"participant_distribution", refreshParticipantDistribution},
		{"indicators_by_year", refreshIndicatorsByYear},
		{"indicators_by_region", refreshIndicatorsByRegion},
		{"partnership_by_trade_method", refreshPartnershipByTradeMethod},
	}

	for _, r := range refreshers {
		if err := r.fn(taskCtx, pool); err != nil {
			logger.Error(
				ctx,
				fmt.Sprintf("Error refreshing %s cache", r.name),
				logger.WithError(err),
			)
			// Continue with other refreshers instead of stopping
			continue
		}
	}

	logger.Info(ctx, "Cron job completed: refresh analytics cache")
}

func refreshMarketStats(ctx context.Context, pool database.DBPool) error {
	query := `
		INSERT INTO analytics_market_stats (fin_year, contract_count, unique_suppliers, unique_customers)
		SELECT
			fin_year,
			COUNT(*) as contract_count,
			COUNT(DISTINCT supplier_bin) as unique_suppliers,
			COUNT(DISTINCT customer_bin) as unique_customers
		FROM contracts
		WHERE fin_year >= $1 AND fin_year <= $2
		GROUP BY fin_year
		ORDER BY fin_year
		ON CONFLICT (fin_year) DO UPDATE SET
			contract_count = EXCLUDED.contract_count,
			unique_suppliers = EXCLUDED.unique_suppliers,
			unique_customers = EXCLUDED.unique_customers,
			updated_at = NOW()
	`

	_, err := pool.Exec(ctx, query, defaultFromYear, defaultToYear)
	if err != nil {
		return err
	}

	logger.Info(ctx, "Market stats cache refreshed successfully")
	return nil
}

func refreshTenderCompetition(ctx context.Context, pool database.DBPool) error {
	// Refresh for all tenders (exclude_direct_procurement = FALSE)
	queryAll := `
		INSERT INTO analytics_tender_competition (exclude_direct_procurement, fin_year, avg_participants, total_tenders)
		SELECT
			FALSE as exclude_direct_procurement,
			c.fin_year,
			COALESCE(AVG(tp.participant_count), 1) as avg_participants,
			COUNT(DISTINCT c.trd_buy_number_anno) as total_tenders
		FROM contracts c
		LEFT JOIN (
			SELECT trd_buy_id, COUNT(*) as participant_count
			FROM tender_participants
			GROUP BY trd_buy_id
		) tp ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= $1 AND c.fin_year <= $2
		GROUP BY c.fin_year
		ORDER BY c.fin_year
		ON CONFLICT (exclude_direct_procurement, fin_year) DO UPDATE SET
			avg_participants = EXCLUDED.avg_participants,
			total_tenders = EXCLUDED.total_tenders,
			updated_at = NOW()
	`

	_, err := pool.Exec(ctx, queryAll, defaultFromYear, defaultToYear)
	if err != nil {
		return err
	}

	// Refresh excluding direct procurement
	queryExcludeDirect := `
		INSERT INTO analytics_tender_competition (exclude_direct_procurement, fin_year, avg_participants, total_tenders)
		SELECT
			TRUE as exclude_direct_procurement,
			c.fin_year,
			COALESCE(AVG(tp.participant_count), 1) as avg_participants,
			COUNT(DISTINCT c.trd_buy_number_anno) as total_tenders
		FROM contracts c
		LEFT JOIN (
			SELECT trd_buy_id, COUNT(*) as participant_count
			FROM tender_participants
			GROUP BY trd_buy_id
		) tp ON c.trd_buy_id = tp.trd_buy_id
		WHERE c.fin_year >= $1 AND c.fin_year <= $2
	` + directProcurementFilter + `
		GROUP BY c.fin_year
		ORDER BY c.fin_year
		ON CONFLICT (exclude_direct_procurement, fin_year) DO UPDATE SET
			avg_participants = EXCLUDED.avg_participants,
			total_tenders = EXCLUDED.total_tenders,
			updated_at = NOW()
	`

	_, err = pool.Exec(ctx, queryExcludeDirect, defaultFromYear, defaultToYear)
	if err != nil {
		return err
	}

	logger.Info(ctx, "Tender competition cache refreshed successfully")
	return nil
}

func refreshParticipantDistribution(ctx context.Context, pool database.DBPool) error {
	const maxParticipants = 10

	// Clear existing data first
	_, err := pool.Exec(ctx, "DELETE FROM analytics_participant_distribution")
	if err != nil {
		return err
	}

	// Refresh for all tenders (exclude_direct_procurement = FALSE)
	queryAll := `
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
		),
		total AS (
			SELECT SUM(tender_count) as total_tenders FROM bucketed
		)
		INSERT INTO analytics_participant_distribution
			(exclude_direct_procurement, participant_count, tender_count, label, total_tenders)
		SELECT
			FALSE,
			bucket,
			tender_count,
			CASE WHEN bucket >= $1 THEN $1::text || '+' ELSE bucket::text END,
			(SELECT total_tenders FROM total)
		FROM bucketed
		ORDER BY bucketed.bucket
	`

	_, err = pool.Exec(ctx, queryAll, maxParticipants)
	if err != nil {
		return err
	}

	// Refresh excluding direct procurement
	queryExcludeDirect := `
		WITH tender_counts AS (
			SELECT
				tp.trd_buy_id,
				COUNT(DISTINCT tp.supplier_bin) as participant_count
			FROM tender_participants tp
			JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
			WHERE 1=1
	` + directProcurementFilter + `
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
		),
		total AS (
			SELECT SUM(tender_count) as total_tenders FROM bucketed
		)
		INSERT INTO analytics_participant_distribution
			(exclude_direct_procurement, participant_count, tender_count, label, total_tenders)
		SELECT
			TRUE,
			bucket,
			tender_count,
			CASE WHEN bucket >= $1 THEN $1::text || '+' ELSE bucket::text END,
			(SELECT total_tenders FROM total)
		FROM bucketed
		ORDER BY bucketed.bucket
	`

	_, err = pool.Exec(ctx, queryExcludeDirect, maxParticipants)
	if err != nil {
		return err
	}

	logger.Info(ctx, "Participant distribution cache refreshed successfully")
	return nil
}

func refreshIndicatorsByYear(ctx context.Context, pool database.DBPool) error {
	// Clear existing data
	_, err := pool.Exec(ctx, "DELETE FROM analytics_indicators_by_year")
	if err != nil {
		return err
	}

	// Get all indicator tables with year data
	tables := getIndicatorTablesWithYear()

	for _, table := range tables {
		query := fmt.Sprintf(`
			INSERT INTO analytics_indicators_by_year (indicator, label, fin_year, pending_count)
			SELECT
				$1 as indicator,
				$2 as label,
				year as fin_year,
				COUNT(*) as pending_count
			FROM %s
			WHERE status = $3
				AND year >= $4 AND year <= $5
			GROUP BY year
			ORDER BY year
		`, table.TableName)

		_, err = pool.Exec(
			ctx,
			query,
			table.Indicator,
			table.Label,
			statusPending,
			defaultFromYear,
			defaultToYear,
		)
		if err != nil {
			logger.Error(
				ctx,
				fmt.Sprintf("Error refreshing indicators by year for %s", table.TableName),
				logger.WithError(err),
			)
			// Continue with other tables
			continue
		}
	}

	logger.Info(ctx, "Indicators by year cache refreshed successfully")
	return nil
}

func refreshIndicatorsByRegion(ctx context.Context, pool database.DBPool) error {
	// Clear existing data
	_, err := pool.Exec(ctx, "DELETE FROM analytics_indicators_by_region")
	if err != nil {
		return err
	}

	// Get regions
	regions, err := getRegions(ctx, pool)
	if err != nil {
		return err
	}

	tables := getAllIndicatorTables()

	for _, reg := range regions {
		for _, table := range tables {
			// Count pending indicators for this region
			countQuery := fmt.Sprintf(`
				SELECT COUNT(*) FROM %s WHERE status = $1 AND region_id = $2
			`, table.TableName)

			var pendingCount int64
			err = pool.QueryRow(ctx, countQuery, statusPending, reg.id).Scan(&pendingCount)
			if err != nil {
				logger.Error(
					ctx,
					fmt.Sprintf(
						"Error counting indicators for region %d, table %s",
						reg.id,
						table.TableName,
					),
					logger.WithError(err),
				)
				continue
			}

			// Get total contracts for this region
			var totalContracts int64
			err = pool.QueryRow(ctx,
				"SELECT COUNT(*) FROM contracts WHERE region_id = $1",
				reg.id,
			).Scan(&totalContracts)
			if err != nil {
				logger.Error(ctx, fmt.Sprintf("Error counting contracts for region %d", reg.id),
					logger.WithError(err))
				continue
			}

			// Insert into cache
			_, err = pool.Exec(ctx, `
				INSERT INTO analytics_indicators_by_region
					(region_id, region_name, indicator, label, pending_count, total_contracts)
				VALUES ($1, $2, $3, $4, $5, $6)
			`, reg.id, reg.name, table.Indicator, table.Label, pendingCount, totalContracts)
			if err != nil {
				logger.Error(
					ctx,
					fmt.Sprintf(
						"Error inserting indicator by region cache for %s/%d",
						table.Indicator,
						reg.id,
					),
					logger.WithError(err),
				)
				continue
			}
		}
	}

	logger.Info(ctx, "Indicators by region cache refreshed successfully")
	return nil
}

type regionInfo struct {
	id   int32
	name string
}

func getRegions(ctx context.Context, pool database.DBPool) ([]regionInfo, error) {
	rows, err := pool.Query(
		ctx,
		"SELECT region_id, COALESCE(values[1], 'Unknown') FROM regions WHERE cardinality(values) > 0 ORDER BY region_id",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var regions []regionInfo
	for rows.Next() {
		var r regionInfo
		if scanErr := rows.Scan(&r.id, &r.name); scanErr != nil {
			return nil, scanErr
		}
		regions = append(regions, r)
	}
	return regions, nil
}

// getIndicatorTablesWithYear returns indicator tables that have a year column.
func getIndicatorTablesWithYear() []indicatorTable {
	return []indicatorTable{
		{
			TableName: "indicators.contract_sum_increase",
			Indicator: "CONTRACT_SUM_INCREASE",
			Label:     "Увеличение суммы договора",
		},
		{
			TableName: "indicators.super_dumping",
			Indicator: "SUPER_DUMPING",
			Label:     "Сверх демпинговые договора",
		},
		{
			TableName: "indicators.minimal_dumping",
			Indicator: "MINIMAL_DUMPING",
			Label:     "Минимальные демпинговые договора",
		},
		{
			TableName: "indicators.accelerated_payments",
			Indicator: "ACCELERATED_PAYMENTS",
			Label:     "Ускоренное согласование оплаты",
		},
		{
			TableName: "indicators.anomalous_prices",
			Indicator: "ANOMALOUS_PRICES",
			Label:     "Аномальные цены",
		},
		{
			TableName: "indicators.contract_fragmentation",
			Indicator: "CONTRACT_FRAGMENTATION",
			Label:     "Фрагментация договора",
		},
		{
			TableName: "partnerships.partnership_intensity_years",
			Indicator: "PARTNERSHIP_INTENSITY",
			Label:     "Анализ интенсивности партнерства",
		},
		{
			TableName: "partnerships.joint_bidders_2_years",
			Indicator: "JOINT_BIDDERS",
			Label:     "Частые совместные участники",
		},
	}
}

// getAllIndicatorTables returns all indicator tables for region aggregation.
func getAllIndicatorTables() []indicatorTable {
	return []indicatorTable{
		{
			TableName: "indicators.contract_sum_increase",
			Indicator: "CONTRACT_SUM_INCREASE",
			Label:     "Увеличение суммы договора",
		},
		{
			TableName: "indicators.super_dumping",
			Indicator: "SUPER_DUMPING",
			Label:     "Сверх демпинговые договора",
		},
		{
			TableName: "indicators.minimal_dumping",
			Indicator: "MINIMAL_DUMPING",
			Label:     "Минимальные демпинговые договора",
		},
		{
			TableName: "indicators.accelerated_payments",
			Indicator: "ACCELERATED_PAYMENTS",
			Label:     "Ускоренное согласование оплаты",
		},
		{
			TableName: "indicators.anomalous_prices",
			Indicator: "ANOMALOUS_PRICES",
			Label:     "Аномальные цены",
		},
		{
			TableName: "indicators.contract_fragmentation",
			Indicator: "CONTRACT_FRAGMENTATION",
			Label:     "Фрагментация договора",
		},
		// Aggregated tables use year=0 for all-time data
		{
			TableName: "partnerships.partnership_intensity_years",
			Indicator: "PARTNERSHIP_INTENSITY",
			Label:     "Анализ интенсивности партнерства",
		},
		{
			TableName: "partnerships.joint_bidders_2_years",
			Indicator: "JOINT_BIDDERS",
			Label:     "Частые совместные участники",
		},
	}
}

func refreshPartnershipByTradeMethod(ctx context.Context, pool database.DBPool) error {
	// Clear existing data
	_, err := pool.Exec(ctx, "DELETE FROM analytics_partnership_by_trade_method")
	if err != nil {
		return err
	}

	// Query partnership data grouped by trade method and year
	// This query counts distinct partnership pairs per trade method per year
	query := `
		WITH pair_contracts AS (
			SELECT DISTINCT
				pi.id as pair_id,
				pi.year,
				c.fakt_trade_name
			FROM partnerships.partnership_intensity_years pi
			JOIN contracts c ON c.customer_bin = pi.customer_bin
				AND c.supplier_bin = pi.supplier_bin
				AND c.fin_year = pi.year
			WHERE pi.year >= $1 AND pi.year <= $2
				AND c.fakt_trade_name != ''
		)
		INSERT INTO analytics_partnership_by_trade_method (trade_method, fin_year, pair_count)
		SELECT
			fakt_trade_name,
			year,
			COUNT(DISTINCT pair_id) as pair_count
		FROM pair_contracts
		GROUP BY fakt_trade_name, year
		ORDER BY fakt_trade_name, year
	`

	_, err = pool.Exec(ctx, query, defaultFromYear, defaultToYear)
	if err != nil {
		return err
	}

	logger.Info(ctx, "Partnership by trade method cache refreshed successfully")
	return nil
}
