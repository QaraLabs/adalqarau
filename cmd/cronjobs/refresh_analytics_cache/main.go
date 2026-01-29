package refresh_analytics_cache

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/model/contract"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
	"github.com/jackc/pgx/v5"
)

const (
	// Status constants for indicator records.
	statusPending = 1

	// Extended timeout for analytics cache refresh job (2 hours).
	// This job runs heavy analytics queries that can take longer than the default 60 minutes.
	extendedJobTimeout = 2 * time.Hour
)

// indicatorTable defines an indicator table for cache population.
type indicatorTable struct {
	TableName    string
	Indicator    string
	Label        string
	IsAggregated bool // True for aggregated tables that use year=0 filter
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

// beginTxWithTimeout starts a transaction with extended statement timeout for heavy queries.
func beginTxWithTimeout(ctx context.Context, pool database.DBPool, timeout string) (pgx.Tx, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}

	_, err = tx.Exec(ctx, fmt.Sprintf("SET LOCAL statement_timeout = '%s'", timeout))
	if err != nil {
		_ = tx.Rollback(ctx)
		return nil, fmt.Errorf("set statement_timeout: %w", err)
	}

	return tx, nil
}

func RunRefreshAnalyticsCacheCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	taskCtx, cancel := context.WithTimeout(ctx, extendedJobTimeout)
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
		{"company_indicator_counts", refreshCompanyIndicatorCounts},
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
	// Main market stats query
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

	_, err := pool.Exec(ctx, query, contract.MinFinYear, time.Now().Year())
	if err != nil {
		return err
	}

	// Update normalization bases - split into individual queries to avoid timeout
	// Each query is run separately to stay within statement_timeout

	// 1. Update contracts_10m_count
	query10m := `
		UPDATE analytics_market_stats m
		SET contracts_10m_count = COALESCE(sub.cnt, 0), updated_at = NOW()
		FROM (
			SELECT fin_year, COUNT(*) as cnt
			FROM contracts
			WHERE (contract_sum >= 10000000 OR fakt_sum >= 10000000)
			  AND fin_year >= $1 AND fin_year <= $2
			GROUP BY fin_year
		) sub
		WHERE m.fin_year = sub.fin_year
	`
	_, err = pool.Exec(ctx, query10m, contract.MinFinYear, time.Now().Year())
	if err != nil {
		return fmt.Errorf("update contracts_10m_count: %w", err)
	}

	// 2. Update direct_contracts_count
	queryDirect := `
		UPDATE analytics_market_stats m
		SET direct_contracts_count = COALESCE(sub.cnt, 0), updated_at = NOW()
		FROM (
			SELECT fin_year, COUNT(*) as cnt
			FROM contracts
			WHERE (fakt_trade_name ILIKE '%прямо%' OR fakt_trade_name ILIKE '%одного источника%')
			  AND fin_year >= $1 AND fin_year <= $2
			GROUP BY fin_year
		) sub
		WHERE m.fin_year = sub.fin_year
	`
	_, err = pool.Exec(ctx, queryDirect, contract.MinFinYear, time.Now().Year())
	if err != nil {
		return fmt.Errorf("update direct_contracts_count: %w", err)
	}

	// 3. Update items_100k_count
	queryItems := `
		UPDATE analytics_market_stats m
		SET items_100k_count = COALESCE(sub.cnt, 0), updated_at = NOW()
		FROM (
			SELECT c.fin_year, COUNT(*) as cnt
			FROM contract_plans cp
			JOIN contracts c ON cp.contract_id = c.id
			WHERE cp.price >= 100000
			  AND c.fin_year >= $1 AND c.fin_year <= $2
			GROUP BY c.fin_year
		) sub
		WHERE m.fin_year = sub.fin_year
	`
	_, err = pool.Exec(ctx, queryItems, contract.MinFinYear, time.Now().Year())
	if err != nil {
		return fmt.Errorf("update items_100k_count: %w", err)
	}

	// 4. Update unique_pairs_count - most expensive query, run last
	queryPairs := `
		UPDATE analytics_market_stats m
		SET unique_pairs_count = COALESCE(sub.cnt, 0), updated_at = NOW()
		FROM (
			SELECT fin_year, COUNT(DISTINCT (customer_bin, supplier_bin)) as cnt
			FROM contracts
			WHERE customer_bin IS NOT NULL AND supplier_bin IS NOT NULL
			  AND fin_year >= $1 AND fin_year <= $2
			GROUP BY fin_year
		) sub
		WHERE m.fin_year = sub.fin_year
	`
	_, err = pool.Exec(ctx, queryPairs, contract.MinFinYear, time.Now().Year())
	if err != nil {
		return fmt.Errorf("update unique_pairs_count: %w", err)
	}

	logger.Info(ctx, "Market stats cache refreshed successfully")
	return nil
}

