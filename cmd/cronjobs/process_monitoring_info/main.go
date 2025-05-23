package process_monitoring_info

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"

	"github.com/DACA-Project/daca-api/config"
	monitoring_repo "github.com/DACA-Project/daca-api/internal/repository/monitoring"
	monitoring "github.com/DACA-Project/daca-api/internal/service/monitoring"
)

func RunProcessMonitoringInfoCron(cfg *config.Config, pool *pgxpool.Pool) {
	ctx, cancel := context.WithTimeout(context.Background(), config.ShortCronTimeout)
	defer cancel()

	monitoringRepo := monitoring_repo.NewMonitoringRepository(pool)
	monitoringSvc := monitoring.NewMonitoringService(monitoringRepo)

	if !cfg.Cron.ProcessMonitoringInfoEnabled {
		log.Error().Msg("Cron job disabled: processing monitoring info")
		return
	}

	log.Info().Msg("Cron job started: processing monitoring info")

	log.Info().Msg("Processing monitoring info...")
	if err := monitoringSvc.ProcessMonitoringInfo(ctx); err != nil {
		log.Error().Err(err).Msg("Error processing monitoring info")
	}

	log.Info().Msg("Cron job completed: Processing monitoring info")
}
