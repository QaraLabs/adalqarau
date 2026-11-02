package analytics

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/config"
)

func TestConnect(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		url     string
		wantErr string
	}{
		{name: "configured", url: "http://analytics:7100"},
		{name: "not configured", url: "", wantErr: "ANALYTICS_URL is required"},
		{name: "invalid url", url: "analytics:7100", wantErr: "invalid URL"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			cfg := &config.Config{}
			cfg.Analytics.Url = test.url
			cfg.Analytics.AuthToken = "token"
			client, err := Connect(cfg)
			if test.wantErr != "" {
				require.ErrorContains(t, err, test.wantErr)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, client)
		})
	}
}
