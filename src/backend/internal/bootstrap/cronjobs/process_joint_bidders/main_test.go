package processjointbidders

import (
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
)

func TestProcessingWindowValidation(t *testing.T) {
	tests := []struct {
		name    string
		window  string
		timeout string
		want    time.Duration
		wantErr bool
	}{
		{name: "bounded", window: "2h45m", timeout: "3h", want: 2*time.Hour + 45*time.Minute},
		{name: "missing", timeout: "3h", wantErr: true},
		{name: "invalid", window: "later", timeout: "3h", wantErr: true},
		{name: "not shorter", window: "3h", timeout: "3h", wantErr: true},
		{name: "invalid timeout", window: "1h", timeout: "never", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg := &config.Config{}
			cfg.Cron.Jobs.ProcessJointBidders.ProcessingWindow = test.window
			cfg.Cron.Jobs.ProcessJointBidders.Timeout = test.timeout
			got, err := processingWindow(cfg)
			if (err != nil) != test.wantErr {
				t.Fatalf("frequentCobiddersProcessingWindow() error = %v, wantErr %t", err, test.wantErr)
			}
			if got != test.want {
				t.Fatalf("frequentCobiddersProcessingWindow() = %s, want %s", got, test.want)
			}
		})
	}
}
