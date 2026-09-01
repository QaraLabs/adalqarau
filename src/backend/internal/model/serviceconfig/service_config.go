package serviceconfig

import (
	"fmt"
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

	KeySeasonalYearEndMinTotalSum            = "seasonal_year_end_min_total_sum"
	KeySeasonalYearEndDecemberShareThreshold = "seasonal_year_end_december_share_threshold"
	KeySeasonalYearEndMinPaymentCount        = "seasonal_year_end_min_payment_count"
	KeyDuplicatePlanCostsMinDuplicateCount   = "duplicate_plan_costs_min_duplicate_count"
	KeyUnitQuantityAnomalyMinGroupSize       = "unit_quantity_anomaly_min_group_size"
	KeyUnitQuantityAnomalyZscoreThreshold    = "unit_quantity_anomaly_zscore_threshold"
)

// Default configuration values.
const (
	DefaultContractDiffPercentageThreshold   = 15.0
	DefaultDumpingPercentageThreshold        = 20.0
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

	DefaultSeasonalYearEndMinTotalSum            = 10_000_000.0
	DefaultSeasonalYearEndDecemberShareThreshold = 0.4
	DefaultSeasonalYearEndMinPaymentCount        = 3
	DefaultDuplicatePlanCostsMinDuplicateCount   = 2
	DefaultUnitQuantityAnomalyMinGroupSize       = 30
	DefaultUnitQuantityAnomalyZscoreThreshold    = 3.0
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
func (c *ServiceConfig) AsInt() (int64, error) {
	v, err := strconv.ParseInt(c.Value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse config %q as int: %w", c.Key, err)
	}
	return v, nil
}

// AsFloat returns the value as float64.
func (c *ServiceConfig) AsFloat() (float64, error) {
	v, err := strconv.ParseFloat(c.Value, 64)
	if err != nil {
		return 0, fmt.Errorf("parse config %q as float: %w", c.Key, err)
	}
	return v, nil
}

// AsBool returns the value as bool.
func (c *ServiceConfig) AsBool() (bool, error) {
	v, err := strconv.ParseBool(c.Value)
	if err != nil {
		return false, fmt.Errorf("parse config %q as bool: %w", c.Key, err)
	}
	return v, nil
}

// AsString returns the value as string.
func (c *ServiceConfig) AsString() string {
	return c.Value
}

// ConfigMap provides typed access to configuration values.
type ConfigMap map[string]*ServiceConfig

// GetFloat returns a float value with a default fallback.
func (m ConfigMap) GetFloat(key string, defaultVal float64) (float64, error) {
	if cfg, ok := m[key]; ok {
		return cfg.AsFloat()
	}
	return defaultVal, nil
}

// GetInt returns an int value with a default fallback.
func (m ConfigMap) GetInt(key string, defaultVal int) (int, error) {
	if cfg, ok := m[key]; ok {
		value, err := cfg.AsInt()
		return int(value), err
	}
	return defaultVal, nil
}

// GetString returns a string value with a default fallback.
func (m ConfigMap) GetString(key, defaultVal string) string {
	if cfg, ok := m[key]; ok {
		return cfg.AsString()
	}
	return defaultVal
}

// GetBool returns a bool value with a default fallback.
func (m ConfigMap) GetBool(key string, defaultVal bool) (bool, error) {
	if cfg, ok := m[key]; ok {
		return cfg.AsBool()
	}
	return defaultVal, nil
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
func NewBusinessConfigFromMap(m ConfigMap) (BusinessConfig, error) {
	result := DefaultBusinessConfig()
	floatValues := []struct {
		key         string
		destination *float64
	}{
		{KeyContractDiffPercentageThreshold, &result.ContractDiffPercentageThreshold},
		{KeyDumpingPercentageThreshold, &result.DumpingPercentageThreshold},
		{KeyMinimalDumpingPercentageThreshold, &result.MinimalDumpingPercentageThreshold},
		{KeyFrequentCobiddersThreshold, &result.FrequentCobiddersThreshold},
		{KeyCustomerSupplierPairsThreshold, &result.CustomerSupplierPairsThreshold},
		{KeyAnomalousPricePercentageThreshold, &result.AnomalousPricePercentageThreshold},
		{KeyAnomalousPriceMinPrice, &result.AnomalousPriceMinPrice},
		{KeyIndicatorSumThreshold, &result.IndicatorSumThreshold},
		{KeyContractFragmentationMinSum, &result.ContractFragmentationMinSum},
		{KeyContractFragmentationMaxSum, &result.ContractFragmentationMaxSum},
	}
	for _, item := range floatValues {
		value, err := m.GetFloat(item.key, *item.destination)
		if err != nil {
			return BusinessConfig{}, err
		}
		*item.destination = value
	}
	intValues := []struct {
		key         string
		destination *int
	}{
		{KeyFetchContractsBatchSize, &result.FetchContractsBatchSize},
		{KeySaveContractsBatchSize, &result.SaveContractsBatchSize},
		{KeyContractSyncChunkDays, &result.ContractSyncChunkDays},
		{KeyContractSyncWorkerCount, &result.ContractSyncWorkerCount},
		{KeyContractSyncTenderWorkerCount, &result.ContractSyncTenderWorkerCount},
		{KeyCustomerSupplierPairsMinCount, &result.CustomerSupplierPairsMinCount},
		{KeyProblematicContractsPaymentDays, &result.ProblematicContractsPaymentDays},
		{KeyContractFragmentationMonthRange, &result.ContractFragmentationMonthRange},
	}
	for _, item := range intValues {
		value, err := m.GetInt(item.key, *item.destination)
		if err != nil {
			return BusinessConfig{}, err
		}
		*item.destination = value
	}
	var err error
	result.ContractSyncPipelineEnabled, err = m.GetBool(KeyContractSyncPipelineEnabled, result.ContractSyncPipelineEnabled)
	if err != nil {
		return BusinessConfig{}, err
	}
	result.ParallelWorkersEnabled, err = m.GetBool(KeyParallelWorkersEnabled, result.ParallelWorkersEnabled)
	if err != nil {
		return BusinessConfig{}, err
	}
	return result, nil
}
