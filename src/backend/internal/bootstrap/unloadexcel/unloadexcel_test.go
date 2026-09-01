package unloadexcel_test

import (
	"context"
	"strings"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	unloadexcelbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/unloadexcel"
)

func TestBuildWorkerRequiresWorkerID(t *testing.T) {
	t.Parallel()

	svc, err := unloadexcelbootstrap.BuildWorker(context.Background(), &config.Config{}, unloadexcelbootstrap.Dependencies{})
	if err == nil || !strings.Contains(err.Error(), "worker ID is required") {
		t.Fatalf("BuildWorker() error = %v, want worker ID validation error", err)
	}
	if svc != nil {
		t.Fatal("BuildWorker() worker must be nil when worker ID is missing")
	}
}

func TestBuildWorkerRejectsTelegramConfigurationBeforeBuildingDependencies(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		config  config.ConfigTelegram
		wantErr string
	}{
		{name: "missing chat ID", wantErr: "chat_id"},
		{
			name:    "invalid topic ID",
			config:  config.ConfigTelegram{ChatId: "123", Topics: config.ConfigTelegramTopics{Errors: "invalid"}},
			wantErr: "topics.errors",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cfg := config.Config{Telegram: tt.config}
			svc, err := unloadexcelbootstrap.BuildWorker(
				context.Background(),
				&cfg,
				unloadexcelbootstrap.Dependencies{WorkerID: "test-worker"},
			)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("BuildWorker() error = %v, want error containing %q", err, tt.wantErr)
			}
			if svc != nil {
				t.Fatal("BuildWorker() worker must be nil for invalid Telegram configuration")
			}
		})
	}
}
