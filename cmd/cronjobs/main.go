package main

import (
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_contract_diff"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_monitoring_info"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_pairs"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_problematic_contracts"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_unload_requests"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/resync_contracts"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/sync_contracts"
	"github.com/DACA-Project/daca-api/config"
	log "github.com/sirupsen/logrus"
)

func main() {
	cfg, dbConn, err := initDB()
	if err != nil {
		log.WithError(err).Fatal("Failed to initialize")
	}
	defer dbConn.Close()

	cronJobs := []struct {
		name     string
		run      func(cfg *config.Config, dbConn *sql.DB)
		interval time.Duration
		oneTime  bool
	}{
		{"process_contract_diff", process_contract_diff.RunContractDiffCron, 10 * time.Minute, false},
		{"process_pairs", process_pairs.RunProcessPairsCron, 10 * time.Minute, false},
		{"process_problematic_contracts", process_problematic_contracts.RunProblematicContractsCron, 10 * time.Minute, false},
		{"sync_contracts", sync_contracts.RunSyncContractsCron, 10 * time.Minute, false},
		{"resync_contracts", resync_contracts.RunResyncContractsCron, 0, true},
		{"process_monitoring_info", process_monitoring_info.RunProcessMonitoringInfoCron, 1 * time.Minute, false},
		{"process_unload_requests", process_unload_requests.RunProcessUnloadRequests, 10 * time.Minute, false},
	}

	var wg sync.WaitGroup

	for _, job := range cronJobs {
		wg.Add(1)
		go func(job struct {
			name     string
			run      func(cfg *config.Config, dbConn *sql.DB)
			interval time.Duration
			oneTime  bool
		}) {
			defer wg.Done()
			log.Printf("Starting cron job: %s", job.name)
			if job.oneTime {
				job.run(cfg, dbConn)
			} else {
				for {
					start := time.Now()
					job.run(cfg, dbConn)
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

func initDB() (cfg *config.Config, dbConn *sql.DB, err error) {
	cfg, err = config.LoadConfig()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)
	dbConn, err = sql.Open("postgres", dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	return
}
