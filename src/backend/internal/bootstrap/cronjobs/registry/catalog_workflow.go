package registry

import (
	"github.com/QaraLabs/adalqarau/src/backend/config"
)

func workflowJobs(cfg *config.Config) []Job {
	return []Job{
		{Name: "sync_contracts", Config: cfg.Cron.Jobs.SyncContracts, Handler: enqueueIncrementalContractSync},
	}
}