func refreshTenderCompetition(ctx context.Context, pool database.DBPool) error {
	tx, err := beginTxWithTimeout(ctx, pool, "30min")
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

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

	_, err = tx.Exec(ctx, queryAll, contract.MinFinYear, time.Now().Year())
	if err != nil {
		return fmt.Errorf("insert all tenders competition: %w", err)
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

	_, err = tx.Exec(ctx, queryExcludeDirect, contract.MinFinYear, time.Now().Year())
	if err != nil {
		return fmt.Errorf("insert exclude direct competition: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	logger.Info(ctx, "Tender competition cache refreshed successfully")
	return nil
}

func refreshParticipantDistribution(ctx context.Context, pool database.DBPool) error {
	const maxParticipants = 10

	tx, err := beginTxWithTimeout(ctx, pool, "30min")
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Clear existing data first
	_, err = tx.Exec(ctx, "DELETE FROM analytics_participant_distribution")
	if err != nil {
		return fmt.Errorf("delete existing data: %w", err)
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

	_, err = tx.Exec(ctx, queryAll, maxParticipants)
	if err != nil {
		return fmt.Errorf("insert all tenders distribution: %w", err)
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

	_, err = tx.Exec(ctx, queryExcludeDirect, maxParticipants)
	if err != nil {
		return fmt.Errorf("insert exclude direct distribution: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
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
				AND hidden = false
			GROUP BY year
			ORDER BY year
		`, table.TableName)

		_, err = pool.Exec(
			ctx,
			query,
			table.Indicator,
			table.Label,
			statusPending,
			contract.MinFinYear,
			time.Now().Year(),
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

	// Pre-compute normalization bases per region
	normBases := make(map[int32]*regionNormBases)
	for _, reg := range regions {
		bases, baseErr := getRegionNormBases(ctx, pool, reg.id)
		if baseErr != nil {
			logger.Error(ctx, fmt.Sprintf("Error getting norm bases for region %d", reg.id),
				logger.WithError(baseErr))
			continue
		}
		normBases[reg.id] = bases
	}

	tables := getAllIndicatorTables()

	for _, reg := range regions {
		bases := normBases[reg.id]
		if bases == nil {
			bases = &regionNormBases{}
		}

		for _, table := range tables {
			// Count pending indicators for this region
			// Use different query for aggregated vs regular tables
			var countQuery string
			if table.IsAggregated {
				// Aggregated tables use year=0 for all-time data and filter hidden
				countQuery = fmt.Sprintf(`
					SELECT COUNT(*) FROM %s WHERE status = $1 AND region_id = $2 AND year = 0 AND hidden = false
				`, table.TableName)
			} else {
				// Regular tables filter hidden
				countQuery = fmt.Sprintf(`
					SELECT COUNT(*) FROM %s WHERE status = $1 AND region_id = $2 AND hidden = false
				`, table.TableName)
			}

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

			// Insert into cache with normalization bases
			_, err = pool.Exec(ctx, `
				INSERT INTO analytics_indicators_by_region
					(region_id, region_name, indicator, label, pending_count, total_contracts,
					 contracts_10m_count, direct_contracts_count, items_100k_count, unique_pairs_count)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			`, reg.id, reg.name, table.Indicator, table.Label, pendingCount, bases.totalContracts,
				bases.contracts10M, bases.directContracts, bases.items100K, bases.uniquePairs)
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

type regionNormBases struct {
	totalContracts  int64
	contracts10M    int64
	directContracts int64
	items100K       int64
	uniquePairs     int64
}

func getRegionNormBases(
	ctx context.Context,
	pool database.DBPool,
	regionID int32,
) (*regionNormBases, error) {
	query := `
		SELECT
			(SELECT COUNT(*) FROM contracts WHERE region_id = $1) as total_contracts,
			(SELECT COUNT(*) FROM contracts WHERE region_id = $1 AND (contract_sum >= 10000000 OR fakt_sum >= 10000000)) as contracts_10m,
			(SELECT COUNT(*) FROM contracts WHERE region_id = $1 AND (fakt_trade_name ILIKE '%прямо%' OR fakt_trade_name ILIKE '%одного источника%')) as direct_contracts,
			(SELECT COUNT(*) FROM contract_plans cp JOIN contracts c ON cp.contract_id = c.id WHERE c.region_id = $1 AND cp.price >= 100000) as items_100k,
			(SELECT COUNT(DISTINCT (customer_bin, supplier_bin)) FROM contracts WHERE region_id = $1 AND customer_bin IS NOT NULL AND supplier_bin IS NOT NULL) as unique_pairs
	`

	var bases regionNormBases
	err := pool.QueryRow(ctx, query, regionID).Scan(
		&bases.totalContracts,
		&bases.contracts10M,
		&bases.directContracts,
		&bases.items100K,
		&bases.uniquePairs,
	)
	if err != nil {
		return nil, err
	}
	return &bases, nil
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
			TableName:    "partnerships.partnership_intensity_years",
			Indicator:    "PARTNERSHIP_INTENSITY",
			Label:        "Анализ интенсивности партнерства",
			IsAggregated: true,
		},
		{
			TableName:    "partnerships.joint_bidders_2_years",
			Indicator:    "JOINT_BIDDERS",
			Label:        "Частые совместные участники",
			IsAggregated: true,
		},
	}
}

func refreshPartnershipByTradeMethod(ctx context.Context, pool database.DBPool) error {
	tx, err := beginTxWithTimeout(ctx, pool, "30min")
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Clear existing data
	_, err = tx.Exec(ctx, "DELETE FROM analytics_partnership_by_trade_method")
	if err != nil {
		return fmt.Errorf("delete existing data: %w", err)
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

	_, err = tx.Exec(ctx, query, contract.MinFinYear, time.Now().Year())
	if err != nil {
		return fmt.Errorf("insert partnership by trade method: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	logger.Info(ctx, "Partnership by trade method cache refreshed successfully")
	return nil
}

func refreshCompanyIndicatorCounts(ctx context.Context, pool database.DBPool) error {
	tx, err := beginTxWithTimeout(ctx, pool, "30min")
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Truncate and repopulate for atomic update
	_, err = tx.Exec(ctx, "TRUNCATE TABLE analytics_company_indicator_counts")
	if err != nil {
		return fmt.Errorf("truncate existing data: %w", err)
	}

	// Aggregate indicator counts per company BIN from all indicator tables
	// Only counts records with status=1 (pending/in_review) and hidden=false
	query := `
		INSERT INTO analytics_company_indicator_counts (
			bin, contract_sum_increase, partnership_intensity, accelerated_payments,
			super_dumping, minimal_dumping, joint_bidders, anomalous_prices,
			contract_fragmentation, total_count, updated_at
		)
		SELECT
			bin,
			SUM(contract_sum_increase)::int AS contract_sum_increase,
			SUM(partnership_intensity)::int AS partnership_intensity,
			SUM(accelerated_payments)::int AS accelerated_payments,
			SUM(super_dumping)::int AS super_dumping,
			SUM(minimal_dumping)::int AS minimal_dumping,
			SUM(joint_bidders)::int AS joint_bidders,
			SUM(anomalous_prices)::int AS anomalous_prices,
			SUM(contract_fragmentation)::int AS contract_fragmentation,
			(SUM(contract_sum_increase) + SUM(partnership_intensity) + SUM(accelerated_payments) +
			 SUM(super_dumping) + SUM(minimal_dumping) + SUM(joint_bidders) +
			 SUM(anomalous_prices) + SUM(contract_fragmentation))::int AS total_count,
			NOW()
		FROM (
			-- Contract Sum Increase (customer)
			SELECT customer_bin AS bin, 1 AS contract_sum_increase, 0 AS partnership_intensity,
				   0 AS accelerated_payments, 0 AS super_dumping, 0 AS minimal_dumping,
				   0 AS joint_bidders, 0 AS anomalous_prices, 0 AS contract_fragmentation
			FROM indicators.contract_sum_increase WHERE status = $1 AND hidden = false
			UNION ALL
			-- Contract Sum Increase (supplier)
			SELECT supplier_bin, 1, 0, 0, 0, 0, 0, 0, 0
			FROM indicators.contract_sum_increase WHERE status = $1 AND hidden = false

			UNION ALL

			-- Partnership Intensity (customer, all-time: year=0)
			SELECT customer_bin, 0, 1, 0, 0, 0, 0, 0, 0
			FROM partnerships.partnership_intensity_years WHERE status = $1 AND hidden = false AND year = 0
			UNION ALL
			-- Partnership Intensity (supplier, all-time: year=0)
			SELECT supplier_bin, 0, 1, 0, 0, 0, 0, 0, 0
			FROM partnerships.partnership_intensity_years WHERE status = $1 AND hidden = false AND year = 0

			UNION ALL

			-- Accelerated Payments (customer)
			SELECT customer_bin, 0, 0, 1, 0, 0, 0, 0, 0
			FROM indicators.accelerated_payments WHERE status = $1 AND hidden = false
			UNION ALL
			-- Accelerated Payments (supplier)
			SELECT supplier_bin, 0, 0, 1, 0, 0, 0, 0, 0
			FROM indicators.accelerated_payments WHERE status = $1 AND hidden = false

			UNION ALL

			-- Super Dumping (customer)
			SELECT customer_bin, 0, 0, 0, 1, 0, 0, 0, 0
			FROM indicators.super_dumping WHERE status = $1 AND hidden = false
			UNION ALL
			-- Super Dumping (supplier)
			SELECT supplier_bin, 0, 0, 0, 1, 0, 0, 0, 0
			FROM indicators.super_dumping WHERE status = $1 AND hidden = false

			UNION ALL

			-- Minimal Dumping (customer)
			SELECT customer_bin, 0, 0, 0, 0, 1, 0, 0, 0
			FROM indicators.minimal_dumping WHERE status = $1 AND hidden = false
			UNION ALL
			-- Minimal Dumping (supplier)
			SELECT supplier_bin, 0, 0, 0, 0, 1, 0, 0, 0
			FROM indicators.minimal_dumping WHERE status = $1 AND hidden = false

			UNION ALL

			-- Joint Bidders pairs (participant 1, all-time: year=0)
			SELECT participant_bin_1, 0, 0, 0, 0, 0, 1, 0, 0
			FROM partnerships.joint_bidders_2_years WHERE status = $1 AND hidden = false AND year = 0
			UNION ALL
			-- Joint Bidders pairs (participant 2, all-time: year=0)
			SELECT participant_bin_2, 0, 0, 0, 0, 0, 1, 0, 0
			FROM partnerships.joint_bidders_2_years WHERE status = $1 AND hidden = false AND year = 0
			UNION ALL
			-- Joint Bidders triples (participant 1, all-time: year=0)
			SELECT participant_bin_1, 0, 0, 0, 0, 0, 1, 0, 0
			FROM partnerships.joint_bidders_3_years WHERE status = $1 AND hidden = false AND year = 0
			UNION ALL
			-- Joint Bidders triples (participant 2, all-time: year=0)
			SELECT participant_bin_2, 0, 0, 0, 0, 0, 1, 0, 0
			FROM partnerships.joint_bidders_3_years WHERE status = $1 AND hidden = false AND year = 0
			UNION ALL
			-- Joint Bidders triples (participant 3, all-time: year=0)
			SELECT participant_bin_3, 0, 0, 0, 0, 0, 1, 0, 0
			FROM partnerships.joint_bidders_3_years WHERE status = $1 AND hidden = false AND year = 0

			UNION ALL

			-- Anomalous Prices (customer)
			SELECT customer_bin, 0, 0, 0, 0, 0, 0, 1, 0
			FROM indicators.anomalous_prices WHERE status = $1 AND hidden = false
			UNION ALL
			-- Anomalous Prices (supplier)
			SELECT supplier_bin, 0, 0, 0, 0, 0, 0, 1, 0
			FROM indicators.anomalous_prices WHERE status = $1 AND hidden = false

			UNION ALL

			-- Contract Fragmentation (customer)
			SELECT customer_bin, 0, 0, 0, 0, 0, 0, 0, 1
			FROM indicators.contract_fragmentation WHERE status = $1 AND hidden = false
			UNION ALL
			-- Contract Fragmentation (supplier)
			SELECT supplier_bin, 0, 0, 0, 0, 0, 0, 0, 1
			FROM indicators.contract_fragmentation WHERE status = $1 AND hidden = false
		) AS all_indicators
		GROUP BY bin
		HAVING (SUM(contract_sum_increase) + SUM(partnership_intensity) + SUM(accelerated_payments) +
				SUM(super_dumping) + SUM(minimal_dumping) + SUM(joint_bidders) +
				SUM(anomalous_prices) + SUM(contract_fragmentation)) > 0
	`

	_, err = tx.Exec(ctx, query, statusPending)
	if err != nil {
		return fmt.Errorf("insert company indicator counts: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	logger.Info(ctx, "Company indicator counts cache refreshed successfully")
	return nil
}
