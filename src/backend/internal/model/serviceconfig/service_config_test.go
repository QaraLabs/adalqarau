package serviceconfig

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewBusinessConfigFromMapFrequentCobiddersThreshold(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		configMap ConfigMap
		want      float64
	}{
		{
			name:      "default",
			configMap: ConfigMap{},
			want:      70,
		},
		{
			name: "persisted legacy value",
			configMap: ConfigMap{
				KeyFrequentCobiddersThreshold: {
					Value: "50",
				},
			},
			want: 50,
		},
		{
			name: "persisted aligned value",
			configMap: ConfigMap{
				KeyFrequentCobiddersThreshold: {
					Value: "70",
				},
			},
			want: 70,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			config, err := NewBusinessConfigFromMap(tt.configMap)
			require.NoError(t, err)
			got := config.FrequentCobiddersThreshold
			if got != tt.want {
				t.Fatalf("FrequentCobiddersThreshold = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestServiceConfigTypedAccessorsRejectMalformedValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		config ServiceConfig
		parse  func(*ServiceConfig) error
	}{
		{name: "int", config: ServiceConfig{Key: "count", Value: "not-an-int"}, parse: func(config *ServiceConfig) error { _, err := config.AsInt(); return err }},
		{name: "float", config: ServiceConfig{Key: "threshold", Value: "not-a-float"}, parse: func(config *ServiceConfig) error { _, err := config.AsFloat(); return err }},
		{name: "bool", config: ServiceConfig{Key: "enabled", Value: "not-a-bool"}, parse: func(config *ServiceConfig) error { _, err := config.AsBool(); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.parse(&tt.config)
			require.Error(t, err)
			require.ErrorContains(t, err, tt.config.Key)
		})
	}
}

func TestNewBusinessConfigFromMapRejectsMalformedPersistedValue(t *testing.T) {
	t.Parallel()

	_, err := NewBusinessConfigFromMap(ConfigMap{
		KeyContractSyncPipelineEnabled: {Key: KeyContractSyncPipelineEnabled, Value: "maybe"},
	})
	require.Error(t, err)
	require.ErrorContains(t, err, KeyContractSyncPipelineEnabled)
}
