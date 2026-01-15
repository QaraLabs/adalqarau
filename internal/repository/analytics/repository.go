package analytics

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

const (
	// StatusPending for indicator records awaiting review.
	StatusPending = 1
	// MinYear is the minimum year for analytics data.
	MinYear = 2016
)

// Repository handles database operations for analytics cache tables.
type Repository struct {
	pool database.DBPool
}

// NewRepository creates a new analytics repository instance.
func NewRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}

// logRefreshStart logs the start of a table refresh and returns the start time.
func (r *Repository) logRefreshStart(ctx context.Context, tableName string) time.Time {
	start := time.Now()
	_, err := r.pool.Exec(ctx, `
		INSERT INTO analytics_refresh_log (table_name, started_at, status)
		VALUES ($1, $2, 'running')
	`, tableName, start)
	if err != nil {
		logger.Error(ctx, "Failed to log refresh start", logger.WithError(err))
	}
	return start
}

// logRefreshComplete logs the completion of a table refresh.
func (r *Repository) logRefreshComplete(
	ctx context.Context,
	tableName string,
	start time.Time,
	rowsAffected int64,
	err error,
) {
	status := "completed"
	var errMsg *string
	if err != nil {
		status = "failed"
		msg := err.Error()
		errMsg = &msg
	}

	_, execErr := r.pool.Exec(ctx, `
		UPDATE analytics_refresh_log
		SET completed_at = $1, rows_affected = $2, status = $3, error_message = $4
		WHERE table_name = $5 AND started_at = $6
	`, time.Now(), rowsAffected, status, errMsg, tableName, start)
	if execErr != nil {
		logger.Error(ctx, "Failed to log refresh completion", logger.WithError(execErr))
	}
}

// RefreshMarketStats refreshes the market statistics cache table.
func (r *Repository) RefreshMarketStats(ctx context.Context) error {
	const tableName = "analytics_market_stats"
	start := r.logRefreshStart(ctx, tableName)

	query := `
		WITH stats AS (
			SELECT
				fin_year,
				COUNT(*) as contract_count,
				COUNT(DISTINCT supplier_bin) as unique_suppliers,
				COUNT(DISTINCT customer_bin) as unique_customers
			FROM contracts
			WHERE fin_year >= $1
			GROUP BY fin_year
		)
		INSERT INTO analytics_market_stats (fin_year, contract_count, unique_suppliers, unique_customers, updated_at)
		SELECT fin_year, contract_count, unique_suppliers, unique_customers, NOW()
		FROM stats
		ON CONFLICT (fin_year) DO UPDATE SET
			contract_count = EXCLUDED.contract_count,
			unique_suppliers = EXCLUDED.unique_suppliers,
			unique_customers = EXCLUDED.unique_customers,
			updated_at = NOW()
	`

	result, err := r.pool.Exec(ctx, query, MinYear)
	r.logRefreshComplete(ctx, tableName, start, result.RowsAffected(), err)
	return err
}

