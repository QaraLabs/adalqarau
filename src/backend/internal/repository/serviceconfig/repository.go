package serviceconfig

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"
)

// ErrConfigNotFound is returned when a configuration key is not found.
var ErrConfigNotFound = errors.New("configuration key not found")

type Repository struct {
	queries *db.Queries
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{queries: db.New(pool)}
}

// GetAll returns all configuration entries.
func (r *Repository) GetAll(ctx context.Context) (serviceconfig.ConfigMap, error) {
	const op = "serviceconfig.Repository.GetAll"

	rows, err := r.queries.ListServiceConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to query service_config: %w", op, err)
	}

	result := make(serviceconfig.ConfigMap)
	for _, row := range rows {
		cfg := serviceconfig.ServiceConfig{
			Key:         row.Key,
			Value:       row.Value,
			ValueType:   row.ValueType,
			Description: lo.FromPtr(row.Description),
			UpdatedAt:   row.UpdatedAt.Time,
		}
		result[cfg.Key] = &cfg
	}

	return result, nil
}

// GetByKey returns a single configuration entry by key.
// Returns ErrConfigNotFound if the key does not exist.
func (r *Repository) GetByKey(
	ctx context.Context,
	key string,
) (*serviceconfig.ServiceConfig, error) {
	const op = "serviceconfig.Repository.GetByKey"

	row, err := r.queries.GetServiceConfigByKey(ctx, key)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrConfigNotFound
		}
		return nil, fmt.Errorf("%s: failed to get service_config by key %s: %w", op, key, err)
	}

	return &serviceconfig.ServiceConfig{
		Key:         row.Key,
		Value:       row.Value,
		ValueType:   row.ValueType,
		Description: lo.FromPtr(row.Description),
		UpdatedAt:   row.UpdatedAt.Time,
	}, nil
}

// Upsert inserts or updates a configuration entry.
func (r *Repository) Upsert(ctx context.Context, cfg *serviceconfig.ServiceConfig) error {
	const op = "serviceconfig.Repository.Upsert"

	err := r.queries.UpsertServiceConfig(ctx, db.UpsertServiceConfigParams{
		Key:         cfg.Key,
		Value:       cfg.Value,
		ValueType:   cfg.ValueType,
		Description: &cfg.Description,
	})
	if err != nil {
		return fmt.Errorf("%s: failed to upsert service_config key %s: %w", op, cfg.Key, err)
	}

	return nil
}

// GetBusinessConfig returns all business configuration as a typed struct.
// This always reads from the database for real-time values.
func (r *Repository) GetBusinessConfig(ctx context.Context) (serviceconfig.BusinessConfig, error) {
	const op = "serviceconfig.Repository.GetBusinessConfig"

	configMap, err := r.GetAll(ctx)
	if err != nil {
		return serviceconfig.DefaultBusinessConfig(), fmt.Errorf("%s: %w", op, err)
	}

	return serviceconfig.NewBusinessConfigFromMap(configMap), nil
}
