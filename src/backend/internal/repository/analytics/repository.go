package analytics

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/jackc/pgx/v5"
)

const (
	defaultAnalyticsMaxParticipants = int64(10)
	analyticsStatementTimeout       = "45min"
	analyticsWorkMem                = "256MB"
	analyticsJIT                    = "off"
)

// Repository updates analytics materialized aggregates from base tables.
type Repository struct {
	queries      Queries
	queriesForTx func(pgx.Tx) Queries
	txSrc        interface {
		Begin(context.Context) (pgx.Tx, error)
	}
}

// NewRepository creates an analytics repository.
func NewRepository(
	queries Queries,
	txSrc interface {
		Begin(context.Context) (pgx.Tx, error)
	},
	queriesForTx func(pgx.Tx) Queries,
) *Repository {
	return &Repository{
		queries:      queries,
		txSrc:        txSrc,
		queriesForTx: queriesForTx,
	}
}

// HasData reports whether any analytics aggregates contain rows.
func (r *Repository) HasData(ctx context.Context) (bool, error) {
	if r == nil || r.queries == nil {
		return false, fmt.Errorf("analytics repository is not initialized")
	}

	hasData, err := r.queries.HasAnyAnalyticsData(ctx)
	if err != nil {
		return false, err
	}

	return hasData != nil && *hasData, nil
}

// RefreshAll refreshes all analytics aggregate tables in full-refresh mode.
func (r *Repository) RefreshAll(ctx context.Context, cfg serviceconfig.BusinessConfig) error {
	if r == nil || r.queries == nil {
		return fmt.Errorf("analytics repository is not initialized")
	}

	if r.txSrc == nil || r.queriesForTx == nil {
		return fmt.Errorf("analytics transaction dependencies are not initialized")
	}

	tx, err := r.txSrc.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin analytics refresh transaction: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	queries := r.queriesForTx(tx)
	if err = configureRefreshTransaction(ctx, queries); err != nil {
		return err
	}
	ready, err := queries.GuardAnalyticsAgainstJointBiddersRecalculation(ctx)
	if err != nil {
		return fmt.Errorf("synchronize with joint-bidder recalculation: %w", err)
	}
	if !ready {
		return fmt.Errorf("joint-bidder recalculation is not published")
	}

	minYear := int32(contractmodel.MinFinYear)
	maxYear := int32(time.Now().UTC().Year())
	txRepository := &Repository{queries: queries}
	if err = txRepository.refreshAll(ctx, minYear, maxYear, cfg); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit analytics refresh transaction: %w", err)
	}
	committed = true
	return nil
}

// RefreshMarketStats refreshes the overview market statistics independently of joint bidders.
func (r *Repository) RefreshMarketStats(
	ctx context.Context,
	cfg serviceconfig.BusinessConfig,
) error {
	minYear := int32(contractmodel.MinFinYear)
	maxYear := int32(time.Now().UTC().Year())
	return r.refreshInTransaction(ctx, "market analytics", func(repository *Repository) error {
		return repository.makeMarketStatsRefresher(minYear, maxYear, cfg)(ctx)
	})
}

// RefreshRiskIndicators refreshes only aggregates affected by risk-indicator materialization.
func (r *Repository) RefreshRiskIndicators(ctx context.Context) error {
	return r.refreshInTransaction(ctx, "risk-indicator analytics", func(repository *Repository) error {
		minYear := int32(contractmodel.MinFinYear)
		maxYear := int32(time.Now().UTC().Year())
		for _, refresher := range []func(context.Context) error{
			repository.makeIndicatorsByYearRefresher(minYear, maxYear),
			repository.makeIndicatorsByRegionRefresher(minYear, maxYear),
			repository.makeCompanyIndicatorCountsRefresher,
			repository.makeCompanyIndicatorYearlyCountsRefresher,
			repository.makeCompanyRiskRefresher,
		} {
			if err := refresher(ctx); err != nil {
				return fmt.Errorf("refresh risk-indicator analytics: %w", err)
			}
		}
		return nil
	})
}

func (r *Repository) refreshInTransaction(
	ctx context.Context,
	operation string,
	refresh func(*Repository) error,
) error {
	if r == nil || r.queries == nil {
		return fmt.Errorf("analytics repository is not initialized")
	}
	if r.txSrc == nil || r.queriesForTx == nil {
		return fmt.Errorf("analytics transaction dependencies are not initialized")
	}

	tx, err := r.txSrc.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin %s refresh transaction: %w", operation, err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	queries := r.queriesForTx(tx)
	if err = configureRefreshTransaction(ctx, queries); err != nil {
		return err
	}
	if err = refresh(&Repository{queries: queries}); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit %s refresh transaction: %w", operation, err)
	}
	committed = true
	return nil
}

