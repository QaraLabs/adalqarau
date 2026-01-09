package serviceconfig

import (
	"strconv"
	"time"
)

// Config keys.
const (
	KeyContractSumThreshold              = "contract_sum_threshold"
	KeyContractDiffPercentageThreshold   = "contract_diff_percentage_threshold"
	KeyDumpingPercentageThreshold        = "dumping_percentage_threshold"
	KeyMinimalDumpingPercentageThreshold = "minimal_dumping_percentage_threshold"
	KeyFrequentCobiddersThreshold        = "frequent_cobidders_threshold"
	KeyFetchContractsBatchSize           = "fetch_contracts_batch_size"
	KeySaveContractsBatchSize            = "save_contracts_batch_size"

	// Customer-supplier pairs config.
	KeyCustomerSupplierPairsThreshold = "customer_supplier_pairs_threshold"
	KeyCustomerSupplierPairsMinCount  = "customer_supplier_pairs_min_count"

	// Problematic contracts config.
	KeyProblematicContractsPaymentDays = "problematic_contracts_payment_days"

	// Frequent co-bidders config.
	KeyFrequentCobiddersYearsLookback = "frequent_cobidders_years_lookback"

	// Anomalous prices config.
	KeyAnomalousPricePercentageThreshold = "anomalous_price_percentage_threshold"
)

// Default configuration values.
const (
	DefaultContractSumThreshold              = 10_000_000.0
	DefaultContractDiffPercentageThreshold   = 15.0
	DefaultDumpingPercentageThreshold        = 30.0
	DefaultMinimalDumpingPercentageThreshold = 5.0
	DefaultFrequentCobiddersThreshold        = 70.0
	DefaultFetchContractsBatchSize           = 30
	DefaultSaveContractsBatchSize            = 30

	// Customer-supplier pairs defaults.
	DefaultCustomerSupplierPairsThreshold = 0.7
	DefaultCustomerSupplierPairsMinCount  = 5

	// Problematic contracts defaults.
	DefaultProblematicContractsPaymentDays = 5

	// Frequent co-bidders defaults.
	DefaultFrequentCobiddersYearsLookback = 10

	// Anomalous prices defaults.
	DefaultAnomalousPricePercentageThreshold = 15.0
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
	ContractSumThreshold              float64
	ContractDiffPercentageThreshold   float64
	DumpingPercentageThreshold        float64
	MinimalDumpingPercentageThreshold float64
	FrequentCobiddersThreshold        float64
	FetchContractsBatchSize           int
	SaveContractsBatchSize            int

	// Customer-supplier pairs.
	CustomerSupplierPairsThreshold float64
	CustomerSupplierPairsMinCount  int

	// Problematic contracts.
	ProblematicContractsPaymentDays int

	// Frequent co-bidders.
	FrequentCobiddersYearsLookback int

	// Anomalous prices.
	AnomalousPricePercentageThreshold float64
}

// DefaultBusinessConfig returns default values for business configuration.
func DefaultBusinessConfig() BusinessConfig {
	return BusinessConfig{
		ContractSumThreshold:              DefaultContractSumThreshold,
		ContractDiffPercentageThreshold:   DefaultContractDiffPercentageThreshold,
		DumpingPercentageThreshold:        DefaultDumpingPercentageThreshold,
		MinimalDumpingPercentageThreshold: DefaultMinimalDumpingPercentageThreshold,
		FrequentCobiddersThreshold:        DefaultFrequentCobiddersThreshold,
		FetchContractsBatchSize:           DefaultFetchContractsBatchSize,
		SaveContractsBatchSize:            DefaultSaveContractsBatchSize,
		CustomerSupplierPairsThreshold:    DefaultCustomerSupplierPairsThreshold,
		CustomerSupplierPairsMinCount:     DefaultCustomerSupplierPairsMinCount,
		ProblematicContractsPaymentDays:   DefaultProblematicContractsPaymentDays,
		FrequentCobiddersYearsLookback:    DefaultFrequentCobiddersYearsLookback,
		AnomalousPricePercentageThreshold: DefaultAnomalousPricePercentageThreshold,
	}
}

// NewBusinessConfigFromMap creates BusinessConfig from ConfigMap with defaults.
func NewBusinessConfigFromMap(m ConfigMap) BusinessConfig {
	defaults := DefaultBusinessConfig()
	return BusinessConfig{
		ContractSumThreshold: m.GetFloat(
			KeyContractSumThreshold,
			defaults.ContractSumThreshold,
		),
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
		FrequentCobiddersYearsLookback: m.GetInt(
			KeyFrequentCobiddersYearsLookback,
			defaults.FrequentCobiddersYearsLookback,
		),
		AnomalousPricePercentageThreshold: m.GetFloat(
			KeyAnomalousPricePercentageThreshold,
			defaults.AnomalousPricePercentageThreshold,
		),
	}
}
