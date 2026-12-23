package buildanalytics

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/analytics"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/version"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
)

type builderStub struct {
	buildIDs []string
	params   analytics.StepParams
}

func (b *builderStub) RunBuild(_ context.Context, buildID string, params analytics.StepParams) error {
	b.buildIDs = append(b.buildIDs, buildID)
	b.params = params
	return nil
}

type configRepositoryStub struct {
	cfg    serviceconfig.BusinessConfig
	err    error
	keyed  map[string]string
	keyErr error
}

func (c configRepositoryStub) GetBusinessConfig(context.Context) (serviceconfig.BusinessConfig, error) {
	return c.cfg, c.err
}

func (c configRepositoryStub) GetByKey(_ context.Context, key string) (*serviceconfig.ServiceConfig, error) {
	if c.keyErr != nil {
		return nil, c.keyErr
	}
	value, set := c.keyed[key]
	if !set {
		return nil, serviceconfigsvc.ErrConfigNotFound
	}
	return &serviceconfig.ServiceConfig{Key: key, Value: value}, nil
}

func enabledConfig() *config.Config {
	cfg := &config.Config{}
	cfg.Cron.Jobs.BuildAnalytics.Enabled = true
	cfg.SuspiciousContracts.Score.Weights.LowCompetition = 25
	cfg.SuspiciousContracts.Score.Thresholds.High = 80
	return cfg
}

func TestLastCompleteMonthIsTakenInKazakhstan(t *testing.T) {
	t.Parallel()

	tests := []struct {
		occurrence time.Time
		year       int
		month      int
	}{
		{time.Date(2026, 10, 13, 18, 0, 0, 0, time.UTC), 2026, 9},
		// 20:00 UTC on 31 December is already 1 January in Almaty.
		{time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC), 2026, 12},
		{time.Date(2027, 1, 10, 18, 0, 0, 0, time.UTC), 2026, 12},
	}
	for _, test := range tests {
		year, month, err := lastCompleteMonth(test.occurrence)
		require.NoError(t, err)
		assert.Equal(t, [2]int{test.year, test.month}, [2]int{year, month}, test.occurrence)
	}
}

func TestScoreWeightsAreSharesOfTheConfiguredPercentages(t *testing.T) {
	t.Parallel()

	params, err := StepParams(StepInputs{
		Score:      enabledConfig().SuspiciousContracts.Score,
		Occurrence: time.Date(2026, 10, 13, 18, 0, 0, 0, time.UTC),
	})
	require.NoError(t, err)
	assert.InDelta(t, 0.25, params["suspicious_contracts"]["weight_low_competition"], 1e-12)
	assert.InDelta(t, 80, params["suspicious_contracts"]["threshold_high"], 0)
}

func TestRunBuildsTheOccurrenceWithConfiguredThresholds(t *testing.T) {
	t.Parallel()

	builder := &builderStub{}
	// 23:00 in Almaty: the build is named in UTC so the name does not depend
	// on where the process runs.
	scheduledAt := time.Date(2026, 10, 13, 23, 0, 0, 0, time.FixedZone("Asia/Almaty", 5*60*60))
	businessCfg := serviceconfig.BusinessConfig{IndicatorSumThreshold: 1_000_000, DumpingPercentageThreshold: 20}

	require.NoError(t, Run(t.Context(), enabledConfig(), builder, configRepositoryStub{cfg: businessCfg}, scheduledAt))
	// A retry of the same occurrence addresses the same build.
	require.NoError(t, Run(t.Context(), enabledConfig(), builder, configRepositoryStub{cfg: businessCfg}, scheduledAt))

	// The test binary carries no revision.
	assert.Equal(t, []string{"n20261013t180000_unknown", "n20261013t180000_unknown"}, builder.buildIDs)
	// October in Almaty: joint bidders run through the last complete month.
	assert.Equal(t, 2026.0, builder.params["joint_bidders"]["through_year"])
	assert.Equal(t, 9.0, builder.params["joint_bidders"]["through_month"])
	assert.Equal(t, map[string]float64{"sum_threshold": 1_000_000, "percentage_threshold": 20}, builder.params["super_dumping"])
}

// A deployment whose configuration names only the two older thresholds of the
// anomalous prices builds with the defaults of the other two.
func TestAnomalousPricesUseDefaultsForSettingsThatAreNotConfigured(t *testing.T) {
	t.Parallel()

	business, err := serviceconfig.NewBusinessConfigFromMap(serviceconfig.ConfigMap{
		serviceconfig.KeyAnomalousPriceMinPrice:            {Value: "50000"},
		serviceconfig.KeyAnomalousPricePercentageThreshold: {Value: "25"},
	})
	require.NoError(t, err)
	builder := &builderStub{}
	scheduledAt := time.Date(2026, 10, 13, 18, 0, 0, 0, time.UTC)
	require.NoError(t, Run(t.Context(), enabledConfig(), builder, configRepositoryStub{cfg: business}, scheduledAt))
	assert.Equal(t, map[string]float64{
		"min_price": 50_000, "percentage_threshold": 25, "min_group_size": 30, "fence_multiplier": 1.5,
	}, builder.params["anomalous_prices"])
}