func (r *Repository) refreshAll(
	ctx context.Context,
	minYear int32,
	maxYear int32,
	cfg serviceconfig.BusinessConfig,
) error {
	refreshers := []struct {
		name string
		fn   func(*Repository, context.Context) error
	}{
		{"market_stats", func(repository *Repository, ctx context.Context) error {
			return repository.makeMarketStatsRefresher(minYear, maxYear, cfg)(ctx)
		}},
		{"regional_trends", func(repository *Repository, ctx context.Context) error {
			return repository.makeRegionalTrendsRefresher(minYear, maxYear, cfg)(ctx)
		}},
		{"tender_competition", func(repository *Repository, ctx context.Context) error {
			return repository.makeTenderCompetitionRefresher(minYear, maxYear)(ctx)
		}},
		{"participant_distribution", func(repository *Repository, ctx context.Context) error {
			return repository.makeParticipantDistributionRefresher(ctx)
		}},
		{"indicators_by_year", func(repository *Repository, ctx context.Context) error {
			return repository.makeIndicatorsByYearRefresher(minYear, maxYear)(ctx)
		}},
		{"indicators_by_region", func(repository *Repository, ctx context.Context) error {
			return repository.makeIndicatorsByRegionRefresher(minYear, maxYear)(ctx)
		}},
		{"partnership_by_trade_method", func(repository *Repository, ctx context.Context) error {
			return repository.makePartnershipByTradeMethodRefresher(minYear, maxYear)(ctx)
		}},
		{"company_indicator_counts", func(repository *Repository, ctx context.Context) error {
			return repository.makeCompanyIndicatorCountsRefresher(ctx)
		}},
		{"company_indicator_yearly_counts", func(repository *Repository, ctx context.Context) error {
			return repository.makeCompanyIndicatorYearlyCountsRefresher(ctx)
		}},
		{"company_risk", func(repository *Repository, ctx context.Context) error {
			return repository.makeCompanyRiskRefresher(ctx)
		}},
	}

	for _, refresher := range refreshers {
		if err := refresher.fn(r, ctx); err != nil {
			return fmt.Errorf("refresh %s: %w", refresher.name, err)
		}
	}
	return nil
}

func configureRefreshTransaction(ctx context.Context, queries Queries) error {
	if err := queries.SetAnalyticsStatementTimeout(ctx, analyticsStatementTimeout); err != nil {
		return fmt.Errorf("set statement timeout: %w", err)
	}
	if err := queries.SetAnalyticsWorkMem(ctx, analyticsWorkMem); err != nil {
		return fmt.Errorf("set work mem: %w", err)
	}
	if err := queries.SetAnalyticsJIT(ctx, analyticsJIT); err != nil {
		return fmt.Errorf("set jit: %w", err)
	}
	return nil
}

func (r *Repository) makeMarketStatsRefresher(
	minYear int32,
	maxYear int32,
	config serviceconfig.BusinessConfig,
) func(context.Context) error {
	return func(ctx context.Context) error {
		if err := r.queries.RefreshAnalyticsMarketStats(
			ctx,
			db.RefreshAnalyticsMarketStatsParams{
				MinYear:                   minYear,
				MaxYear:                   maxYear,
				IndicatorSumThreshold:     config.IndicatorSumThreshold,
				AnomalousPriceMinPrice:    config.AnomalousPriceMinPrice,
				DirectProcurementPatterns: directProcurementPatterns(),
			},
		); err != nil {
			return fmt.Errorf("refresh market stats: %w", err)
		}

		return nil
	}
}

func (r *Repository) makeRegionalTrendsRefresher(
	minYear int32,
	maxYear int32,
	config serviceconfig.BusinessConfig,
) func(context.Context) error {
	return func(ctx context.Context) error {
		if err := r.queries.RefreshAnalyticsRegionalTrends(
			ctx,
			db.RefreshAnalyticsRegionalTrendsParams{
				MinYear:                   minYear,
				MaxYear:                   maxYear,
				IndicatorSumThreshold:     config.IndicatorSumThreshold,
				AnomalousPriceMinPrice:    config.AnomalousPriceMinPrice,
				DirectProcurementPatterns: directProcurementPatterns(),
			},
		); err != nil {
			return fmt.Errorf("refresh regional trends: %w", err)
		}

		return nil
	}
}

func (r *Repository) makeTenderCompetitionRefresher(
	minYear int32,
	maxYear int32,
) func(context.Context) error {
	return func(ctx context.Context) error {
		if err := r.queries.RefreshAnalyticsTenderCompetition(
			ctx,
			db.RefreshAnalyticsTenderCompetitionParams{
				MinYear:                  minYear,
				MaxYear:                  maxYear,
				DirectProcurementMethods: directProcurementMethods(),
			},
		); err != nil {
			return fmt.Errorf("refresh tender competition: %w", err)
		}

		return nil
	}
}

func (r *Repository) makeParticipantDistributionRefresher(ctx context.Context) error {
	if defaultAnalyticsMaxParticipants <= 0 {
		return fmt.Errorf("refresh participant distribution: invalid max participants")
	}

	if err := r.queries.RefreshAnalyticsParticipantDistribution(
		ctx,
		db.RefreshAnalyticsParticipantDistributionParams{
			MaxParticipants:          defaultAnalyticsMaxParticipants,
			DirectProcurementMethods: directProcurementMethods(),
		},
	); err != nil {
		return fmt.Errorf("refresh participant distribution: %w", err)
	}

	return nil
}

