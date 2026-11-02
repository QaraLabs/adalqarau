package unloadexcel

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/telegramconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/exports"
	"github.com/QaraLabs/adalqarau/src/backend/internal/telegram"
)

// BuildWorkerWithTelegram is BuildWorker with the Telegram HTTP client replaced
// and object storage wrapped.
func BuildWorkerWithTelegram(
	ctx context.Context,
	cfg *config.Config,
	deps Dependencies,
	adapter telegram.Adapter,
	wrapStorage func(exports.S3) exports.S3,
) (*exports.Service, error) {
	return buildWorker(ctx, cfg, deps, func(telegramconfig.Values) telegram.Adapter { return adapter }, wrapStorage)
}
