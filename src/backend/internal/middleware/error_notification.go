package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	errornotification "github.com/QaraLabs/adalqarau/src/backend/internal/tools/error_notification"
)

type TelegramNotifier interface {
	SendNotificationToAdminChat(context.Context, string) error
}

type errorNotificationManager struct {
	limiter *errornotification.ErrorLimiter
	enabled bool
}

func newErrorNotificationManager(cfg config.ConfigTelegramErrorNotifications) (*errorNotificationManager, error) {
	if !cfg.Enabled {
		return &errorNotificationManager{}, nil
	}

	rateLimitWindow, err := time.ParseDuration(cfg.RateLimitWindow)
	if err != nil {
		return nil, fmt.Errorf("invalid rate_limit_window: %w", err)
	}
	deduplicationWindow, err := time.ParseDuration(cfg.DeduplicationWindow)
	if err != nil {
		return nil, fmt.Errorf("invalid deduplication_window: %w", err)
	}

	return &errorNotificationManager{
		limiter: errornotification.NewErrorLimiter(
			rateLimitWindow,
			cfg.MaxErrorsPerWindow,
			deduplicationWindow,
			cfg.MaxErrorBodySize,
		),
		enabled: true,
	}, nil
}

func (m *errorNotificationManager) shouldSendNotification(message string) (bool, string) {
	if !m.enabled {
		return false, message
	}
	return m.limiter.ShouldSendNotification(message)
}
