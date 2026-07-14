package processanalytics

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	statusPending = 1

	analyticsStatementTimeout = "45min"
	analyticsWorkMem          = "256MB"
)

// indicatorTable defines an indicator table for cache population.
type indicatorTable struct {
	TableName    string
	Indicator    string
	Label        string
	IsAggregated bool // True for aggregated tables that use year>0 filter
}

const participantDistributionUpsertQuery = `
		WITH tender_counts AS (
			SELECT
				trd_buy_id,
				COUNT(DISTINCT supplier_bin) AS participant_count
			FROM tender_participants
			GROUP BY trd_buy_id
		),
		tender_flags AS (
			SELECT
				trd_buy_id,
				BOOL_OR(fakt_trade_name IN (
					'Из одного источника по несостоявшимся закупкам',
					'Из одного источника по несостоявшимся закупкам не ГЗ',
					'Из одного источника путем прямого заключения договора',
					'Из одного источника путем прямого заключения договора (не ГЗ)',
					'Из одного источника путем прямого заключения договора по питанию обучающихся'
				)) AS has_direct_procurement
			FROM contracts
			WHERE trd_buy_id > 0
			GROUP BY trd_buy_id
		),
		prepared AS (
			SELECT
				CASE
					WHEN tc.participant_count >= $1 THEN $1
					ELSE tc.participant_count::int
				END AS bucket,
				COALESCE(tf.has_direct_procurement, FALSE) AS has_direct_procurement
			FROM tender_counts tc
			LEFT JOIN tender_flags tf ON tf.trd_buy_id = tc.trd_buy_id
		),
		all_bucketed AS (
			SELECT bucket, COUNT(*) AS tender_count
			FROM prepared
			GROUP BY bucket
		),
		non_direct_bucketed AS (
			SELECT bucket, COUNT(*) AS tender_count
			FROM prepared
			WHERE has_direct_procurement = FALSE
			GROUP BY bucket
		),
		all_total AS (
			SELECT COALESCE(SUM(tender_count), 0) AS total_tenders FROM all_bucketed
		),
		non_direct_total AS (
			SELECT COALESCE(SUM(tender_count), 0) AS total_tenders FROM non_direct_bucketed
		)
		INSERT INTO analytics_participant_distribution (
			exclude_direct_procurement,
			participant_count,
			tender_count,
			label,
			total_tenders
		)
		SELECT
			FALSE,
			ab.bucket,
			ab.tender_count,
			CASE WHEN ab.bucket >= $1 THEN $1::text || '+' ELSE ab.bucket::text END,
			(SELECT total_tenders FROM all_total)
		FROM all_bucketed ab
		UNION ALL
		SELECT
			TRUE,
			nb.bucket,
			nb.tender_count,
			CASE WHEN nb.bucket >= $1 THEN $1::text || '+' ELSE nb.bucket::text END,
			(SELECT total_tenders FROM non_direct_total)
		FROM non_direct_bucketed nb
	`

// beginTxWithTimeout starts a transaction with 30 minute statement timeout for heavy queries.
func beginTxWithTimeout(ctx context.Context, pool *pgxpool.Pool) (pgx.Tx, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}

	_, err = tx.Exec(ctx, "SET LOCAL statement_timeout = '"+analyticsStatementTimeout+"'")
	if err != nil {
		_ = tx.Rollback(ctx)
		return nil, fmt.Errorf("set statement_timeout: %w", err)
	}

	_, err = tx.Exec(ctx, "SET LOCAL work_mem = '"+analyticsWorkMem+"'")
	if err != nil {
		_ = tx.Rollback(ctx)
		return nil, fmt.Errorf("set work_mem: %w", err)
	}

	_, err = tx.Exec(ctx, "SET LOCAL jit = off")
	if err != nil {
		_ = tx.Rollback(ctx)
		return nil, fmt.Errorf("set jit: %w", err)
	}

	return tx, nil
}