// RefreshTenderCompetition refreshes tender competition cache for both filtered and unfiltered variants.
func (r *Repository) RefreshTenderCompetition(ctx context.Context) error {
	const tableName = "analytics_tender_competition"
	start := r.logRefreshStart(ctx, tableName)

	// First, refresh unfiltered data
	queryUnfiltered := `
		WITH tender_counts AS (
			SELECT
				c.fin_year,
				tp.trd_buy_id,
				COUNT(DISTINCT tp.supplier_bin) as participant_count
			FROM tender_participants tp
			JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
			WHERE c.fin_year >= $1
			GROUP BY c.fin_year, tp.trd_buy_id
		),
		aggregated AS (
			SELECT
				fin_year,
				AVG(participant_count) as avg_participants,
				COUNT(DISTINCT trd_buy_id) as total_tenders
			FROM tender_counts
			GROUP BY fin_year
		)
		INSERT INTO analytics_tender_competition
			(exclude_direct_procurement, fin_year, avg_participants, total_tenders, updated_at)
		SELECT false, fin_year, avg_participants, total_tenders, NOW()
		FROM aggregated
		ON CONFLICT (exclude_direct_procurement, fin_year) DO UPDATE SET
			avg_participants = EXCLUDED.avg_participants,
			total_tenders = EXCLUDED.total_tenders,
			updated_at = NOW()
	`

	_, err := r.pool.Exec(ctx, queryUnfiltered, MinYear)
	if err != nil {
		r.logRefreshComplete(ctx, tableName, start, 0, err)
		return err
	}

	// Then, refresh filtered data (excluding direct procurement)
	queryFiltered := `
		WITH tender_counts AS (
			SELECT
				c.fin_year,
				tp.trd_buy_id,
				COUNT(DISTINCT tp.supplier_bin) as participant_count
			FROM tender_participants tp
			JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
			WHERE c.fin_year >= $1
			AND c.fakt_trade_name NOT IN (
				'Из одного источника по несостоявшимся закупкам',
				'Из одного источника по несостоявшимся закупкам не ГЗ',
				'Из одного источника путем прямого заключения договора',
				'Из одного источника путем прямого заключения договора (не ГЗ)',
				'Из одного источника путем прямого заключения договора по питанию обучающихся'
			)
			GROUP BY c.fin_year, tp.trd_buy_id
		),
		aggregated AS (
			SELECT
				fin_year,
				AVG(participant_count) as avg_participants,
				COUNT(DISTINCT trd_buy_id) as total_tenders
			FROM tender_counts
			GROUP BY fin_year
		)
		INSERT INTO analytics_tender_competition
			(exclude_direct_procurement, fin_year, avg_participants, total_tenders, updated_at)
		SELECT true, fin_year, avg_participants, total_tenders, NOW()
		FROM aggregated
		ON CONFLICT (exclude_direct_procurement, fin_year) DO UPDATE SET
			avg_participants = EXCLUDED.avg_participants,
			total_tenders = EXCLUDED.total_tenders,
			updated_at = NOW()
	`

	result, err := r.pool.Exec(ctx, queryFiltered, MinYear)
	r.logRefreshComplete(ctx, tableName, start, result.RowsAffected(), err)
	return err
}

// RefreshParticipantDistribution refreshes participant distribution cache.
func (r *Repository) RefreshParticipantDistribution(ctx context.Context) error {
	const tableName = "analytics_participant_distribution"
	const maxParticipants = 10
	start := r.logRefreshStart(ctx, tableName)

	// Clear existing data
	_, err := r.pool.Exec(ctx, "DELETE FROM analytics_participant_distribution")
	if err != nil {
		r.logRefreshComplete(ctx, tableName, start, 0, err)
		return err
	}

	// Refresh unfiltered data
	queryUnfiltered := `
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
			(exclude_direct_procurement, participant_count, tender_count, label, total_tenders, updated_at)
		SELECT
			false,
			b.bucket,
			b.tender_count,
			CASE WHEN b.bucket >= $1 THEN $1::text || '+' ELSE b.bucket::text END,
			(SELECT total_tenders FROM total),
			NOW()
		FROM bucketed b
		ORDER BY b.bucket
	`

	_, err = r.pool.Exec(ctx, queryUnfiltered, maxParticipants)
	if err != nil {
		r.logRefreshComplete(ctx, tableName, start, 0, err)
		return err
	}

	// Refresh filtered data (excluding direct procurement)
	queryFiltered := `
		WITH tender_counts AS (
			SELECT
				tp.trd_buy_id,
				COUNT(DISTINCT tp.supplier_bin) as participant_count
			FROM tender_participants tp
			JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
			WHERE c.fakt_trade_name NOT IN (
				'Из одного источника по несостоявшимся закупкам',
				'Из одного источника по несостоявшимся закупкам не ГЗ',
				'Из одного источника путем прямого заключения договора',
				'Из одного источника путем прямого заключения договора (не ГЗ)',
				'Из одного источника путем прямого заключения договора по питанию обучающихся'
			)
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
			(exclude_direct_procurement, participant_count, tender_count, label, total_tenders, updated_at)
		SELECT
			true,
			b.bucket,
			b.tender_count,
			CASE WHEN b.bucket >= $1 THEN $1::text || '+' ELSE b.bucket::text END,
			(SELECT total_tenders FROM total),
			NOW()
		FROM bucketed b
		ORDER BY b.bucket
	`

	result, err := r.pool.Exec(ctx, queryFiltered, maxParticipants)
	r.logRefreshComplete(ctx, tableName, start, result.RowsAffected(), err)
	return err
}

