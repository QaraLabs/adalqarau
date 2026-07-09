package serviceconfig

import (
	"strconv"
	"time"
)

// Config keys.
const (
	KeyContractDiffPercentageThreshold   = "contract_diff_percentage_threshold"
	KeyDumpingPercentageThreshold        = "dumping_percentage_threshold"
	KeyMinimalDumpingPercentageThreshold = "minimal_dumping_percentage_threshold"
	KeyFrequentCobiddersThreshold        = "frequent_cobidders_threshold"
	KeyFetchContractsBatchSize           = "fetch_contracts_batch_size"
	KeySaveContractsBatchSize            = "save_contracts_batch_size"
	KeyContractSyncPipelineEnabled       = "contract_sync_pipeline_enabled"
	KeyContractSyncChunkDays             = "contract_sync_chunk_days"
	KeyContractSyncWorkerCount           = "contract_sync_worker_count"
	KeyContractSyncTenderWorkerCount     = "contract_sync_tender_worker_count"

	// Customer-supplier pairs config.
	KeyCustomerSupplierPairsThreshold = "customer_supplier_pairs_threshold"
	KeyCustomerSupplierPairsMinCount  = "customer_supplier_pairs_min_count"

	// Problematic contracts config.
	KeyProblematicContractsPaymentDays = "problematic_contracts_payment_days"

	// Anomalous prices config.
	KeyAnomalousPricePercentageThreshold = "anomalous_price_percentage_threshold"
	KeyAnomalousPriceMinPrice            = "anomalous_price_min_price"

	// Indicator sum threshold (for contract_diff, dumping, problematic).
	KeyIndicatorSumThreshold = "indicator_sum_threshold"

	// Contract fragmentation config.
	KeyContractFragmentationMinSum     = "contract_fragmentation_min_sum"
	KeyContractFragmentationMaxSum     = "contract_fragmentation_max_sum"
	KeyContractFragmentationMonthRange = "contract_fragmentation_month_range"

	// Parallel workers config.
	KeyParallelWorkersEnabled = "parallel_workers_enabled"

	KeySeasonalYearEndMinTotalSum             = "seasonal_year_end_min_total_sum"
	KeySeasonalYearEndDecemberShareThreshold  = "seasonal_year_end_december_share_threshold"
	KeySeasonalYearEndMinPaymentCount         = "seasonal_year_end_min_payment_count"
	KeyDuplicatePlanCostsMinDuplicateCount    = "duplicate_plan_costs_min_duplicate_count"
	KeyUnitQuantityAnomalyMinGroupSize        = "unit_quantity_anomaly_min_group_size"
	KeyUnitQuantityAnomalyZscoreThreshold     = "unit_quantity_anomaly_zscore_threshold"
	KeyPrePaymentSumMultiplierGrowthThreshold = "pre_payment_sum_multiplier_growth_threshold"
	KeyPrePaymentSumMultiplierPaymentDays     = "pre_payment_sum_multiplier_payment_days"
)

// Default configuration values.
const (
	DefaultContractDiffPercentageThreshold   = 15.0
	DefaultDumpingPercentageThreshold        = 30.0
	DefaultMinimalDumpingPercentageThreshold = 5.0
	DefaultFrequentCobiddersThreshold        = 70.0
	DefaultFetchContractsBatchSize           = 30
	DefaultSaveContractsBatchSize            = 30
	DefaultContractSyncPipelineEnabled       = false
	DefaultContractSyncChunkDays             = 1
	DefaultContractSyncWorkerCount           = 2
	DefaultContractSyncTenderWorkerCount     = 4

	// Customer-supplier pairs defaults.
	DefaultCustomerSupplierPairsThreshold = 0.7
	DefaultCustomerSupplierPairsMinCount  = 5

	// Problematic contracts defaults.
	DefaultProblematicContractsPaymentDays = 5

	// Anomalous prices defaults.
	DefaultAnomalousPricePercentageThreshold = 15.0
	DefaultAnomalousPriceMinPrice            = 100_000.0

	// Indicator sum threshold (for contract_diff, dumping, problematic).
	DefaultIndicatorSumThreshold = 10_000_000.0

	// Contract fragmentation defaults.
	DefaultContractFragmentationMinSum     = 0.0
	DefaultContractFragmentationMaxSum     = 3_000_000.0
	DefaultContractFragmentationMonthRange = 3

	// Parallel workers defaults.
	DefaultParallelWorkersEnabled = false

	DefaultSeasonalYearEndMinTotalSum             = 10_000_000.0
	DefaultSeasonalYearEndDecemberShareThreshold  = 0.4
	DefaultSeasonalYearEndMinPaymentCount         = 3
	DefaultDuplicatePlanCostsMinDuplicateCount    = 2
	DefaultUnitQuantityAnomalyMinGroupSize        = 30
	DefaultUnitQuantityAnomalyZscoreThreshold     = 3.0
	DefaultPrePaymentSumMultiplierGrowthThreshold = 0.5
	DefaultPrePaymentSumMultiplierPaymentDays     = 15
)

