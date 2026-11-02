package registry

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	goszakupadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/goszakup"
	analyticsbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/analytics"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	activetenderssvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/active_tenders"
	rnusvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/rnu"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func workflowJobs(cfg *config.Config) []Job {
	return []Job{
		{Name: "sync_contracts", Config: cfg.Cron.Jobs.SyncContracts, Handler: enqueueIncrementalContractSync, Queue: QueueIngest, CatchUp: 50 * time.Minute},
		{Name: "sync_active_tenders", Config: cfg.Cron.Jobs.SyncActiveTenders, Handler: syncActiveTenders, Queue: QueueIngest, CatchUp: 50 * time.Minute},
		{Name: "sync_rnu_registry", Config: cfg.Cron.Jobs.SyncRnuRegistry, Handler: syncRNURegistry, Queue: QueueIngest, CatchUp: 6 * time.Hour},
	}
}

func syncRNURegistry(ctx context.Context, cfg *config.Config, deps Dependencies) error {
	client, err := analyticsbootstrap.Connect(cfg)
	if err != nil {
		return fmt.Errorf("sync RNU registry: %w", err)
	}
	service := rnusvc.NewService(client.RegisterReads(), deps.Queries)
	source := goszakupadapter.NewProcurementClient(cfg.Api.BaseUrl, cfg.Api.Token, &http.Client{Timeout: 45 * time.Second})
	count, err := service.Sync(ctx, source)
	if err != nil {
		return fmt.Errorf("sync RNU registry: %w", err)
	}
	logger.Info(ctx, "RNU registry synchronized", slog.Int("entries", count))
	return nil
}

func syncActiveTenders(ctx context.Context, cfg *config.Config, deps Dependencies) error {
	client, err := analyticsbootstrap.Connect(cfg)
	if err != nil {
		return fmt.Errorf("sync active tenders: %w", err)
	}
	configService := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(deps.Queries))
	service := activetenderssvc.NewService(client.RegisterReads(), configService, deps.Queries)
	source := goszakupadapter.NewProcurementClient(cfg.Api.BaseUrl, cfg.Api.Token, &http.Client{Timeout: 45 * time.Second})
	count, err := service.Sync(ctx, source, time.Now())
	if err != nil {
		return fmt.Errorf("sync active tenders: %w", err)
	}
	logger.Info(ctx, "Active tenders synchronized", slog.Int("tenders", count))
	return nil
}
