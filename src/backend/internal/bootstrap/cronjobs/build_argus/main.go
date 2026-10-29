// Package buildargus runs the nightly Argus build: it freezes the facts Argus
// has ingested, computes every indicator Argus owns, and publishes the result.
package buildargus

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	argusadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/argus"
	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/repository/analytics"
	seasonalyearendspike "github.com/QaraLabs/adalqarau/src/backend/internal/service/seasonal_year_end_spike"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
)

// ConfigRepository provides the business thresholds the build is computed with.
type ConfigRepository interface {
	GetBusinessConfig(context.Context) (serviceconfig.BusinessConfig, error)
	// GetByKey returns one setting; serviceconfigsvc.ErrConfigNotFound means
	// it has never been set.
	GetByKey(context.Context, string) (*serviceconfig.ServiceConfig, error)
}

// keyedDefaults are the settings read by key rather than through
// BusinessConfig, with the value each has until someone sets it. They are the
// same keys and defaults the PostgreSQL jobs of these indicators use.
var keyedDefaults = map[string]float64{
	serviceconfig.KeySeasonalYearEndMinTotalSum:            serviceconfig.DefaultSeasonalYearEndMinTotalSum,
	serviceconfig.KeySeasonalYearEndMinPaymentCount:        serviceconfig.DefaultSeasonalYearEndMinPaymentCount,
	serviceconfig.KeySeasonalYearEndDecemberShareThreshold: serviceconfig.DefaultSeasonalYearEndDecemberShareThreshold,
	serviceconfig.KeyDuplicatePlanCostsMinDuplicateCount:   serviceconfig.DefaultDuplicatePlanCostsMinDuplicateCount,
	serviceconfig.KeyUnitQuantityAnomalyMinGroupSize:       serviceconfig.DefaultUnitQuantityAnomalyMinGroupSize,
	serviceconfig.KeyUnitQuantityAnomalyZscoreThreshold:    serviceconfig.DefaultUnitQuantityAnomalyZscoreThreshold,
}

// loadKeyed reads every keyed setting. A setting that was never set takes its
// default; one that cannot be read or parsed fails the build.
func loadKeyed(ctx context.Context, configRepo ConfigRepository) (map[string]float64, error) {
	values := make(map[string]float64, len(keyedDefaults))
	for key, fallback := range keyedDefaults {
		setting, err := configRepo.GetByKey(ctx, key)
		if errors.Is(err, serviceconfigsvc.ErrConfigNotFound) {
			values[key] = fallback
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("load setting %s: %w", key, err)
		}
		value, err := strconv.ParseFloat(strings.TrimSpace(setting.Value), 64)
		if err != nil {
			return nil, fmt.Errorf("setting %s is not a number: %q", key, setting.Value)
		}
		values[key] = value
	}
	return values, nil
}

// Builder is the part of the Argus client the job needs.
type Builder interface {
	RunBuild(ctx context.Context, buildID string, params argusadapter.StepParams) error
}

