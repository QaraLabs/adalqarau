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
	analyticsPendingStatus          = int32(1)
	analyticsStatementTimeout       = "45min"
	analyticsWorkMem                = "256MB"
	analyticsJIT                    = "off"
)

// Service updates analytics materialized aggregates from base tables.
type Service struct {
	queries      Queries
	queriesForTx func(pgx.Tx) Queries
	txSrc        interface {
		Begin(context.Context) (pgx.Tx, error)
	}
}

// NewService creates a new analytics service.
func NewService(
	queries Queries,
	txSrc interface {
		Begin(context.Context) (pgx.Tx, error)
	},
	queriesForTx func(pgx.Tx) Queries,
) *Service {
	return &Service{
		queries:      queries,
		txSrc:        txSrc,
		queriesForTx: queriesForTx,
	}
}

// HasData reports whether any analytics aggregates contain rows.
func (s *Service) HasData(ctx context.Context) (bool, error) {
	if s == nil || s.queries == nil {
		return false, fmt.Errorf("analytics service is not initialized")
	}

	hasData, err := s.queries.HasAnyAnalyticsData(ctx)
	if err != nil {
		return false, err
	}

	return hasData != nil && *hasData, nil
}

// RefreshAll refreshes all analytics aggregate tables in full-refresh mode.
func (s *Service) RefreshAll(ctx context.Context, cfg serviceconfig.BusinessConfig) error {
	if s == nil || s.queries == nil {
		return fmt.Errorf("analytics service is not initialized")
	}

	if s.txSrc == nil || s.queriesForTx == nil {
		return fmt.Errorf("analytics transaction dependencies are not initialized")
	}

	tx, err := s.txSrc.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin analytics refresh transaction: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	queries := s.queriesForTx(tx)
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
	txService := &Service{queries: queries}
	if err = txService.refreshAll(ctx, minYear, maxYear, cfg); err != nil {
		return err
	}
	if err = queries.DeleteIndicatorResponseCacheByIndicators(
		ctx,
		[]string{"analytics", "home", "visualization"},
	); err != nil {
		return fmt.Errorf("invalidate analytics response cache: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit analytics refresh transaction: %w", err)
	}
	committed = true
	return nil
}

func (s *Service) refreshAll(
	ctx context.Context,
	minYear int32,
	maxYear int32,
	cfg serviceconfig.BusinessConfig,
) error {
	refreshers := []struct {
		name string
		fn   func(*Service, context.Context) error
	}{
		{"market_stats", func(svc *Service, ctx context.Context) error {
			return svc.makeMarketStatsRefresher(minYear, maxYear, cfg)(ctx)
		}},
		{"regional_trends", func(svc *Service, ctx context.Context) error {
			return svc.makeRegionalTrendsRefresher(minYear, maxYear, cfg)(ctx)
		}},
		{"tender_competition", func(svc *Service, ctx context.Context) error {
			return svc.makeTenderCompetitionRefresher(minYear, maxYear)(ctx)
		}},
		{"participant_distribution", func(svc *Service, ctx context.Context) error {
			return svc.makeParticipantDistributionRefresher(ctx)
		}},
		{"indicators_by_year", func(svc *Service, ctx context.Context) error {
			return svc.makeIndicatorsByYearRefresher(minYear, maxYear)(ctx)
		}},
		{"indicators_by_region", func(svc *Service, ctx context.Context) error {
			return svc.makeIndicatorsByRegionRefresher(minYear, maxYear)(ctx)
		}},
		{"partnership_by_trade_method", func(svc *Service, ctx context.Context) error {
			return svc.makePartnershipByTradeMethodRefresher(minYear, maxYear)(ctx)
		}},
		{"company_indicator_counts", func(svc *Service, ctx context.Context) error {
			return svc.makeCompanyIndicatorCountsRefresher(ctx)
		}},
		{"company_indicator_yearly_counts", func(svc *Service, ctx context.Context) error {
			return svc.makeCompanyIndicatorYearlyCountsRefresher(ctx)
		}},
	}

	for _, refresher := range refreshers {
		if err := refresher.fn(s, ctx); err != nil {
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

func (s *Service) makeMarketStatsRefresher(
	minYear int32,
	maxYear int32,
	config serviceconfig.BusinessConfig,
) func(context.Context) error {
	return func(ctx context.Context) error {
		if err := s.queries.RefreshAnalyticsMarketStats(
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

func (s *Service) makeRegionalTrendsRefresher(
	minYear int32,
	maxYear int32,
	config serviceconfig.BusinessConfig,
) func(context.Context) error {
	return func(ctx context.Context) error {
		if err := s.queries.RefreshAnalyticsRegionalTrends(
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

func (s *Service) makeTenderCompetitionRefresher(
	minYear int32,
	maxYear int32,
) func(context.Context) error {
	return func(ctx context.Context) error {
		if err := s.queries.RefreshAnalyticsTenderCompetition(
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

func (s *Service) makeParticipantDistributionRefresher(ctx context.Context) error {
	if defaultAnalyticsMaxParticipants <= 0 {
		return fmt.Errorf("refresh participant distribution: invalid max participants")
	}

	if err := s.queries.RefreshAnalyticsParticipantDistribution(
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

func (s *Service) makeIndicatorsByYearRefresher(
	minYear int32,
	maxYear int32,
) func(context.Context) error {
	return func(ctx context.Context) error {
		indicatorIDs, indicatorLabels := analyticsIndicatorCatalogParams()
		if err := s.queries.RefreshAnalyticsIndicatorsByYear(
			ctx,
			db.RefreshAnalyticsIndicatorsByYearParams{
				MinYear:         minYear,
				MaxYear:         maxYear,
				IndicatorIds:    indicatorIDs,
				IndicatorLabels: indicatorLabels,
				PendingStatus:   analyticsPendingStatus,
			},
		); err != nil {
			return fmt.Errorf("refresh indicators by year: %w", err)
		}

		return nil
	}
}

func (s *Service) makeIndicatorsByRegionRefresher(
	minYear int32,
	maxYear int32,
) func(context.Context) error {
	return func(ctx context.Context) error {
		indicatorIDs, indicatorLabels := analyticsIndicatorCatalogParams()
		if err := s.queries.RefreshAnalyticsIndicatorsByRegion(
			ctx,
			db.RefreshAnalyticsIndicatorsByRegionParams{
				MinYear:            minYear,
				MaxYear:            maxYear,
				RegionNameFallback: analyticsRegionNameFallback,
				IndicatorIds:       indicatorIDs,
				IndicatorLabels:    indicatorLabels,
				PendingStatus:      analyticsPendingStatus,
			},
		); err != nil {
			return fmt.Errorf("refresh indicators by region: %w", err)
		}

		return nil
	}
}

func (s *Service) makePartnershipByTradeMethodRefresher(
	minYear int32,
	maxYear int32,
) func(context.Context) error {
	return func(ctx context.Context) error {
		if err := s.queries.RefreshAnalyticsPartnershipByTradeMethod(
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

func (s *Service) makeCompanyIndicatorCountsRefresher(ctx context.Context) error {
	if err := s.queries.RefreshAnalyticsCompanyIndicatorCounts(ctx, analyticsPendingStatus); err != nil {
		return fmt.Errorf("refresh company indicator counts: %w", err)
	}

	return nil
}

func (s *Service) makeCompanyIndicatorYearlyCountsRefresher(ctx context.Context) error {
	if err := s.queries.RefreshAnalyticsCompanyIndicatorYearlyCounts(ctx, analyticsPendingStatus); err != nil {
		return fmt.Errorf("refresh company indicator yearly counts: %w", err)
	}

	return nil
}