// Value types.
const (
	TypeString = "string"
	TypeInt    = "int"
	TypeFloat  = "float"
	TypeBool   = "bool"
)

// ServiceConfig represents a single configuration entry.
type ServiceConfig struct {
	Key         string    `db:"key"`
	Value       string    `db:"value"`
	ValueType   string    `db:"value_type"`
	Description string    `db:"description"`
	UpdatedAt   time.Time `db:"updated_at"`
}

// AsInt returns the value as int64.
func (c *ServiceConfig) AsInt() int64 {
	v, _ := strconv.ParseInt(c.Value, 10, 64)
	return v
}

// AsFloat returns the value as float64.
func (c *ServiceConfig) AsFloat() float64 {
	v, _ := strconv.ParseFloat(c.Value, 64)
	return v
}

// AsBool returns the value as bool.
func (c *ServiceConfig) AsBool() bool {
	v, _ := strconv.ParseBool(c.Value)
	return v
}

// AsString returns the value as string.
func (c *ServiceConfig) AsString() string {
	return c.Value
}

// ConfigMap provides typed access to configuration values.
type ConfigMap map[string]*ServiceConfig

// GetFloat returns a float value with a default fallback.
func (m ConfigMap) GetFloat(key string, defaultVal float64) float64 {
	if cfg, ok := m[key]; ok {
		return cfg.AsFloat()
	}
	return defaultVal
}

// GetInt returns an int value with a default fallback.
func (m ConfigMap) GetInt(key string, defaultVal int) int {
	if cfg, ok := m[key]; ok {
		return int(cfg.AsInt())
	}
	return defaultVal
}

// GetString returns a string value with a default fallback.
func (m ConfigMap) GetString(key, defaultVal string) string {
	if cfg, ok := m[key]; ok {
		return cfg.AsString()
	}
	return defaultVal
}

// GetBool returns a bool value with a default fallback.
func (m ConfigMap) GetBool(key string, defaultVal bool) bool {
	if cfg, ok := m[key]; ok {
		return cfg.AsBool()
	}
	return defaultVal
}

// BusinessConfig provides strongly-typed access to business configuration.
type BusinessConfig struct {
	ContractDiffPercentageThreshold   float64
	DumpingPercentageThreshold        float64
	MinimalDumpingPercentageThreshold float64
	FrequentCobiddersThreshold        float64
	FetchContractsBatchSize           int
	SaveContractsBatchSize            int
	ContractSyncPipelineEnabled       bool
	ContractSyncChunkDays             int
	ContractSyncWorkerCount           int
	ContractSyncTenderWorkerCount     int

	// Customer-supplier pairs.
	CustomerSupplierPairsThreshold float64
	CustomerSupplierPairsMinCount  int

	// Problematic contracts.
	ProblematicContractsPaymentDays int

	// Anomalous prices.
	AnomalousPricePercentageThreshold float64
	AnomalousPriceMinPrice            float64

	// Indicator sum threshold (for contract_diff, dumping, problematic).
	IndicatorSumThreshold float64

	// Contract fragmentation.
	ContractFragmentationMinSum     float64
	ContractFragmentationMaxSum     float64
	ContractFragmentationMonthRange int

	// Parallel workers.
	ParallelWorkersEnabled bool
}