func TestKeyedSettingsUseTheirDefaultUntilSet(t *testing.T) {
	t.Parallel()

	builder := &builderStub{}
	// 23:00 on 13 October in Almaty: payments count up to the end of that day.
	scheduledAt := time.Date(2026, 10, 13, 18, 0, 0, 0, time.UTC)
	repository := configRepositoryStub{keyed: map[string]string{
		serviceconfig.KeyUnitQuantityAnomalyZscoreThreshold: " 4.5 ",
	}}

	require.NoError(t, Run(t.Context(), enabledConfig(), builder, repository, scheduledAt))

	assert.InDelta(t, 4.5, builder.params["unit_quantity_anomalies"]["zscore_threshold"], 0)
	assert.InDelta(t, serviceconfig.DefaultUnitQuantityAnomalyMinGroupSize,
		builder.params["unit_quantity_anomalies"]["min_group_size"], 0)
	assert.InDelta(t, serviceconfig.DefaultSeasonalYearEndDecemberShareThreshold,
		builder.params["seasonal_year_end_spike"]["december_share_threshold"], 0)
	wantAsOf := time.Date(2026, 10, 13, 19, 0, 0, 0, time.UTC) // midnight in Almaty
	assert.InDelta(t, float64(wantAsOf.Unix()), builder.params["seasonal_year_end_spike"]["as_of_exclusive"], 0)
}

func TestRunDoesNotBuildWithAnUnreadableSetting(t *testing.T) {
	t.Parallel()

	for name, repository := range map[string]configRepositoryStub{
		"not a number": {keyed: map[string]string{serviceconfig.KeyDuplicatePlanCostsMinDuplicateCount: "two"}},
		"read failure": {keyErr: errors.New("database unavailable")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			builder := &builderStub{}
			require.Error(t, Run(t.Context(), enabledConfig(), builder, repository, time.Now()))
			assert.Empty(t, builder.buildIDs)
		})
	}
}

func TestRunDoesNotBuildWithoutBusinessConfig(t *testing.T) {
	t.Parallel()

	builder := &builderStub{}
	configErr := errors.New("database unavailable")

	err := Run(t.Context(), enabledConfig(), builder, configRepositoryStub{err: configErr}, time.Now())
	require.ErrorIs(t, err, configErr)
	assert.Empty(t, builder.buildIDs)
}

func TestRunRefusesWhenDisabled(t *testing.T) {
	t.Parallel()

	builder := &builderStub{}
	err := Run(t.Context(), &config.Config{}, builder, configRepositoryStub{}, time.Now())
	require.ErrorContains(t, err, "disabled")
	assert.Empty(t, builder.buildIDs)
}

func TestPaymentsAsOfIsTheNextAlmatyMidnight(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		now  time.Time
		want time.Time
	}{
		// 23:59:59 in Almaty on 31 December: the boundary is 1 January.
		{time.Date(2025, time.December, 31, 18, 59, 59, 0, time.UTC), time.Date(2025, time.December, 31, 19, 0, 0, 0, time.UTC)},
		// Midnight in Almaty already belongs to 1 January.
		{time.Date(2025, time.December, 31, 19, 0, 0, 0, time.UTC), time.Date(2026, time.January, 1, 19, 0, 0, 0, time.UTC)},
	} {
		got, err := paymentsAsOf(tt.now)
		if err != nil {
			t.Fatal(err)
		}
		if !got.Equal(tt.want) || got.Location().String() != "Asia/Almaty" {
			t.Errorf("paymentsAsOf(%s) = %s, want %s in Asia/Almaty", tt.now, got, tt.want)
		}
	}
}

// A build that a deploy interrupted holds steps of the release before it, so
// the next attempt must not find and continue it.
//
//nolint:paralleltest // It changes the revision of the test binary.
func TestABuildIsNotContinuedByAnotherRevision(t *testing.T) {
	revision := version.Commit
	t.Cleanup(func() { version.Commit = revision })
	scheduledAt := time.Date(2026, 10, 13, 18, 0, 0, 0, time.UTC)

	version.Commit = "1111111aaaaaaaa"
	before := BuildID(scheduledAt)
	version.Commit = "2222222bbbbbbbb"
	assert.Equal(t, "n20261013t180000_1111111", before)
	assert.Equal(t, "n20261013t180000_2222222", BuildID(scheduledAt))
}
