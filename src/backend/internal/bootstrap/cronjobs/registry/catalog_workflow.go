package registry

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	processanalytics "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_analytics"
	processunloadrequests "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/process_unload_requests"
	unloadexcelbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/unloadexcel"
	"github.com/jackc/pgx/v5"
)

func workflowJobs(cfg *config.Config) []Job {
	return []Job{
		{Name: "process_unload_requests", Config: cfg.Cron.Jobs.ProcessUnloadRequests, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processunloadrequests.RunProcessUnloadRequests(ctx, cfg, unloadexcelbootstrap.Dependencies{
				TxSource: deps.TxSource, Queries: deps.Queries,
				QueriesForTx:      func(tx pgx.Tx) unloadexcelbootstrap.Queries { return deps.QueriesForTx(tx) },
				WorkerID:          deps.WorkerID,
				E2ELifecyclePool:  deps.E2ELifecyclePool,
				E2EQueriesForConn: deps.E2EQueriesForConn,
			})
		}},
		{Name: "process_analytics", Config: cfg.Cron.Jobs.ProcessAnalytics, Handler: func(ctx context.Context, cfg *config.Config, deps Dependencies) error {
			return processanalytics.RunProcessAnalyticsCron(ctx, cfg, deps.TxSource, deps.Queries, func(tx pgx.Tx) processanalytics.Queries { return deps.QueriesForTx(tx) })
		}},
		{Name: "sync_contracts", Config: cfg.Cron.Jobs.SyncContracts, Handler: enqueueIncrementalContractSync},
	}
}
