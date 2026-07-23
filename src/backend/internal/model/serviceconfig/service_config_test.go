package serviceconfig

import "testing"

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
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := NewBusinessConfigFromMap(tt.configMap).FrequentCobiddersThreshold
			if got != tt.want {
				t.Fatalf("FrequentCobiddersThreshold = %v, want %v", got, tt.want)
			}
		})
	}
}
