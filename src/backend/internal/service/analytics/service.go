package analytics

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/jackc/pgx/v5"
)

const defaultAnalyticsMaxParticipants = int64(10)

// Service updates analytics materialized aggregates from base tables.
type Service struct {
	queries *db.Queries
	txSrc   interface {
		Begin(context.Context) (pgx.Tx, error)
	}
}

// NewService creates a new analytics service.
func NewService(
	queries *db.Queries,
	txSrc interface {
		Begin(context.Context) (pgx.Tx, error)
	},
) *Service {
	return &Service{
		queries: queries,
		txSrc:   txSrc,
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

	minYear := int32(contractmodel.MinFinYear)
	maxYear := int32(time.Now().UTC().Year())

	refresher := &Service{queries: s.queries}
	if s.txSrc != nil {
		tx, err := s.txSrc.Begin(ctx)
		if err != nil {
			return fmt.Errorf("begin analytics refresh: %w", err)
		}
		refresher = &Service{queries: s.queries.WithTx(tx)}
		committed := false

		defer func() {
			if !committed {
				_ = tx.Rollback(ctx)
			}
		}()

		if err = refresher.refreshAll(ctx, minYear, maxYear, cfg); err != nil {
			return err
		}
		if err = refresher.invalidateResponseCache(ctx); err != nil {
			return err
		}

		if err = tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit analytics refresh: %w", err)
		}
		committed = true

		return nil
	}

	if err := refresher.refreshAll(ctx, minYear, maxYear, cfg); err != nil {
		return err
	}
	return refresher.invalidateResponseCache(ctx)
}

func (s *Service) invalidateResponseCache(ctx context.Context) error {
	if err := s.queries.DeleteIndicatorResponseCacheByIndicators(
		ctx,
		[]string{"analytics", "home", "visualization"},
	); err != nil {
		return fmt.Errorf("invalidate analytics response cache: %w", err)
	}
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
		fn   func(context.Context) error
	}{
		{"market_stats", s.makeMarketStatsRefresher(minYear, maxYear, cfg)},
		{"regional_trends", s.makeRegionalTrendsRefresher(minYear, maxYear, cfg)},
		{"tender_competition", s.makeTenderCompetitionRefresher(minYear, maxYear)},
		{"participant_distribution", s.makeParticipantDistributionRefresher},
		{"indicators_by_year", s.makeIndicatorsByYearRefresher(minYear, maxYear)},
		{"indicators_by_region", s.makeIndicatorsByRegionRefresher(minYear, maxYear)},
		{"partnership_by_trade_method", s.makePartnershipByTradeMethodRefresher(minYear, maxYear)},
		{"company_indicator_counts", s.makeCompanyIndicatorCountsRefresher},
		{"company_indicator_yearly_counts", s.makeCompanyIndicatorYearlyCountsRefresher},
	}

	var result error
	for _, refresher := range refreshers {
		if err := refresher.fn(ctx); err != nil {
			result = errors.Join(result, fmt.Errorf("refresh %s: %w", refresher.name, err))
		}
	}

	return result
}

func (s *Service) makeMarketStatsRefresher(
	minYear int32,
	maxYear int32,
	config serviceconfig.BusinessConfig,
) func(context.Context) error {
	return func(ctx context.Context) error {
		if err := s.queries.TruncateAnalyticsMarketStats(ctx); err != nil {
			return fmt.Errorf("truncate market stats: %w", err)
		}

		if err := s.queries.RefreshAnalyticsMarketStats(
			ctx,
			db.RefreshAnalyticsMarketStatsParams{
				MinYear:                minYear,
				MaxYear:                maxYear,
				IndicatorSumThreshold:  config.IndicatorSumThreshold,
				AnomalousPriceMinPrice: config.AnomalousPriceMinPrice,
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
		if err := s.queries.TruncateAnalyticsRegionalTrends(ctx); err != nil {
			return fmt.Errorf("truncate regional trends: %w", err)
		}

		if err := s.queries.RefreshAnalyticsRegionalTrends(
			ctx,
			db.RefreshAnalyticsRegionalTrendsParams{
				MinYear:                minYear,
				MaxYear:                maxYear,
				IndicatorSumThreshold:  config.IndicatorSumThreshold,
				AnomalousPriceMinPrice: config.AnomalousPriceMinPrice,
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
		if err := s.queries.TruncateAnalyticsTenderCompetition(ctx); err != nil {
			return fmt.Errorf("truncate tender competition: %w", err)
		}

		if err := s.queries.RefreshAnalyticsTenderCompetition(
			ctx,
			db.RefreshAnalyticsTenderCompetitionParams{
				MinYear: minYear,
				MaxYear: maxYear,
			},
		); err != nil {
			return fmt.Errorf("refresh tender competition: %w", err)
		}

		return nil
	}
}

func (s *Service) makeParticipantDistributionRefresher(ctx context.Context) error {
	if err := s.queries.TruncateAnalyticsParticipantDistribution(ctx); err != nil {
		return fmt.Errorf("truncate participant distribution: %w", err)
	}

	if defaultAnalyticsMaxParticipants <= 0 {
		return fmt.Errorf("refresh participant distribution: invalid max participants")
	}

	if err := s.queries.RefreshAnalyticsParticipantDistribution(
		ctx,
		defaultAnalyticsMaxParticipants,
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
		if err := s.queries.TruncateAnalyticsIndicatorsByYear(ctx); err != nil {
			return fmt.Errorf("truncate indicators by year: %w", err)
		}

		if err := s.queries.RefreshAnalyticsIndicatorsByYear(
			ctx,
			db.RefreshAnalyticsIndicatorsByYearParams{
				MinYear: minYear,
				MaxYear: maxYear,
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
		if err := s.queries.TruncateAnalyticsIndicatorsByRegion(ctx); err != nil {
			return fmt.Errorf("truncate indicators by region: %w", err)
		}

		if err := s.queries.RefreshAnalyticsIndicatorsByRegion(
			ctx,
			db.RefreshAnalyticsIndicatorsByRegionParams{
				MinYear: minYear,
				MaxYear: maxYear,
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
		if err := s.queries.TruncateAnalyticsPartnershipByTradeMethod(ctx); err != nil {
			return fmt.Errorf("truncate partnership by trade method: %w", err)
		}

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
	if err := s.queries.TruncateAnalyticsCompanyIndicatorCounts(ctx); err != nil {
		return fmt.Errorf("truncate company indicator counts: %w", err)
	}

	if err := s.queries.RefreshAnalyticsCompanyIndicatorCounts(ctx); err != nil {
		return fmt.Errorf("refresh company indicator counts: %w", err)
	}

	return nil
}

func (s *Service) makeCompanyIndicatorYearlyCountsRefresher(ctx context.Context) error {
	if err := s.queries.TruncateAnalyticsCompanyIndicatorYearlyCounts(ctx); err != nil {
		return fmt.Errorf("truncate company indicator yearly counts: %w", err)
	}

	if err := s.queries.RefreshAnalyticsCompanyIndicatorYearlyCounts(ctx); err != nil {
		return fmt.Errorf("refresh company indicator yearly counts: %w", err)
	}

	return nil
}
