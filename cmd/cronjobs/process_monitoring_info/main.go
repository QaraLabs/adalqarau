package process_monitoring_info

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/DACA-Project/daca-api/config"
	monitoring_repo "github.com/DACA-Project/daca-api/internal/repository/monitoring"
	monitoring "github.com/DACA-Project/daca-api/internal/service/monitoring"
)

func RunProcessMonitoringInfoCron(cfg *config.Config, dbConn *sql.DB) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	monitoringRepo := monitoring_repo.NewMonitoringRepository(dbConn)
	monitoringSvc := monitoring.NewMonitoringService(monitoringRepo)

	if !cfg.Cron.ProcessMonitoringInfoEnabled {
		log.Println("Cron job disabled: processing monitoring info")
		return
	}

	log.Println("Cron job started: processing monitoring info")

	log.Println("Processing monitoring info...")
	if err := monitoringSvc.ProcessMonitoringInfo(ctx); err != nil {
		log.Printf("Error processing monitoring info: %v", err)
	}

	log.Println("Cron job completed: Processing monitoring info")
}