// RefreshIndicatorsByYear refreshes indicators by year cache.
func (r *Repository) RefreshIndicatorsByYear(ctx context.Context) error {
	const tableName = "analytics_indicators_by_year"
	start := r.logRefreshStart(ctx, tableName)

	// Clear existing data
	_, err := r.pool.Exec(ctx, "DELETE FROM analytics_indicators_by_year")
	if err != nil {
		r.logRefreshComplete(ctx, tableName, start, 0, err)
		return err
	}

	// Define indicator tables
	indicators := []struct {
		table     string
		indicator string
		label     string
	}{
		{"contract_diffs", "CONTRACT_DIFF", "Увеличение суммы договора"},
		{"dumping_contracts", "DUMPING_CONTRACT", "Сверх демпинговые договора"},
		{
			"minimal_dumping_contracts",
			"MINIMAL_DUMPING_CONTRACT",
			"Минимальные демпинговые договора",
		},
		{"problematic_contracts", "PROBLEMATIC_CONTRACT", "Ускоренное согласование оплаты"},
		{"customer_supplier_pairs", "CUSTOMER_SUPPLIER_PAIR", "Анализ интенсивности партнерства"},
		{"frequent_cobidders", "FREQUENT_COBIDDERS", "Частые совместные участники"},
		{"anomalous_prices", "ANOMALOUS_PRICES", "Аномальные цены"},
	}

	for _, ind := range indicators {
		query := `
			INSERT INTO analytics_indicators_by_year
				(indicator, label, fin_year, pending_count, updated_at)
			SELECT $1, $2, year, COUNT(*), NOW()
			FROM ` + ind.table + `
			WHERE status = $3 AND year >= $4
			GROUP BY year
			ON CONFLICT (indicator, fin_year) DO UPDATE SET
				pending_count = EXCLUDED.pending_count,
				updated_at = NOW()
		`
		_, err = r.pool.Exec(ctx, query, ind.indicator, ind.label, StatusPending, MinYear)
		if err != nil {
			r.logRefreshComplete(ctx, tableName, start, 0, err)
			return err
		}
	}

	r.logRefreshComplete(ctx, tableName, start, 0, nil)
	return nil
}

// RefreshIndicatorsByRegion refreshes indicators by region cache.
func (r *Repository) RefreshIndicatorsByRegion(ctx context.Context) error {
	const tableName = "analytics_indicators_by_region"
	start := r.logRefreshStart(ctx, tableName)

	// Clear existing data
	_, err := r.pool.Exec(ctx, "DELETE FROM analytics_indicators_by_region")
	if err != nil {
		r.logRefreshComplete(ctx, tableName, start, 0, err)
		return err
	}

	// Get all regions
	regionsQuery := `
		SELECT region_id, values[1] as region_name
		FROM regions
		WHERE region_id > 0
		ORDER BY region_id
	`
	rows, err := r.pool.Query(ctx, regionsQuery)
	if err != nil {
		r.logRefreshComplete(ctx, tableName, start, 0, err)
		return err
	}
	defer rows.Close()

	type regionInfo struct {
		ID   int32
		Name string
	}
	var regions []regionInfo
	for rows.Next() {
		var reg regionInfo
		if scanErr := rows.Scan(&reg.ID, &reg.Name); scanErr != nil {
			continue
		}
		regions = append(regions, reg)
	}

	// Define indicator tables
	indicators := []struct {
		table     string
		indicator string
		label     string
	}{
		{"contract_diffs", "CONTRACT_DIFF", "Увеличение суммы договора"},
		{"dumping_contracts", "DUMPING_CONTRACT", "Сверх демпинговые договора"},
		{
			"minimal_dumping_contracts",
			"MINIMAL_DUMPING_CONTRACT",
			"Минимальные демпинговые договора",
		},
		{"problematic_contracts", "PROBLEMATIC_CONTRACT", "Ускоренное согласование оплаты"},
		{"customer_supplier_pairs", "CUSTOMER_SUPPLIER_PAIR", "Анализ интенсивности партнерства"},
		{"frequent_cobidders", "FREQUENT_COBIDDERS", "Частые совместные участники"},
		{"anomalous_prices", "ANOMALOUS_PRICES", "Аномальные цены"},
	}

	for _, region := range regions {
		// Get total contracts for region
		var totalContracts int64
		err = r.pool.QueryRow(ctx, `
			SELECT COUNT(*) FROM contracts WHERE region_id = $1
		`, region.ID).Scan(&totalContracts)
		if err != nil {
			continue
		}

		for _, ind := range indicators {
			query := `
				INSERT INTO analytics_indicators_by_region
					(region_id, region_name, indicator, label, pending_count, total_contracts, updated_at)
				SELECT $1, $2, $3, $4, COUNT(*), $5, NOW()
				FROM ` + ind.table + `
				WHERE status = $6 AND region_id = $1
				ON CONFLICT (region_id, indicator) DO UPDATE SET
					pending_count = EXCLUDED.pending_count,
					total_contracts = EXCLUDED.total_contracts,
					updated_at = NOW()
			`
			_, err = r.pool.Exec(
				ctx,
				query,
				region.ID,
				region.Name,
				ind.indicator,
				ind.label,
				totalContracts,
				StatusPending,
			)
			if err != nil {
				logger.Error(ctx, "Error refreshing region indicator",
					logger.WithInt("region_id", int(region.ID)),
					logger.WithString("indicator", ind.indicator),
					logger.WithError(err))
			}
		}
	}

	r.logRefreshComplete(ctx, tableName, start, 0, nil)
	return nil
}

