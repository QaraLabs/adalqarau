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

	repo := db.NewLotRepository(dbConn)
	service := handlers.NewLotService(repo)

	cron.StartCron(ctx, service, cfg.API)
}
