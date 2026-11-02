package cleanupexportobjects

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	s3adapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/s3"
	exportretentionrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/export_retention"
	exportretentionservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/export_retention"
)

type Queries interface{ exportretentionrepo.Queries }

func Run(ctx context.Context, logger *slog.Logger, cfg *config.Config, queries Queries) error {
	client, err := s3adapter.NewClient(ctx, logger, &cfg.ObjectStorage)
	if err != nil {
		return fmt.Errorf("create object storage client: %w", err)
	}
	storage := s3adapter.NewAdapter(client, cfg.ObjectStorage.PublicUrl, cfg.ObjectStorage.Bucket)
	deleted, err := exportretentionservice.New(exportretentionrepo.New(queries), storage).DeleteExpired(ctx)
	if err != nil {
		return err
	}
	logger.InfoContext(ctx, "Expired export objects cleanup completed", slog.Int64("deleted", deleted))
	return nil
}
