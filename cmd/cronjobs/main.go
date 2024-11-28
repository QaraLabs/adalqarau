package main

import (
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_contract_diff"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_pairs"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_problematic_contracts"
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

	var wg sync.WaitGroup

	resyncCompleted := make(chan struct{})
	var resyncOnce sync.Once

	cronJobs := []struct {
		name string
		run  func(cfg *config.Config, dbConn *sql.DB)
	}{
		{"process_contract_diff", process_contract_diff.RunContractDiffCron},
		{"process_pairs", process_pairs.RunProcessPairsCron},
		{"process_problematic_contracts", process_problematic_contracts.RunProblematicContractsCron},
		{"sync_contracts", sync_contracts.RunSyncContractsCron},
	}

	for _, job := range cronJobs {
		wg.Add(1)
		go func(jobName string, jobFunc func(cfg *config.Config, dbConn *sql.DB)) {
			defer wg.Done()
			log.Printf("Starting cron job: %s", jobName)
			for {
				jobFunc(cfg, dbConn)
				time.Sleep(10 * time.Minute)
			}
		}(job.name, job.run)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		resyncOnce.Do(func() {
			log.Printf("Starting one-time cron job: resync_contracts")
			resync_contracts.RunResyncContractsCron(cfg, dbConn)
			close(resyncCompleted)
		})
	}()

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