// Run computes and publishes the build of one scheduled occurrence. Retries
// of the same occurrence reuse the build, so a retry after a failed step
// continues instead of starting over, and a retry after a successful publish
// does nothing.
func Run(
	ctx context.Context,
	cfg *config.Config,
	builder Builder,
	configRepo ConfigRepository,
	scheduledAt time.Time,
) error {
	const op = "build_argus.Run"

	if !cfg.Cron.Jobs.BuildArgus.Enabled {
		return fmt.Errorf("%s: cron job disabled: argus build", op)
	}
	businessCfg, err := configRepo.GetBusinessConfig(ctx)
	if err != nil {
		// Unlike the PostgreSQL jobs, do not fall back to defaults: a build is
		// published as a whole, and publishing one computed with thresholds
		// nobody configured would replace a correct build with a wrong one.
		return fmt.Errorf("%s: load business config: %w", op, err)
	}

	keyed, err := loadKeyed(ctx, configRepo)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	inputs := StepInputs{
		Business:   businessCfg,
		Keyed:      keyed,
		Score:      cfg.SuspiciousContracts.Score,
		Occurrence: scheduledAt,
	}
	params, err := StepParams(inputs)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	err = builder.RunBuild(ctx, BuildID(scheduledAt), params)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// StepInputs is everything the parameters of a build are derived from.
type StepInputs struct {
	Business serviceconfig.BusinessConfig
	// Keyed holds the settings of keyedDefaults.
	Keyed map[string]float64
	// Score is the priority score's weights and thresholds from config.yaml.
	Score config.ConfigSuspiciousContractsScore
	// Occurrence is the scheduled time of the nightly run. Every parameter
	// that depends on "now" is derived from it, so all attempts of one
	// build use the same values.
	Occurrence time.Time
}

// StepParams maps the configuration to the parameters of each Argus build
// step. A step Argus has that is missing here fails the build, so a new step
// needs its line here before it can run.
func StepParams(in StepInputs) (argusadapter.StepParams, error) {
	cfg, keyed := in.Business, in.Keyed
	paymentsBefore, err := paymentsAsOf(in.Occurrence)
	if err != nil {
		return nil, err
	}
	throughYear, throughMonth, err := lastCompleteMonth(in.Occurrence)
	if err != nil {
		return nil, err
	}
	year, err := almatyYear(in.Occurrence)
	if err != nil {
		return nil, err
	}
	// The projections cover every financial year from the first one the
	// product loads through the year of the run.
	minYear, maxYear := float64(contractmodel.MinFinYear), float64(year)
	weights := in.Score.Weights
	return argusadapter.StepParams{
		"market_stats": {
			"indicator_sum_threshold":   cfg.IndicatorSumThreshold,
			"anomalous_price_min_price": cfg.AnomalousPriceMinPrice,
			"min_year":                  minYear,
			"max_year":                  maxYear,
		},
		"tender_competition": {
			"max_participants": float64(analytics.DefaultMaxParticipants),
			"min_year":         minYear,
			"max_year":         maxYear,
		},
		"partnership_by_trade_method": {
			"min_year": minYear,
			"max_year": maxYear,
		},
		"indicator_counts": {
			"min_year": minYear,
			"max_year": maxYear,
		},
		// Per-company counts cover every year the indicators report.
		"company_indicator_counts": {},
		"company_search":           {},
		// The current scores are the newest point of the risk trend, dated
		// at the occurrence so that every attempt computes the same months.
		"company_risk": {"as_of": float64(in.Occurrence.Unix())},
		"joint_bidders": {
			// PostgreSQL uses the default, not the configured value; kept so
			// both compute the same pairs while they run side by side.
			"frequent_cobidders_threshold": serviceconfig.DefaultFrequentCobiddersThreshold,
			"through_year":                 float64(throughYear),
			"through_month":                float64(throughMonth),
		},
		"suspicious_contracts": {
			// Weights are percentages in config.yaml and shares in the score.
			// PostgreSQL copies them into indicator_weights once and never
			// again, so a later change in config.yaml had no effect there.
			"weight_low_competition":            float64(weights.LowCompetition) / 100,
			"weight_fragmentation_risk":         float64(weights.FragmentationRisk) / 100,
			"weight_link_concentration":         float64(weights.LinkConcentration) / 100,
			"weight_dumping_early_sum_increase": float64(weights.DumpingEarlySumIncrease) / 100,
			"threshold_high":                    float64(in.Score.Thresholds.High),
			"threshold_medium":                  float64(in.Score.Thresholds.Medium),
		},
		"seasonal_year_end_spike": {
			"min_total_sum":            keyed[serviceconfig.KeySeasonalYearEndMinTotalSum],
			"min_payment_count":        keyed[serviceconfig.KeySeasonalYearEndMinPaymentCount],
			"december_share_threshold": keyed[serviceconfig.KeySeasonalYearEndDecemberShareThreshold],
			// Step parameters are numbers, so the instant travels as Unix seconds.
			"as_of_exclusive": float64(paymentsBefore.Unix()),
		},
		"duplicate_plan_costs": {
			"min_duplicate_count": keyed[serviceconfig.KeyDuplicatePlanCostsMinDuplicateCount],
		},
		"unit_quantity_anomalies": {
			"min_group_size":   keyed[serviceconfig.KeyUnitQuantityAnomalyMinGroupSize],
			"zscore_threshold": keyed[serviceconfig.KeyUnitQuantityAnomalyZscoreThreshold],
		},
		"super_dumping": {
			"sum_threshold":        cfg.IndicatorSumThreshold,
			"percentage_threshold": cfg.DumpingPercentageThreshold,
		},
		"minimal_dumping": {
			"sum_threshold":        cfg.IndicatorSumThreshold,
			"percentage_threshold": cfg.MinimalDumpingPercentageThreshold,
		},
		"contract_sum_increase": {
			"sum_threshold":        cfg.IndicatorSumThreshold,
			"percentage_threshold": cfg.ContractDiffPercentageThreshold,
		},
		"partnership_intensity": {
			"threshold": cfg.CustomerSupplierPairsThreshold,
			"min_count": float64(cfg.CustomerSupplierPairsMinCount),
		},
		// The roadmap indicators take their thresholds from constants of the
		// indicator model, not from the business configuration.
		"payment_without_act": {
			"min_cell_contracts":     indicator.PaymentWithoutActMinCellContracts,
			"act_coverage_threshold": indicator.PaymentWithoutActCoverageThreshold,
			"minimum_contract_sum":   indicator.PaymentWithoutActMinimumContractSum,
			"early_payment_days":     indicator.PaymentWithoutActEarlyPaymentDays,
			"paid_share_threshold":   indicator.PaymentWithoutActPaidShareThreshold,
		},
		"anomalous_prepayment": {
			"min_group_size":           indicator.AnomalousPrepaymentMinGroupSize,
			"minimum_prepayment":       indicator.AnomalousPrepaymentMinimumPercentage,
			"early_payment_days":       indicator.AnomalousPrepaymentEarlyPaymentDays,
			"minimum_robust_deviation": indicator.AnomalousPrepaymentMinimumRobustScore,
		},
		"contract_fragmentation": {
			"min_sum":     cfg.ContractFragmentationMinSum,
			"max_sum":     cfg.ContractFragmentationMaxSum,
			"month_range": float64(contractFragmentationMonthRange(cfg)),
		},
		"multi_supplier_fragmentation": {
			"contract_fragmentation_min_sum": cfg.ContractFragmentationMinSum,
			"contract_fragmentation_max_sum": cfg.ContractFragmentationMaxSum,
		},
		"anomalous_prices": {
			"min_price":            cfg.AnomalousPriceMinPrice,
			"percentage_threshold": cfg.AnomalousPricePercentageThreshold,
		},
		"accelerated_payments": {
			"sum_threshold": cfg.IndicatorSumThreshold,
			"payment_days":  float64(cfg.ProblematicContractsPaymentDays),
		},
	}, nil
}

// contractFragmentationMonthRange keeps the fallback the PostgreSQL service
// applies: a missing or non-positive range means the default of three months.
func contractFragmentationMonthRange(cfg serviceconfig.BusinessConfig) int {
	if cfg.ContractFragmentationMonthRange <= 0 {
		return serviceconfig.DefaultContractFragmentationMonthRange
	}
	return int(cfg.ContractFragmentationMonthRange)
}

// lastCompleteMonth returns the calendar month before the occurrence's month
// in Kazakhstan: the last month whose tenders are complete, which bounds the
// joint-bidders periods and their collusion window.
func lastCompleteMonth(occurrence time.Time) (year, month int, err error) {
	zone, err := time.LoadLocation("Asia/Almaty")
	if err != nil {
		return 0, 0, fmt.Errorf("load Asia/Almaty: %w", err)
	}
	local := occurrence.In(zone)
	previous := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, zone).AddDate(0, -1, 0)
	return previous.Year(), int(previous.Month()), nil
}

// almatyYear returns the calendar year of the occurrence in Kazakhstan.
// PostgreSQL takes the UTC year, which differs only in the first hours of
// January 1.
func almatyYear(occurrence time.Time) (int, error) {
	zone, err := time.LoadLocation("Asia/Almaty")
	if err != nil {
		return 0, fmt.Errorf("load Asia/Almaty: %w", err)
	}
	return occurrence.In(zone).Year(), nil
}

// paymentsAsOf returns the end of the occurrence's calendar day in Kazakhstan,
// the same boundary the PostgreSQL job takes from the current time. Deriving
// it from the occurrence makes every attempt of a build use one boundary.
func paymentsAsOf(scheduledAt time.Time) (time.Time, error) {
	_, asOfExclusive, err := seasonalyearendspike.PaymentWindow(scheduledAt)
	if err != nil {
		return time.Time{}, fmt.Errorf("payment window: %w", err)
	}
	return asOfExclusive, nil
}

// BuildID names the build of an occurrence, for example "n20261013t180000".
// The identifier is derived from the occurrence so that every attempt of it
// addresses the same build.
func BuildID(scheduledAt time.Time) string {
	return "n" + scheduledAt.UTC().Format("20060102t150405")
}
