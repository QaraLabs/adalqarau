package telegramconfig_test

import (
	"strings"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/telegramconfig"
)

func TestParse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		config  config.ConfigTelegram
		wantErr string
	}{
		{
			name: "valid configuration",
			config: config.ConfigTelegram{
				ChatId: "-100123",
				Topics: config.ConfigTelegramTopics{
					Errors: "10", Unloads: "20", UserActions: "30",
				},
			},
		},
		{
			name:   "optional topics omitted",
			config: config.ConfigTelegram{ChatId: "123"},
		},
		{name: "missing chat ID", wantErr: "chat_id"},
		{
			name:    "invalid chat ID",
			config:  config.ConfigTelegram{ChatId: "not-an-id"},
			wantErr: "chat_id",
		},
		{
			name: "invalid topic ID",
			config: config.ConfigTelegram{
				ChatId: "123",
				Topics: config.ConfigTelegramTopics{Unloads: "not-an-id"},
			},
			wantErr: "topics.unloads",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := telegramconfig.Parse(tt.config)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Parse() error = %v, want error containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if tt.name == "valid configuration" &&
				(got.ChatID != -100123 || got.TopicIDs.Errors != 10 ||
					got.TopicIDs.Unloads != 20 || got.TopicIDs.UserActions != 30) {
				t.Fatalf("Parse() = %+v", got)
			}
		})
	}
}
