package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_contract_diff"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_dumping_contracts"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_monitoring_info"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_pairs"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_problematic_contracts"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_unload_requests"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/resync_contracts"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/sync_contracts"
	"github.com/DACA-Project/daca-api/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

func main() {
	ctx := context.Background()
	cfg, pool, err := initDB(ctx)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize")
	}
	defer pool.Close()

	cronJobs := []struct {
		name     string
		run      func(cfg *config.Config, pool *pgxpool.Pool)
		interval time.Duration
		oneTime  bool
	}{
		{"process_contract_diff", process_contract_diff.RunContractDiffCron, 10 * time.Minute, false},
		{"process_pairs", process_pairs.RunProcessPairsCron, 10 * time.Minute, false},
		{"process_problematic_contracts", process_problematic_contracts.RunProblematicContractsCron, 10 * time.Minute, false},
		{"sync_contracts", sync_contracts.RunSyncContractsCron, 10 * time.Minute, false},
		{"resync_contracts", resync_contracts.RunResyncContractsCron, 0, true},
		{"process_monitoring_info", process_monitoring_info.RunProcessMonitoringInfoCron, 1 * time.Minute, false},
		{"process_unload_requests", process_unload_requests.RunProcessUnloadRequests, 2 * time.Minute, false},
		{"process_dumping_contracts", process_dumping_contracts.RunProcessDumpingContractsCron, 10 * time.Minute, false},
	}

	var wg sync.WaitGroup

	for _, job := range cronJobs {
		wg.Add(1)
		go func(job struct {
			name     string
			run      func(cfg *config.Config, pool *pgxpool.Pool)
			interval time.Duration
			oneTime  bool
		}) {
			defer wg.Done()
			log.Info().Msgf("Starting cron job: %s", job.name)
			if job.oneTime {
				job.run(cfg, pool)
			} else {
				for {
					start := time.Now()
					job.run(cfg, pool)
					elapsed := time.Since(start)
					adjustedSleep := job.interval - elapsed

					if adjustedSleep < 0 {
						adjustedSleep = 0
					}
					time.Sleep(adjustedSleep)
				}
			}
		}(job)
	}

	wg.Wait()
}

func initDB(ctx context.Context) (cfg *config.Config, pool *pgxpool.Pool, err error) {
	cfg, err = config.LoadConfig()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)

	pool, err = pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	return
}
