package serviceconfig

import "testing"

func TestBusinessConfigSyncWorkerFeatureFlags(t *testing.T) {
	t.Parallel()

	defaults := NewBusinessConfigFromMap(ConfigMap{})
	if !defaults.ContractSyncIndicatorRecomputeEnabled {
		t.Fatal("expected indicator recompute to be enabled by default")
	}
	if !defaults.ContractSyncAnalyticsRefreshEnabled {
		t.Fatal("expected analytics refresh to be enabled by default")
	}

	cfg := NewBusinessConfigFromMap(ConfigMap{
		KeyContractSyncIndicatorRecomputeEnabled: {
			Key:       KeyContractSyncIndicatorRecomputeEnabled,
			Value:     "false",
			ValueType: TypeBool,
		},
		KeyContractSyncAnalyticsRefreshEnabled: {
			Key:       KeyContractSyncAnalyticsRefreshEnabled,
			Value:     "false",
			ValueType: TypeBool,
		},
	})
	if cfg.ContractSyncIndicatorRecomputeEnabled {
		t.Fatal("expected indicator recompute to be disabled")
	}
	if cfg.ContractSyncAnalyticsRefreshEnabled {
		t.Fatal("expected analytics refresh to be disabled")
	}
}
