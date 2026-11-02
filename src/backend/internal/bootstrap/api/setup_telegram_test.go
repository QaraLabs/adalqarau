package api

import (
	"log/slog"
	"strings"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
)

func TestSetupDependenciesRejectsTelegramConfigurationBeforeDatabaseReadiness(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		config  config.ConfigTelegram
		wantErr string
	}{
		{name: "missing chat ID", wantErr: "chat_id"},
		{
			name:    "invalid topic ID",
			config:  config.ConfigTelegram{ChatId: "123", Topics: config.ConfigTelegramTopics{UserActions: "invalid"}},
			wantErr: "topics.user_actions",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			deps, err := SetupDependencies(
				t.Context(),
				slog.New(slog.DiscardHandler),
				config.Config{Telegram: tt.config},
				nil,
				nil,
			)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("SetupDependencies() error = %v, want error containing %q", err, tt.wantErr)
			}
			if deps != nil {
				t.Fatal("SetupDependencies() dependencies must be nil for invalid Telegram configuration")
			}
		})
	}
}
