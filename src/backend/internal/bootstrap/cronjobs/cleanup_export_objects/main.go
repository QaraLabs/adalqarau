package cleanupexportobjects

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	s3adapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/s3"
	exportretentionrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/export_retention"
	exportretentionservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/export_retention"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

type Queries interface{ exportretentionrepo.Queries }

func Run(ctx context.Context, cfg *config.Config, queries Queries) error {
	client, err := s3adapter.NewClient(ctx, &cfg.ObjectStorage)
	if err != nil {
		return fmt.Errorf("create object storage client: %w", err)
	}
	storage := s3adapter.NewAdapter(client, cfg.ObjectStorage.PublicUrl, cfg.ObjectStorage.Bucket)
	deleted, err := exportretentionservice.New(exportretentionrepo.New(queries), storage).DeleteExpired(ctx)
	if err != nil {
		return err
	}
	logger.Info(ctx, "Expired export objects cleanup completed", slog.Int64("deleted", deleted))
	return nil
}
