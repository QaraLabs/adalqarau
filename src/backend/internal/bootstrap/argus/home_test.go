package argus

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	homerepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/home"
)

// postgresHome records which PostgreSQL reads the home repository made.
type postgresHome struct {
	homerepo.Queries
	calls []string
}

func (p *postgresHome) ListHomeMarketStats(context.Context, db.ListHomeMarketStatsParams) ([]db.ListHomeMarketStatsRow, error) {
	p.calls = append(p.calls, "market_stats")
	return nil, nil
}

func (p *postgresHome) ListHomeHighRiskCobidderQuadruples(
	context.Context,
	db.ListHomeHighRiskCobidderQuadruplesParams,
) ([]db.ListHomeHighRiskCobidderQuadruplesRow, error) {
	p.calls = append(p.calls, "quadruples")
	return nil, nil
}

func (p *postgresHome) ListHomeRegionalIndicatorCounts(
	context.Context,
	db.ListHomeRegionalIndicatorCountsParams,
) ([]db.ListHomeRegionalIndicatorCountsRow, error) {
	p.calls = append(p.calls, "regional_counts")
	return nil, nil
}

func (p *postgresHome) ListHomeRegionalTrends(context.Context, db.ListHomeRegionalTrendsParams) ([]db.ListHomeRegionalTrendsRow, error) {
	p.calls = append(p.calls, "regional_trends")
	return nil, nil
}

func TestHomeRepositoryRouting(t *testing.T) {
	t.Parallel()

	t.Run("postgres when no home module is routed", func(t *testing.T) {
		t.Parallel()
		postgres := homerepo.NewRepository(&postgresHome{})
		cfg := configWith("http://argus:7100", "super_dumping")
		client, err := Connect(cfg)
		require.NoError(t, err)
		assert.Same(t, postgres, HomeRepository(cfg, client, postgres))
	})

	// Each read below stays in PostgreSQL; none of them reaches Argus, which
	// is not running.
	queries := &postgresHome{}
	cfg := configWith("http://argus:7100", "tender_competition,joint_bidders,indicator_counts")
	client, err := Connect(cfg)
	require.NoError(t, err)
	repository := HomeRepository(cfg, client, homerepo.NewRepository(queries))
	require.IsType(t, homeRouted{}, repository)

	_, err = repository.GetMarketStatsByYear(t.Context(), 2016, 2026)
	require.NoError(t, err)
	_, err = repository.GetHighRiskCobiddersByYear(t.Context(), 2016, 2026, 70, 4)
	require.NoError(t, err)
	_, err = repository.GetIndicatorsByYearAndRegion(t.Context(), 1, 2016, 2026)
	require.NoError(t, err)
	regions, err := repository.GetIndicatorsByRegion(t.Context(), nil)
	require.NoError(t, err)
	assert.Nil(t, regions)

	assert.Equal(t, []string{"market_stats", "quadruples", "regional_counts", "regional_trends"}, queries.calls,
		"an unrouted module, groups of four, and the regional reads without market_stats stay in PostgreSQL")
}
