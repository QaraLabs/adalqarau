package serviceconfig

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
	"github.com/jackc/pgx/v5"
)

// ErrConfigNotFound is returned when a configuration key is not found.
var ErrConfigNotFound = errors.New("configuration key not found")

type Repository struct {
	pool database.DBPool
}

func NewRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}

// GetAll returns all configuration entries.
func (r *Repository) GetAll(ctx context.Context) (serviceconfig.ConfigMap, error) {
	query := `SELECT key, value, value_type, description, updated_at FROM service_config`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query service_config: %w", err)
	}
	defer rows.Close()

	result := make(serviceconfig.ConfigMap)
	for rows.Next() {
		var cfg serviceconfig.ServiceConfig
		if scanErr := rows.Scan(&cfg.Key, &cfg.Value, &cfg.ValueType, &cfg.Description, &cfg.UpdatedAt); scanErr != nil {
			return nil, fmt.Errorf("failed to scan service_config row: %w", scanErr)
		}
		result[cfg.Key] = &cfg
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("error iterating service_config rows: %w", rowsErr)
	}

	return result, nil
}

// GetByKey returns a single configuration entry by key.
// Returns ErrConfigNotFound if the key does not exist.
func (r *Repository) GetByKey(
	ctx context.Context,
	key string,
) (*serviceconfig.ServiceConfig, error) {
	query := `SELECT key, value, value_type, description, updated_at FROM service_config WHERE key = $1`

	var cfg serviceconfig.ServiceConfig
	err := r.pool.QueryRow(ctx, query, key).
		Scan(&cfg.Key, &cfg.Value, &cfg.ValueType, &cfg.Description, &cfg.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrConfigNotFound
		}
		return nil, fmt.Errorf("failed to get service_config by key %s: %w", key, err)
	}

	return &cfg, nil
}

// Upsert inserts or updates a configuration entry.
func (r *Repository) Upsert(ctx context.Context, cfg *serviceconfig.ServiceConfig) error {
	query := `
		INSERT INTO service_config (key, value, value_type, description, updated_at)
		VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP)
		ON CONFLICT (key) DO UPDATE SET
			value = EXCLUDED.value,
			value_type = EXCLUDED.value_type,
			description = EXCLUDED.description,
			updated_at = CURRENT_TIMESTAMP
	`

	_, err := r.pool.Exec(ctx, query, cfg.Key, cfg.Value, cfg.ValueType, cfg.Description)
	if err != nil {
		return fmt.Errorf("failed to upsert service_config key %s: %w", cfg.Key, err)
	}

	return nil
}

// GetBusinessConfig returns all business configuration as a typed struct.
// This always reads from the database for real-time values.
func (r *Repository) GetBusinessConfig(ctx context.Context) (serviceconfig.BusinessConfig, error) {
	configMap, err := r.GetAll(ctx)
	if err != nil {
		return serviceconfig.DefaultBusinessConfig(), err
	}

	return serviceconfig.NewBusinessConfigFromMap(configMap), nil
}