func (r *Repository) makeIndicatorsByYearRefresher(
	minYear int32,
	maxYear int32,
) func(context.Context) error {
	return func(ctx context.Context) error {
		indicatorIDs, indicatorLabels := analyticsIndicatorCatalogParams()
		if err := r.queries.RefreshAnalyticsIndicatorsByYear(
			ctx,
			db.RefreshAnalyticsIndicatorsByYearParams{
				MinYear:         minYear,
				MaxYear:         maxYear,
				IndicatorIds:    indicatorIDs,
				IndicatorLabels: indicatorLabels,
			},
		); err != nil {
			return fmt.Errorf("refresh indicators by year: %w", err)
		}
		if err := r.queries.RefreshRoadmapAnalyticsIndicatorsByYear(
			ctx,
			db.RefreshRoadmapAnalyticsIndicatorsByYearParams{
				MinYear: minYear, MaxYear: maxYear,
				IndicatorIds: indicatorIDs, IndicatorLabels: indicatorLabels,
			},
		); err != nil {
			return fmt.Errorf("refresh roadmap indicators by year: %w", err)
		}

		return nil
	}
}

func (r *Repository) makeIndicatorsByRegionRefresher(
	minYear int32,
	maxYear int32,
) func(context.Context) error {
	return func(ctx context.Context) error {
		indicatorIDs, indicatorLabels := analyticsIndicatorCatalogParams()
		if err := r.queries.RefreshAnalyticsIndicatorsByRegion(
			ctx,
			db.RefreshAnalyticsIndicatorsByRegionParams{
				MinYear:            minYear,
				MaxYear:            maxYear,
				RegionNameFallback: analyticsRegionNameFallback,
				IndicatorIds:       indicatorIDs,
				IndicatorLabels:    indicatorLabels,
			},
		); err != nil {
			return fmt.Errorf("refresh indicators by region: %w", err)
		}
		if err := r.queries.RefreshRoadmapAnalyticsIndicatorsByRegion(
			ctx,
			db.RefreshRoadmapAnalyticsIndicatorsByRegionParams{
				MinYear: minYear, MaxYear: maxYear,
				RegionNameFallback: analyticsRegionNameFallback,
				IndicatorIds:       indicatorIDs, IndicatorLabels: indicatorLabels,
			},
		); err != nil {
			return fmt.Errorf("refresh roadmap indicators by region: %w", err)
		}

		return nil
	}
}

func (r *Repository) makePartnershipByTradeMethodRefresher(
	minYear int32,
	maxYear int32,
) func(context.Context) error {
	return func(ctx context.Context) error {
		if err := r.queries.RefreshAnalyticsPartnershipByTradeMethod(
			ctx,
			db.RefreshAnalyticsPartnershipByTradeMethodParams{
				MinYear: minYear,
				MaxYear: maxYear,
			},
		); err != nil {
			return fmt.Errorf("refresh partnership by trade method: %w", err)
		}

		return nil
	}
}

func (r *Repository) makeCompanyIndicatorCountsRefresher(ctx context.Context) error {
	if err := r.queries.RefreshRegionalCompanySignals(ctx); err != nil {
		return fmt.Errorf("refresh regional company signals: %w", err)
	}
	if err := r.queries.RefreshAnalyticsCompanyIndicatorCounts(ctx); err != nil {
		return fmt.Errorf("refresh company indicator counts: %w", err)
	}
	if err := r.queries.RefreshRoadmapCompanyIndicatorCounts(ctx); err != nil {
		return fmt.Errorf("refresh roadmap company indicator counts: %w", err)
	}

	return nil
}

func (r *Repository) makeCompanyIndicatorYearlyCountsRefresher(ctx context.Context) error {
	if err := r.queries.RefreshAnalyticsCompanyIndicatorYearlyCounts(ctx); err != nil {
		return fmt.Errorf("refresh company indicator yearly counts: %w", err)
	}

	return nil
}

func (r *Repository) makeCompanyRiskRefresher(ctx context.Context) error {
	if err := r.queries.RefreshRegionalCompanyRisk(ctx); err != nil {
		return fmt.Errorf("refresh regional company risk: %w", err)
	}
	if err := r.queries.RefreshRegionalCompanyRiskHistory(ctx); err != nil {
		return fmt.Errorf("refresh regional company risk history: %w", err)
	}
	if err := r.queries.RefreshAnalyticsCompanyRiskYearly(ctx); err != nil {
		return fmt.Errorf("refresh yearly company risk: %w", err)
	}
	if err := r.queries.RefreshAnalyticsCompanyRiskMonthly(ctx); err != nil {
		return fmt.Errorf("refresh monthly company risk: %w", err)
	}

	return nil
}
