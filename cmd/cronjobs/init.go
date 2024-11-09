package cronjobs

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/RomanVassilchenko/DACA/config"
)

func Init(context context.Context) (cfg *config.Config, dbConn *sql.DB, err error) {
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
