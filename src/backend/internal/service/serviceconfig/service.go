package serviceconfig

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/samber/lo"
)

// ErrConfigNotFound is returned when a configuration key is not found.
var ErrConfigNotFound = errors.New("configuration key not found")

type Service struct {
	queries *db.Queries
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{queries: db.New(pool)}
}

// GetAll returns all configuration entries.
func (s *Service) GetAll(ctx context.Context) (model.ConfigMap, error) {
	const op = "serviceconfig.Service.GetAll"

	rows, err := s.queries.ListServiceConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to query service_config: %w", op, err)
	}

	result := make(model.ConfigMap)
	for _, row := range rows {
		cfg := model.ServiceConfig{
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
func (s *Service) GetByKey(
	ctx context.Context,
	key string,
) (*model.ServiceConfig, error) {
	const op = "serviceconfig.Service.GetByKey"

	row, err := s.queries.GetServiceConfigByKey(ctx, key)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrConfigNotFound
		}
		return nil, fmt.Errorf("%s: failed to get service_config by key %s: %w", op, key, err)
	}

	return &model.ServiceConfig{
		Key:         row.Key,
		Value:       row.Value,
		ValueType:   row.ValueType,
		Description: lo.FromPtr(row.Description),
		UpdatedAt:   row.UpdatedAt.Time,
	}, nil
}

// Upsert inserts or updates a configuration entry.
func (s *Service) Upsert(ctx context.Context, cfg *model.ServiceConfig) error {
	const op = "serviceconfig.Service.Upsert"

	err := s.queries.UpsertServiceConfig(ctx, db.UpsertServiceConfigParams{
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
func (s *Service) GetBusinessConfig(ctx context.Context) (model.BusinessConfig, error) {
	const op = "serviceconfig.Service.GetBusinessConfig"

	configMap, err := s.GetAll(ctx)
	if err != nil {
		return model.DefaultBusinessConfig(), fmt.Errorf("%s: %w", op, err)
	}

	return model.NewBusinessConfigFromMap(configMap), nil
}
