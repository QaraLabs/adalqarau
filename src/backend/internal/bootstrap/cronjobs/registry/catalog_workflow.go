package registry

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	goszakupadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/goszakup"
	activetendersrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/active_tenders"
	rnurepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/rnu"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	activetenderssvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/active_tenders"
	rnusvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/rnu"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
)

func workflowJobs(cfg *config.Config) []Job {
	return []Job{
		{Name: "sync_contracts", Config: cfg.Cron.Jobs.SyncContracts, Handler: enqueueIncrementalContractSync, Queue: QueueIngest, CatchUp: 50 * time.Minute},
		{Name: "sync_active_tenders", Config: cfg.Cron.Jobs.SyncActiveTenders, Handler: syncActiveTenders, Queue: QueueIngest, CatchUp: 50 * time.Minute},
		{Name: "sync_rnu_registry", Config: cfg.Cron.Jobs.SyncRnuRegistry, Handler: syncRNURegistry, Queue: QueueIngest, CatchUp: 6 * time.Hour},
	}
}

func syncRNURegistry(ctx context.Context, cfg *config.Config, deps Dependencies) error {
	service := rnusvc.NewService(rnurepo.NewRepository(
		deps.TxSource,
		deps.Queries,
		func(tx pgx.Tx) rnurepo.Queries { return deps.QueriesForTx(tx) },
	))
	source := goszakupadapter.NewProcurementClient(cfg.Api.BaseUrl, cfg.Api.Token, &http.Client{Timeout: 45 * time.Second})
	count, deleted, err := service.Sync(ctx, source)
	if err != nil {
		return fmt.Errorf("sync RNU registry: %w", err)
	}
	logger.Info(ctx, "RNU registry synchronized", slog.Int("entries", count), slog.Int64("deleted", deleted))
	return nil
}

func syncActiveTenders(ctx context.Context, cfg *config.Config, deps Dependencies) error {
	configService := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(deps.Queries))
	service := activetenderssvc.NewService(
		activetendersrepo.NewRepository(
			deps.TxSource,
			deps.Queries,
			func(tx pgx.Tx) activetendersrepo.Queries { return deps.QueriesForTx(tx) },
		),
		configService,
	)
	source := goszakupadapter.NewProcurementClient(cfg.Api.BaseUrl, cfg.Api.Token, &http.Client{Timeout: 45 * time.Second})
	count, err := service.Sync(ctx, source, time.Now())
	if err != nil {
		return fmt.Errorf("sync active tenders: %w", err)
	}
	logger.Info(ctx, "Active tenders synchronized", slog.Int("tenders", count))
	return nil
}