// RefreshHighRiskCobidders refreshes high-risk cobidders cache.
func (r *Repository) RefreshHighRiskCobidders(ctx context.Context) error {
	const tableName = "analytics_high_risk_cobidders"
	const threshold = 70.0
	start := r.logRefreshStart(ctx, tableName)

	// Clear existing data
	_, err := r.pool.Exec(ctx, "DELETE FROM analytics_high_risk_cobidders")
	if err != nil {
		r.logRefreshComplete(ctx, tableName, start, 0, err)
		return err
	}

	// Pairs (participant_count=2)
	query := `
		INSERT INTO analytics_high_risk_cobidders
			(participant_count, threshold, fin_year, pair_count, updated_at)
		SELECT 2, $1, year, COUNT(*), NOW()
		FROM frequent_cobidders
		WHERE max_percentage >= $1 AND year >= $2
		GROUP BY year
	`
	_, err = r.pool.Exec(ctx, query, threshold, MinYear)
	if err != nil {
		r.logRefreshComplete(ctx, tableName, start, 0, err)
		return err
	}

	// Triples (participant_count=3)
	query = `
		INSERT INTO analytics_high_risk_cobidders
			(participant_count, threshold, fin_year, pair_count, updated_at)
		SELECT 3, $1, year, COUNT(*), NOW()
		FROM frequent_cobidders_3
		WHERE max_percentage >= $1 AND year >= $2
		GROUP BY year
	`
	_, _ = r.pool.Exec(ctx, query, threshold, MinYear) // Ignore error if table doesn't exist

	// Quadruples (participant_count=4)
	query = `
		INSERT INTO analytics_high_risk_cobidders
			(participant_count, threshold, fin_year, pair_count, updated_at)
		SELECT 4, $1, year, COUNT(*), NOW()
		FROM frequent_cobidders_4
		WHERE max_percentage >= $1 AND year >= $2
		GROUP BY year
	`
	_, _ = r.pool.Exec(ctx, query, threshold, MinYear) // Ignore error if table doesn't exist

	r.logRefreshComplete(ctx, tableName, start, 0, nil)
	return nil
}

// RefreshPartnershipByTradeMethod refreshes partnership by trade method cache.
func (r *Repository) RefreshPartnershipByTradeMethod(ctx context.Context) error {
	const tableName = "analytics_partnership_by_trade_method"
	start := r.logRefreshStart(ctx, tableName)

	// Clear existing data
	_, err := r.pool.Exec(ctx, "DELETE FROM analytics_partnership_by_trade_method")
	if err != nil {
		r.logRefreshComplete(ctx, tableName, start, 0, err)
		return err
	}

	query := `
		WITH pair_contracts AS (
			SELECT DISTINCT csp.id as pair_id, csp.year, c.fakt_trade_name
			FROM customer_supplier_pairs csp
			JOIN contracts c ON c.customer_bin = csp.customer_bin
				AND c.supplier_bin = csp.supplier_bin AND c.fin_year = csp.year
			WHERE csp.status = $1 AND csp.year >= $2
				AND c.fakt_trade_name IS NOT NULL AND c.fakt_trade_name != ''
		)
		INSERT INTO analytics_partnership_by_trade_method
			(trade_method, fin_year, pair_count, updated_at)
		SELECT fakt_trade_name, year, COUNT(DISTINCT pair_id), NOW()
		FROM pair_contracts
		GROUP BY fakt_trade_name, year
		ORDER BY fakt_trade_name, year
	`

	result, err := r.pool.Exec(ctx, query, StatusPending, MinYear)
	r.logRefreshComplete(ctx, tableName, start, result.RowsAffected(), err)
	return err
}
