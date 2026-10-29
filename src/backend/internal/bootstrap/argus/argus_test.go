package argus

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	superdumpingservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
)

func configWith(url, modules string) *config.Config {
	cfg := &config.Config{}
	cfg.Argus.Url = url
	cfg.Argus.AuthToken = "token"
	cfg.Argus.ReadModules = modules
	return cfg
}

type postgresSuperDumping struct {
	superdumpingservice.Repository
	processed [][2]float64
}

func (p *postgresSuperDumping) Process(_ context.Context, percentageThreshold, sumThreshold float64) error {
	p.processed = append(p.processed, [2]float64{percentageThreshold, sumThreshold})
	return nil
}

func TestConnect(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		cfg        *config.Config
		wantClient bool
		wantErr    string
	}{
		{name: "not configured", cfg: configWith("", "")},
		{name: "configured", cfg: configWith("http://argus:7100", ""), wantClient: true},
		{name: "configured with reads", cfg: configWith("http://argus:7100", " super_dumping ,"), wantClient: true},
		{name: "company modules", cfg: configWith("http://argus:7100", "company_appearances,company_indicator_counts,company_risk"), wantClient: true},
		{name: "reads without argus", cfg: configWith("", "super_dumping"), wantErr: "ARGUS_URL is empty"},
		{name: "unknown module", cfg: configWith("http://argus:7100", "super_dumpling"), wantErr: `unknown module "super_dumpling"`},
		{name: "invalid url", cfg: configWith("argus:7100", ""), wantErr: "invalid URL"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			client, err := Connect(test.cfg)
			if test.wantErr != "" {
				require.ErrorContains(t, err, test.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.wantClient, client != nil)
		})
	}
}

func TestSuperDumpingRepositoryRouting(t *testing.T) {
	t.Parallel()

	t.Run("postgres unless the module is routed", func(t *testing.T) {
		t.Parallel()
		postgres := &postgresSuperDumping{}

		notConfigured := configWith("", "")
		client, err := Connect(notConfigured)
		require.NoError(t, err)
		assert.Same(t, postgres, SuperDumpingRepository(notConfigured, client, postgres))

		mirrorOnly := configWith("http://argus:7100", "")
		client, err = Connect(mirrorOnly)
		require.NoError(t, err)
		assert.Same(t, postgres, SuperDumpingRepository(mirrorOnly, client, postgres))
	})

	t.Run("argus reads and postgres keeps computing when routed", func(t *testing.T) {
		t.Parallel()
		postgres := &postgresSuperDumping{}
		routed := configWith("http://argus:7100", "super_dumping")
		client, err := Connect(routed)
		require.NoError(t, err)

		repository := SuperDumpingRepository(routed, client, postgres)
		assert.IsType(t, superDumpingRouted{}, repository)
		require.NoError(t, repository.Process(t.Context(), 20, 1_000_000))
		assert.Equal(t, [][2]float64{{20, 1_000_000}}, postgres.processed)
	})
}

type postgresRiskIndicators struct {
	RiskIndicatorsRepository
	years []string
}

func (p *postgresRiskIndicators) ListYears(_ context.Context, indicator string) ([]int32, error) {
	p.years = append(p.years, indicator)
	return []int32{2020}, nil
}

func TestRiskIndicatorsAreRoutedOneByOne(t *testing.T) {
	t.Parallel()

	postgres := &postgresRiskIndicators{}
	none := configWith("http://argus:7100", "super_dumping")
	client, err := Connect(none)
	require.NoError(t, err)
	assert.Same(t, postgres, RiskIndicatorsRepositoryFor(none, client, postgres),
		"with none of the nine routed the PostgreSQL repository is used as is")

	one := configWith("http://argus:7100", "repeated_need")
	client, err = Connect(one)
	require.NoError(t, err)
	repository := RiskIndicatorsRepositoryFor(one, client, postgres)
	require.IsType(t, riskIndicatorsRouted{}, repository)

	// An indicator that is not routed still reads PostgreSQL.
	years, err := repository.ListYears(t.Context(), "payment_without_act")
	require.NoError(t, err)
	assert.Equal(t, []int32{2020}, years)
	assert.Equal(t, []string{"payment_without_act"}, postgres.years)
}
