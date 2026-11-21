package jobs

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
)

func TestNewNotifierIsDisabledWithErrorNotifications(t *testing.T) {
	// No chat_id: a disabled notifier must not require Telegram settings.
	cfg := &config.Config{}
	notifier, err := newNotifier(slog.New(slog.NewTextHandler(io.Discard, nil)), cfg)
	if err != nil {
		t.Fatalf("newNotifier: %v", err)
	}
	if _, ok := notifier.(disabledNotifier); !ok {
		t.Fatalf("notifier = %T, want disabledNotifier", notifier)
	}
	if err = notifier.Notify(context.Background(), "alert"); err != nil {
		t.Fatalf("Notify: %v", err)
	}
}