// DefaultBusinessConfig returns default values for business configuration.
func DefaultBusinessConfig() BusinessConfig {
	return BusinessConfig{
		ContractDiffPercentageThreshold:   DefaultContractDiffPercentageThreshold,
		DumpingPercentageThreshold:        DefaultDumpingPercentageThreshold,
		MinimalDumpingPercentageThreshold: DefaultMinimalDumpingPercentageThreshold,
		FrequentCobiddersThreshold:        DefaultFrequentCobiddersThreshold,
		FetchContractsBatchSize:           DefaultFetchContractsBatchSize,
		SaveContractsBatchSize:            DefaultSaveContractsBatchSize,
		ContractSyncPipelineEnabled:       DefaultContractSyncPipelineEnabled,
		ContractSyncChunkDays:             DefaultContractSyncChunkDays,
		ContractSyncWorkerCount:           DefaultContractSyncWorkerCount,
		ContractSyncTenderWorkerCount:     DefaultContractSyncTenderWorkerCount,
		CustomerSupplierPairsThreshold:    DefaultCustomerSupplierPairsThreshold,
		CustomerSupplierPairsMinCount:     DefaultCustomerSupplierPairsMinCount,
		ProblematicContractsPaymentDays:   DefaultProblematicContractsPaymentDays,
		AnomalousPricePercentageThreshold: DefaultAnomalousPricePercentageThreshold,
		AnomalousPriceMinPrice:            DefaultAnomalousPriceMinPrice,
		IndicatorSumThreshold:             DefaultIndicatorSumThreshold,
		ContractFragmentationMinSum:       DefaultContractFragmentationMinSum,
		ContractFragmentationMaxSum:       DefaultContractFragmentationMaxSum,
		ContractFragmentationMonthRange:   DefaultContractFragmentationMonthRange,
		ParallelWorkersEnabled:            DefaultParallelWorkersEnabled,
	}
}

// NewBusinessConfigFromMap creates BusinessConfig from ConfigMap with defaults.
func NewBusinessConfigFromMap(m ConfigMap) BusinessConfig {
	defaults := DefaultBusinessConfig()
	return BusinessConfig{
		ContractDiffPercentageThreshold: m.GetFloat(
			KeyContractDiffPercentageThreshold,
			defaults.ContractDiffPercentageThreshold,
		),
		DumpingPercentageThreshold: m.GetFloat(
			KeyDumpingPercentageThreshold,
			defaults.DumpingPercentageThreshold,
		),
		MinimalDumpingPercentageThreshold: m.GetFloat(
			KeyMinimalDumpingPercentageThreshold,
			defaults.MinimalDumpingPercentageThreshold,
		),
		FrequentCobiddersThreshold: m.GetFloat(
			KeyFrequentCobiddersThreshold,
			defaults.FrequentCobiddersThreshold,
		),
		FetchContractsBatchSize: m.GetInt(
			KeyFetchContractsBatchSize,
			defaults.FetchContractsBatchSize,
		),
		SaveContractsBatchSize: m.GetInt(
			KeySaveContractsBatchSize,
			defaults.SaveContractsBatchSize,
		),
		ContractSyncPipelineEnabled: m.GetBool(
			KeyContractSyncPipelineEnabled,
			defaults.ContractSyncPipelineEnabled,
		),
		ContractSyncChunkDays: m.GetInt(
			KeyContractSyncChunkDays,
			defaults.ContractSyncChunkDays,
		),
		ContractSyncWorkerCount: m.GetInt(
			KeyContractSyncWorkerCount,
			defaults.ContractSyncWorkerCount,
		),
		ContractSyncTenderWorkerCount: m.GetInt(
			KeyContractSyncTenderWorkerCount,
			defaults.ContractSyncTenderWorkerCount,
		),
		CustomerSupplierPairsThreshold: m.GetFloat(
			KeyCustomerSupplierPairsThreshold,
			defaults.CustomerSupplierPairsThreshold,
		),
		CustomerSupplierPairsMinCount: m.GetInt(
			KeyCustomerSupplierPairsMinCount,
			defaults.CustomerSupplierPairsMinCount,
		),
		ProblematicContractsPaymentDays: m.GetInt(
			KeyProblematicContractsPaymentDays,
			defaults.ProblematicContractsPaymentDays,
		),
		AnomalousPricePercentageThreshold: m.GetFloat(
			KeyAnomalousPricePercentageThreshold,
			defaults.AnomalousPricePercentageThreshold,
		),
		AnomalousPriceMinPrice: m.GetFloat(
			KeyAnomalousPriceMinPrice,
			defaults.AnomalousPriceMinPrice,
		),
		IndicatorSumThreshold: m.GetFloat(
			KeyIndicatorSumThreshold,
			defaults.IndicatorSumThreshold,
		),
		ContractFragmentationMinSum: m.GetFloat(
			KeyContractFragmentationMinSum,
			defaults.ContractFragmentationMinSum,
		),
		ContractFragmentationMaxSum: m.GetFloat(
			KeyContractFragmentationMaxSum,
			defaults.ContractFragmentationMaxSum,
		),
		ContractFragmentationMonthRange: m.GetInt(
			KeyContractFragmentationMonthRange,
			defaults.ContractFragmentationMonthRange,
		),
		ParallelWorkersEnabled: m.GetBool(
			KeyParallelWorkersEnabled,
			defaults.ParallelWorkersEnabled,
		),
	}
}
