// cmd/cron/main.go
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/RomanVassilchenko/DACA/config"
	"github.com/RomanVassilchenko/DACA/internal/api/handlers"
	"github.com/RomanVassilchenko/DACA/internal/cron"
	"github.com/RomanVassilchenko/DACA/pkg/db"
	_ "github.com/lib/pq"
)

func main() {
	ctx := context.Background()
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Format the DSN with the correct port conversion
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)
	dbConn, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	lotRepo := db.NewLotRepository(dbConn)
	lotService := handlers.NewLotService(lotRepo)

	contractRepo := db.NewContractRepository(dbConn)
	contractService := handlers.NewContractService(contractRepo)

	subjectRepo := db.NewSubjectRepository(dbConn)
	subjectService := handlers.NewSubjectService(subjectRepo)

	pairRepo := db.NewCustomerSupplierPairRepository(dbConn)
	pairService := handlers.NewCustomerSupplierPairService(pairRepo)

	cron.StartCron(ctx, lotService, contractService, subjectService, pairService, dbConn, cfg.API)
}
