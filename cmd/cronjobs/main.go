package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_contract_diff"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_dumping_contracts"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_minimal_dumping_contracts"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_pairs"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_problematic_contracts"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/process_unload_requests"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/resync_contracts"
	"github.com/DACA-Project/daca-api/cmd/cronjobs/sync_contracts"
	"github.com/DACA-Project/daca-api/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

type CronJob struct {
	Name     string
	Run      func(cfg *config.Config, pool *pgxpool.Pool)
	Interval time.Duration
	OneTime  bool
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, pool, err := initDB(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to initialize")
		return
	}
	defer pool.Close()

	jobs := []CronJob{
		{
			"process_contract_diff",
			process_contract_diff.RunContractDiffCron,
			10 * time.Minute,
			false,
		},
		{"process_pairs", process_pairs.RunProcessPairsCron, 10 * time.Minute, false},
		{
			"process_problematic_contracts",
			process_problematic_contracts.RunProblematicContractsCron,
			10 * time.Minute,
			false,
		},
		{"sync_contracts", sync_contracts.RunSyncContractsCron, 10 * time.Minute, false},
		{"resync_contracts", resync_contracts.RunResyncContractsCron, 0, true},
		{
			"process_unload_requests",
			process_unload_requests.RunProcessUnloadRequests,
			30 * time.Second,
			false,
		},
		{
			"process_dumping_contracts",
			process_dumping_contracts.RunProcessDumpingContractsCron,
			10 * time.Minute,
			false,
		},
		{
			"process_minimal_dumping_contracts",
			process_minimal_dumping_contracts.RunProcessMinimalDumpingContractsCron,
			10 * time.Minute,
			false,
		},
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	var wg sync.WaitGroup
	for _, job := range jobs {
		wg.Add(1)
		go runJobLoop(ctx, &wg, job, cfg, pool)
	}

	<-sigCh
	log.Info().Msg("Shutdown signal received. Waiting for jobs to complete...")
	cancel()
	wg.Wait()
	log.Info().Msg("All jobs completed. Exiting.")
}

func runJobLoop(
	ctx context.Context,
	wg *sync.WaitGroup,
	job CronJob,
	cfg *config.Config,
	pool *pgxpool.Pool,
) {
	defer wg.Done()

	log.Info().Msgf("Starting cron job: %s", job.Name)

	if job.OneTime {
		job.Run(cfg, pool)
		return
	}

	ticker := time.NewTicker(job.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info().Msgf("Cron job %s: context cancelled", job.Name)
			return
		default:
			start := time.Now()
			job.Run(cfg, pool)
			log.Info().Msgf("Cron job %s executed in %s", job.Name, time.Since(start))
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			continue
		}
	}
}

func initDB(ctx context.Context) (*config.Config, *pgxpool.Pool, error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	hostPort := net.JoinHostPort(cfg.Database.Host, strconv.Itoa(cfg.Database.Port))
	dsn := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, hostPort, cfg.Database.DBName)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return cfg, pool, nil
}