func RunProcessAnalyticsCron(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	const op = "process_analytics.RunProcessAnalyticsCron"

	if !cfg.Cron.Jobs.ProcessAnalytics.Enabled {
		return fmt.Errorf("%s: cron job disabled: process analytics", op)
	}

	logger.Info(ctx, "Cron job started: process analytics", "op", op)

	businessCfg, cfgErr := serviceconfigsvc.NewService(pool).GetBusinessConfig(ctx)
	if cfgErr != nil {
		logger.Error(
			ctx,
			"Failed to load business config, using defaults",
			"op",
			op,
			logger.WithError(cfgErr),
		)
	}

	// Refresh all cache tables
	refreshers := []struct {
		name string
		fn   func(context.Context, *pgxpool.Pool, serviceconfig.BusinessConfig) error
	}{
		{"market_stats", refreshMarketStats},
		{"regional_trends", refreshRegionalTrends},
		{"tender_competition", refreshTenderCompetition},
		{"participant_distribution", refreshParticipantDistribution},
		{"indicators_by_year", refreshIndicatorsByYear},
		{"indicators_by_region", refreshIndicatorsByRegion},
		{"partnership_by_trade_method", refreshPartnershipByTradeMethod},
		{"company_indicator_counts", refreshCompanyIndicatorCounts},
	}

	var runErr error
	for _, r := range refreshers {
		start := time.Now()
		if err := r.fn(ctx, pool, businessCfg); err != nil {
			logger.Error(
				ctx,
				fmt.Sprintf("Error refreshing %s cache", r.name),
				"op", op,
				"duration_ms", time.Since(start).Milliseconds(),
				logger.WithError(err),
			)
			runErr = errors.Join(runErr, fmt.Errorf("%s: refresh %s: %w", op, r.name, err))
			continue
		}
		logger.Info(
			ctx,
			"Analytics cache refreshed",
			"op", op,
			"cache", r.name,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	}

	logger.Info(ctx, "Cron job completed: process analytics", "op", op)

	return runErr
}

func refreshMarketStats(
	ctx context.Context,
	pool *pgxpool.Pool,
	businessCfg serviceconfig.BusinessConfig,
) error {
	tx, err := beginTxWithTimeout(ctx, pool)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	query := `
		WITH yearly_contracts AS (
			SELECT
				fin_year,
				COUNT(*) AS contract_count,
				COUNT(DISTINCT supplier_bin) AS unique_suppliers,
				COUNT(DISTINCT customer_bin) AS unique_customers,
				COUNT(*) FILTER (WHERE contract_sum >= $3 OR fakt_sum >= $3) AS contracts_10m_count,
				COUNT(*) FILTER (WHERE fakt_trade_name ILIKE '%прямо%' OR fakt_trade_name ILIKE '%одного источника%') AS direct_contracts_count,
				COUNT(DISTINCT (customer_bin, supplier_bin)) FILTER (
					WHERE customer_bin IS NOT NULL AND supplier_bin IS NOT NULL
				) AS unique_pairs_count
			FROM contracts
			WHERE fin_year >= $1 AND fin_year <= $2
			GROUP BY fin_year
		),
		yearly_items AS (
			SELECT
				c.fin_year,
				COUNT(*) AS items_100k_count
			FROM contract_plans cp
			JOIN contracts c ON c.id = cp.contract_id
			WHERE cp.price >= $4
				AND c.fin_year >= $1 AND c.fin_year <= $2
			GROUP BY c.fin_year
		)
		INSERT INTO analytics_market_stats (
			fin_year,
			contract_count,
			unique_suppliers,
			unique_customers,
			contracts_10m_count,
			direct_contracts_count,
			items_100k_count,
			unique_pairs_count,
			updated_at
		)
		SELECT
			yc.fin_year,
			yc.contract_count,
			yc.unique_suppliers,
			yc.unique_customers,
			yc.contracts_10m_count,
			yc.direct_contracts_count,
			COALESCE(yi.items_100k_count, 0),
			yc.unique_pairs_count,
			NOW()
		FROM yearly_contracts yc
		LEFT JOIN yearly_items yi ON yi.fin_year = yc.fin_year
		ON CONFLICT (fin_year) DO UPDATE SET
			contract_count = EXCLUDED.contract_count,
			unique_suppliers = EXCLUDED.unique_suppliers,
			unique_customers = EXCLUDED.unique_customers,
			contracts_10m_count = EXCLUDED.contracts_10m_count,
			direct_contracts_count = EXCLUDED.direct_contracts_count,
			items_100k_count = EXCLUDED.items_100k_count,
			unique_pairs_count = EXCLUDED.unique_pairs_count,
			updated_at = NOW()
	`

	_, err = tx.Exec(
		ctx,
		query,
		contract.MinFinYear,
		time.Now().Year(),
		businessCfg.IndicatorSumThreshold,
		businessCfg.AnomalousPriceMinPrice,
	)
	if err != nil {
		return fmt.Errorf("upsert analytics_market_stats: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit market_stats transaction: %w", err)
	}

	logger.Info(ctx, "Market stats cache refreshed successfully")
	return nil
}

func refreshRegionalTrends(
	ctx context.Context,
	pool *pgxpool.Pool,
	businessCfg serviceconfig.BusinessConfig,
) error {
	tx, err := beginTxWithTimeout(ctx, pool)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	query := `
		WITH contracts_agg AS (
			SELECT
				region_id,
				fin_year,
				COUNT(*) AS contracts_count,
				COUNT(*) FILTER (WHERE contract_sum >= $3 OR fakt_sum >= $3) AS contracts_10m_count,
				COUNT(*) FILTER (WHERE fakt_trade_name ILIKE '%прямо%' OR fakt_trade_name ILIKE '%одного источника%') AS direct_contracts_count,
				COUNT(DISTINCT (customer_bin, supplier_bin)) FILTER (
					WHERE customer_bin IS NOT NULL AND supplier_bin IS NOT NULL
				) AS unique_pairs_count
			FROM contracts
			WHERE region_id > 0
				AND fin_year >= $1 AND fin_year <= $2
			GROUP BY region_id, fin_year
		),
		items_agg AS (
			SELECT
				c.region_id,
				c.fin_year,
				COUNT(*) AS items_100k_count
			FROM contract_plans cp
			JOIN contracts c ON c.id = cp.contract_id
			WHERE c.region_id > 0
				AND cp.price >= $4
				AND c.fin_year >= $1 AND c.fin_year <= $2
			GROUP BY c.region_id, c.fin_year
		)
		INSERT INTO analytics_regional_trends (
			region_id,
			fin_year,
			contracts_count,
			contracts_10m_count,
			direct_contracts_count,
			items_100k_count,
			unique_pairs_count,
			updated_at
		)
		SELECT
			ca.region_id,
			ca.fin_year,
			ca.contracts_count,
			ca.contracts_10m_count,
			ca.direct_contracts_count,
			COALESCE(ia.items_100k_count, 0),
			ca.unique_pairs_count,
			NOW()
		FROM contracts_agg ca
		LEFT JOIN items_agg ia
			ON ia.region_id = ca.region_id
			AND ia.fin_year = ca.fin_year
		ON CONFLICT (region_id, fin_year) DO UPDATE SET
			contracts_count = EXCLUDED.contracts_count,
			contracts_10m_count = EXCLUDED.contracts_10m_count,
			direct_contracts_count = EXCLUDED.direct_contracts_count,
			items_100k_count = EXCLUDED.items_100k_count,
			unique_pairs_count = EXCLUDED.unique_pairs_count,
			updated_at = NOW()
	`

	_, err = tx.Exec(
		ctx,
		query,
		contract.MinFinYear,
		time.Now().Year(),
		businessCfg.IndicatorSumThreshold,
		businessCfg.AnomalousPriceMinPrice,
	)
	if err != nil {
		return fmt.Errorf("upsert analytics_regional_trends: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit regional_trends transaction: %w", err)
	}

	logger.Info(ctx, "Regional trends cache refreshed successfully")
	return nil
}

func refreshTenderCompetition(
	ctx context.Context,
	pool *pgxpool.Pool,
	_ serviceconfig.BusinessConfig,
) error {
	tx, err := beginTxWithTimeout(ctx, pool)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	query := `
		WITH tender_participant_counts AS (
			SELECT
				trd_buy_id,
				COUNT(DISTINCT supplier_bin) AS participant_count
			FROM tender_participants
			GROUP BY trd_buy_id
		),
		tender_years AS (
			SELECT
				trd_buy_id,
				fin_year,
				BOOL_OR(fakt_trade_name IN (
					'Из одного источника по несостоявшимся закупкам',
					'Из одного источника по несостоявшимся закупкам не ГЗ',
					'Из одного источника путем прямого заключения договора',
					'Из одного источника путем прямого заключения договора (не ГЗ)',
					'Из одного источника путем прямого заключения договора по питанию обучающихся'
				)) AS has_direct_procurement
			FROM contracts
			WHERE trd_buy_id > 0
				AND fin_year >= $1 AND fin_year <= $2
			GROUP BY trd_buy_id, fin_year
		),
		agg AS (
			SELECT
				ty.fin_year,
				AVG(COALESCE(tpc.participant_count, 1)::numeric) AS avg_participants_all,
				COUNT(*) AS total_tenders_all,
				AVG(COALESCE(tpc.participant_count, 1)::numeric)
					FILTER (WHERE NOT ty.has_direct_procurement) AS avg_participants_non_direct,
				COUNT(*) FILTER (WHERE NOT ty.has_direct_procurement) AS total_tenders_non_direct
			FROM tender_years ty
			LEFT JOIN tender_participant_counts tpc ON tpc.trd_buy_id = ty.trd_buy_id
			GROUP BY ty.fin_year
		)
		INSERT INTO analytics_tender_competition (
			exclude_direct_procurement,
			fin_year,
			avg_participants,
			total_tenders,
			updated_at
		)
		SELECT
			FALSE,
			fin_year,
			COALESCE(avg_participants_all, 1),
			total_tenders_all,
			NOW()
		FROM agg
		UNION ALL
		SELECT
			TRUE,
			fin_year,
			COALESCE(avg_participants_non_direct, 1),
			total_tenders_non_direct,
			NOW()
		FROM agg
		ON CONFLICT (exclude_direct_procurement, fin_year) DO UPDATE SET
			avg_participants = EXCLUDED.avg_participants,
			total_tenders = EXCLUDED.total_tenders,
			updated_at = NOW()
	`

	_, err = tx.Exec(ctx, query, contract.MinFinYear, time.Now().Year())
	if err != nil {
		return fmt.Errorf("upsert tender competition: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	logger.Info(ctx, "Tender competition cache refreshed successfully")
	return nil
}

func refreshParticipantDistribution(
	ctx context.Context,
	pool *pgxpool.Pool,
	_ serviceconfig.BusinessConfig,
) error {
	const maxParticipants = 10

	tx, err := beginTxWithTimeout(ctx, pool)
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

	_, err = tx.Exec(ctx, participantDistributionUpsertQuery, maxParticipants)
	if err != nil {
		return fmt.Errorf("insert participant distribution data: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	logger.Info(ctx, "Participant distribution cache refreshed successfully")
	return nil
}

func refreshIndicatorsByYear(
	ctx context.Context,
	pool *pgxpool.Pool,
	_ serviceconfig.BusinessConfig,
) error {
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

func refreshIndicatorsByRegion(
	ctx context.Context,
	pool *pgxpool.Pool,
	_ serviceconfig.BusinessConfig,
) error {
	regions, err := getRegions(ctx, pool)
	if err != nil {
		return err
	}

	normBases, err := getAllRegionNormBases(ctx, pool)
	if err != nil {
		return err
	}

	tables := getAllIndicatorTables()
	for _, table := range tables {
		counts, countErr := fetchIndicatorCountsByRegion(ctx, pool, table)
		if countErr != nil {
			logger.Error(
				ctx,
				fmt.Sprintf("Error counting indicators for table %s", table.TableName),
				logger.WithError(countErr),
			)
			continue
		}

		if upsertErr := upsertIndicatorsByRegionTable(
			ctx,
			pool,
			table,
			regions,
			normBases,
			counts,
		); upsertErr != nil {
			logger.Error(
				ctx,
				fmt.Sprintf("Error refreshing indicators by region for table %s", table.TableName),
				logger.WithError(upsertErr),
			)
			continue
		}
	}

	logger.Info(ctx, "Indicators by region cache refreshed successfully")
	return nil
}

func fetchIndicatorCountsByRegion(
	ctx context.Context,
	pool *pgxpool.Pool,
	table indicatorTable,
) (map[int32]map[int32]int64, error) {
	query := buildIndicatorCountsQuery(table)
	rows, err := pool.Query(
		ctx,
		query,
		statusPending,
		contract.MinFinYear,
		time.Now().Year(),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[int32]map[int32]int64)
	for rows.Next() {
		var regionID int32
		var finYear int32
		var pendingCount int64
		if scanErr := rows.Scan(&regionID, &finYear, &pendingCount); scanErr != nil {
			return nil, scanErr
		}
		yearCounts := counts[finYear]
		if yearCounts == nil {
			yearCounts = make(map[int32]int64)
			counts[finYear] = yearCounts
		}
		yearCounts[regionID] = pendingCount
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, rowsErr
	}
	return counts, nil
}

func buildIndicatorCountsQuery(table indicatorTable) string {
	return fmt.Sprintf(`
		SELECT region_id, year, COUNT(*) FROM %s
		WHERE status = $1
			AND year >= $2
			AND year <= $3
			AND hidden = false
		GROUP BY region_id, year
	`, table.TableName)
}

func upsertIndicatorsByRegionTable(
	ctx context.Context,
	pool *pgxpool.Pool,
	table indicatorTable,
	regions []regionInfo,
	normBases map[int32]map[int32]*regionNormBases,
	counts map[int32]map[int32]int64,
) error {
	tx, err := beginTxWithTimeout(ctx, pool)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	currentYear := time.Now().Year()
	for year := contract.MinFinYear; year <= currentYear; year++ {
		finYear := int32(year)
		yearBases := normBases[finYear]
		yearCounts := counts[finYear]

		for _, reg := range regions {
			bases := yearBases[reg.id]
			if bases == nil {
				bases = &regionNormBases{}
			}

			var pendingCount int64
			if yearCounts != nil {
				pendingCount = yearCounts[reg.id]
			}

			_, err = tx.Exec(ctx, `
				INSERT INTO analytics_indicators_by_region
					(region_id, region_name, indicator, label, fin_year, pending_count, total_contracts,
					 contracts_10m_count, direct_contracts_count, items_100k_count, unique_pairs_count, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW())
				ON CONFLICT (region_id, indicator, fin_year) DO UPDATE SET
					region_name = EXCLUDED.region_name,
					label = EXCLUDED.label,
					pending_count = EXCLUDED.pending_count,
					total_contracts = EXCLUDED.total_contracts,
					contracts_10m_count = EXCLUDED.contracts_10m_count,
					direct_contracts_count = EXCLUDED.direct_contracts_count,
					items_100k_count = EXCLUDED.items_100k_count,
					unique_pairs_count = EXCLUDED.unique_pairs_count,
					updated_at = NOW()
			`, reg.id, reg.name, table.Indicator, table.Label, finYear, pendingCount, bases.totalContracts,
				bases.contracts10M, bases.directContracts, bases.items100K, bases.uniquePairs)
			if err != nil {
				return fmt.Errorf(
					"insert indicator by region cache for %s/%d/%d: %w",
					table.Indicator,
					reg.id,
					finYear,
					err,
				)
			}
		}
	}

	if commitErr := tx.Commit(ctx); commitErr != nil {
		return fmt.Errorf("commit indicator cache for %s: %w", table.TableName, commitErr)
	}
	return nil
}

type regionNormBases struct {
	totalContracts  int64
	contracts10M    int64
	directContracts int64
	items100K       int64
	uniquePairs     int64
}

func getAllRegionNormBases(
	ctx context.Context,
	pool *pgxpool.Pool,
) (map[int32]map[int32]*regionNormBases, error) {
	bases := make(map[int32]map[int32]*regionNormBases)

	query := `
		SELECT
			region_id,
			fin_year,
			COALESCE(contracts_count, 0) AS total_contracts,
			COALESCE(contracts_10m_count, 0) AS contracts_10m,
			COALESCE(direct_contracts_count, 0) AS direct_contracts,
			COALESCE(items_100k_count, 0) AS items_100k,
			COALESCE(unique_pairs_count, 0) AS unique_pairs
		FROM analytics_regional_trends
	`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var regionID int32
		var finYear int32
		var base regionNormBases
		if scanErr := rows.Scan(
			&regionID,
			&finYear,
			&base.totalContracts,
			&base.contracts10M,
			&base.directContracts,
			&base.items100K,
			&base.uniquePairs,
		); scanErr != nil {
			rows.Close()
			return nil, scanErr
		}
		yearBases := bases[finYear]
		if yearBases == nil {
			yearBases = make(map[int32]*regionNormBases)
			bases[finYear] = yearBases
		}
		yearBases[regionID] = &base
	}
	if rowsErr := rows.Err(); rowsErr != nil {
		rows.Close()
		return nil, rowsErr
	}
	rows.Close()

	return bases, nil
}

type regionInfo struct {
	id   int32
	name string
}

func getRegions(ctx context.Context, pool *pgxpool.Pool) ([]regionInfo, error) {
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
			TableName: "indicators.seasonal_year_end_spike",
			Indicator: "SEASONAL_YEAR_END_SPIKE",
			Label:     "Сезонный всплеск в конце года",
		},
		{
			TableName: "indicators.duplicate_plan_costs",
			Indicator: "DUPLICATE_PLAN_COSTS",
			Label:     "Дублирование затрат в планах",
		},
		{
			TableName: "indicators.unit_quantity_anomalies",
			Indicator: "UNIT_QUANTITY_ANOMALIES",
			Label:     "Аномалии цены за единицу ТРУ",
		},
		{
			TableName: "partnerships.partnership_intensity_years",
			Indicator: "PARTNERSHIP_INTENSITY",
			Label:     "Анализ интенсивности партнерства",
		},
		{
			TableName: "partnerships.joint_bidders_2_years",
			Indicator: "JOINT_BIDDERS",
			Label:     "Совместные участия в тендерах",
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
		{
			TableName: "indicators.seasonal_year_end_spike",
			Indicator: "SEASONAL_YEAR_END_SPIKE",
			Label:     "Сезонный всплеск в конце года",
		},
		{
			TableName: "indicators.duplicate_plan_costs",
			Indicator: "DUPLICATE_PLAN_COSTS",
			Label:     "Дублирование затрат в планах",
		},
		{
			TableName: "indicators.unit_quantity_anomalies",
			Indicator: "UNIT_QUANTITY_ANOMALIES",
			Label:     "Аномалии цены за единицу ТРУ",
		},
		// Aggregated tables use year>0 for yearly data
		{
			TableName:    "partnerships.partnership_intensity_years",
			Indicator:    "PARTNERSHIP_INTENSITY",
			Label:        "Анализ интенсивности партнерства",
			IsAggregated: true,
		},
		{
			TableName:    "partnerships.joint_bidders_2_years",
			Indicator:    "JOINT_BIDDERS",
			Label:        "Совместные участия в тендерах",
			IsAggregated: true,
		},
	}
}

func refreshPartnershipByTradeMethod(
	ctx context.Context,
	pool *pgxpool.Pool,
	_ serviceconfig.BusinessConfig,
) error {
	tx, err := beginTxWithTimeout(ctx, pool)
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

	query := `
		WITH pair_methods AS (
			SELECT DISTINCT
				customer_bin,
				supplier_bin,
				fin_year AS year,
				fakt_trade_name,
				fakt_trade_name_kk
			FROM contracts
			WHERE fin_year >= $1 AND fin_year <= $2
				AND fakt_trade_name <> ''
				AND customer_bin IS NOT NULL
				AND supplier_bin IS NOT NULL
		)
		INSERT INTO analytics_partnership_by_trade_method (trade_method, trade_method_kk, fin_year, pair_count)
		SELECT
			pm.fakt_trade_name,
			COALESCE(MAX(pm.fakt_trade_name_kk), ''),
			pm.year,
			COUNT(*) AS pair_count
		FROM pair_methods pm
		JOIN partnerships.partnership_intensity_years pi
			ON pi.customer_bin = pm.customer_bin
			AND pi.supplier_bin = pm.supplier_bin
			AND pi.year = pm.year
		GROUP BY pm.fakt_trade_name, pm.year
		ORDER BY pm.fakt_trade_name, pm.year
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

func refreshCompanyIndicatorCounts(
	ctx context.Context,
	pool *pgxpool.Pool,
	_ serviceconfig.BusinessConfig,
) error {
	tx, err := beginTxWithTimeout(ctx, pool)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	_, err = tx.Exec(ctx, "TRUNCATE TABLE analytics_company_indicator_counts")
	if err != nil {
		return fmt.Errorf("truncate existing data: %w", err)
	}

	_, err = tx.Exec(ctx, "TRUNCATE TABLE analytics_company_indicator_yearly_counts")
	if err != nil {
		return fmt.Errorf("truncate existing yearly data: %w", err)
	}

	_, err = tx.Exec(ctx, companyIndicatorCountsQuery, statusPending)
	if err != nil {
		return fmt.Errorf("insert company indicator counts: %w", err)
	}

	_, err = tx.Exec(ctx, companyIndicatorYearlyCountsQuery, statusPending)
	if err != nil {
		return fmt.Errorf("insert company indicator yearly counts: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	logger.Info(ctx, "Company indicator counts cache refreshed successfully")
	return nil
}

// companyIndicatorCountsQuery aggregates indicator counts per company BIN.
// Only counts records with status=1 (pending/in_review) and hidden=false.
const companyIndicatorCountsQuery = `
INSERT INTO analytics_company_indicator_counts (
	bin, contract_sum_increase, partnership_intensity, accelerated_payments,
	super_dumping, minimal_dumping, joint_bidders, joint_bidders_pairs,
	joint_bidders_triples, anomalous_prices,
	contract_fragmentation, total_count, updated_at
)
SELECT
	bin,
	SUM(contract_sum_increase)::int,
	SUM(partnership_intensity)::int,
	SUM(accelerated_payments)::int,
	SUM(super_dumping)::int,
	SUM(minimal_dumping)::int,
	SUM(joint_bidders)::int,
	SUM(joint_bidders_pairs)::int,
	SUM(joint_bidders_triples)::int,
	SUM(anomalous_prices)::int,
	SUM(contract_fragmentation)::int,
	(SUM(contract_sum_increase) + SUM(partnership_intensity) + SUM(accelerated_payments) +
	 SUM(super_dumping) + SUM(minimal_dumping) + SUM(joint_bidders) +
	 SUM(anomalous_prices) + SUM(contract_fragmentation))::int,
	NOW()
FROM (
	SELECT customer_bin AS bin, 1 AS contract_sum_increase, 0 AS partnership_intensity,
		   0 AS accelerated_payments, 0 AS super_dumping, 0 AS minimal_dumping,
		   0 AS joint_bidders, 0 AS joint_bidders_pairs, 0 AS joint_bidders_triples,
		   0 AS anomalous_prices, 0 AS contract_fragmentation
	FROM indicators.contract_sum_increase WHERE status = $1 AND hidden = false
	UNION ALL
	SELECT supplier_bin, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0
	FROM indicators.contract_sum_increase WHERE status = $1 AND hidden = false
	UNION ALL
	SELECT customer_bin, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0
	FROM partnerships.partnership_intensity_years WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT supplier_bin, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0
	FROM partnerships.partnership_intensity_years WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT customer_bin, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0
	FROM indicators.accelerated_payments WHERE status = $1 AND hidden = false
	UNION ALL
	SELECT supplier_bin, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0
	FROM indicators.accelerated_payments WHERE status = $1 AND hidden = false
	UNION ALL
	SELECT customer_bin, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0
	FROM indicators.super_dumping WHERE status = $1 AND hidden = false
	UNION ALL
	SELECT supplier_bin, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0
	FROM indicators.super_dumping WHERE status = $1 AND hidden = false
	UNION ALL
	SELECT customer_bin, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0
	FROM indicators.minimal_dumping WHERE status = $1 AND hidden = false
	UNION ALL
	SELECT supplier_bin, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0
	FROM indicators.minimal_dumping WHERE status = $1 AND hidden = false
	UNION ALL
	SELECT participant_bin_1, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0
	FROM partnerships.joint_bidders_2_years WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_2, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0
	FROM partnerships.joint_bidders_2_years WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_1, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0
	FROM partnerships.joint_bidders_3_years WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_2, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0
	FROM partnerships.joint_bidders_3_years WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_3, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0
	FROM partnerships.joint_bidders_3_years WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT customer_bin, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0
	FROM indicators.anomalous_prices WHERE status = $1 AND hidden = false
	UNION ALL
	SELECT supplier_bin, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0
	FROM indicators.anomalous_prices WHERE status = $1 AND hidden = false
	UNION ALL
	SELECT customer_bin, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1
	FROM indicators.contract_fragmentation WHERE status = $1 AND hidden = false
	UNION ALL
	SELECT supplier_bin, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1
	FROM indicators.contract_fragmentation WHERE status = $1 AND hidden = false
) AS all_indicators
GROUP BY bin
HAVING (SUM(contract_sum_increase) + SUM(partnership_intensity) + SUM(accelerated_payments) +
		SUM(super_dumping) + SUM(minimal_dumping) + SUM(joint_bidders) +
		SUM(anomalous_prices) + SUM(contract_fragmentation)) > 0
`

const companyIndicatorYearlyCountsQuery = `
INSERT INTO analytics_company_indicator_yearly_counts (
	bin, year, contract_sum_increase, partnership_intensity, accelerated_payments,
	super_dumping, minimal_dumping, joint_bidders, joint_bidders_pairs,
	joint_bidders_triples, anomalous_prices, contract_fragmentation, total_count, updated_at
)
SELECT
	bin,
	year,
	SUM(contract_sum_increase)::int,
	SUM(partnership_intensity)::int,
	SUM(accelerated_payments)::int,
	SUM(super_dumping)::int,
	SUM(minimal_dumping)::int,
	SUM(joint_bidders)::int,
	SUM(joint_bidders_pairs)::int,
	SUM(joint_bidders_triples)::int,
	SUM(anomalous_prices)::int,
	SUM(contract_fragmentation)::int,
	(SUM(contract_sum_increase) + SUM(partnership_intensity) + SUM(accelerated_payments) +
	 SUM(super_dumping) + SUM(minimal_dumping) + SUM(joint_bidders) +
	 SUM(anomalous_prices) + SUM(contract_fragmentation))::int,
	NOW()
FROM (
	SELECT customer_bin AS bin, year, 1 AS contract_sum_increase, 0 AS partnership_intensity,
		   0 AS accelerated_payments, 0 AS super_dumping, 0 AS minimal_dumping,
		   0 AS joint_bidders, 0 AS joint_bidders_pairs, 0 AS joint_bidders_triples,
		   0 AS anomalous_prices, 0 AS contract_fragmentation
	FROM indicators.contract_sum_increase WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT supplier_bin, year, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0
	FROM indicators.contract_sum_increase WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT customer_bin, year, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0
	FROM partnerships.partnership_intensity_years WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT supplier_bin, year, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0
	FROM partnerships.partnership_intensity_years WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT customer_bin, year, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0
	FROM indicators.accelerated_payments WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT supplier_bin, year, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0
	FROM indicators.accelerated_payments WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT customer_bin, year, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0
	FROM indicators.super_dumping WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT supplier_bin, year, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0
	FROM indicators.super_dumping WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT customer_bin, year, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0
	FROM indicators.minimal_dumping WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT supplier_bin, year, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0
	FROM indicators.minimal_dumping WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_1, year, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0
	FROM partnerships.joint_bidders_2_years WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_2, year, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0
	FROM partnerships.joint_bidders_2_years WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_1, year, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0
	FROM partnerships.joint_bidders_3_years WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_2, year, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0
	FROM partnerships.joint_bidders_3_years WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT participant_bin_3, year, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0
	FROM partnerships.joint_bidders_3_years WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT customer_bin, year, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0
	FROM indicators.anomalous_prices WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT supplier_bin, year, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0
	FROM indicators.anomalous_prices WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT customer_bin, year, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1
	FROM indicators.contract_fragmentation WHERE status = $1 AND hidden = false AND year > 0
	UNION ALL
	SELECT supplier_bin, year, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1
	FROM indicators.contract_fragmentation WHERE status = $1 AND hidden = false AND year > 0
) AS all_indicators
GROUP BY bin, year
HAVING (SUM(contract_sum_increase) + SUM(partnership_intensity) + SUM(accelerated_payments) +
		SUM(super_dumping) + SUM(minimal_dumping) + SUM(joint_bidders) +
		SUM(anomalous_prices) + SUM(contract_fragmentation)) > 0
`
