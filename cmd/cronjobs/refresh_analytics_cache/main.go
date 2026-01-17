package refresh_analytics_cache

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

const (
	defaultFromYear = 2016
	defaultToYear   = 2030
)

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

	if err := refreshMarketStats(taskCtx, pool); err != nil {
		logger.Error(ctx, "Error refreshing market stats cache", logger.WithError(err))
		return
	}

	if err := refreshTenderCompetition(taskCtx, pool); err != nil {
		logger.Error(ctx, "Error refreshing tender competition cache", logger.WithError(err))
		return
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
		AND c.fakt_trade_name NOT IN (
			'Из одного источника по несостоявшимся закупкам',
			'Из одного источника по несостоявшимся закупкам не ГЗ',
			'Из одного источника путем прямого заключения договора',
			'Из одного источника путем прямого заключения договора (не ГЗ)',
			'Из одного источника путем прямого заключения договора по питанию обучающихся'
		)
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
