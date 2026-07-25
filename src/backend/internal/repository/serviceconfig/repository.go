package serviceconfig

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"
)

var ErrNotFound = model.ErrConfigNotFound

type Queries interface {
	GetServiceConfigByKey(ctx context.Context, key string) (db.ServiceConfig, error)
	ListServiceConfig(ctx context.Context) ([]db.ServiceConfig, error)
	UpsertServiceConfig(ctx context.Context, arg db.UpsertServiceConfigParams) error
}

type Repository struct {
	queries Queries
}

func NewRepository(queries Queries) *Repository {
	return &Repository{queries: queries}
}

func (r *Repository) GetAll(ctx context.Context) (model.ConfigMap, error) {
	rows, err := r.queries.ListServiceConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("list service config: %w", err)
	}

	result := make(model.ConfigMap, len(rows))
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

func (r *Repository) GetByKey(ctx context.Context, key string) (*model.ServiceConfig, error) {
	row, err := r.queries.GetServiceConfigByKey(ctx, key)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get service config %q: %w", key, err)
	}

	return &model.ServiceConfig{
		Key:         row.Key,
		Value:       row.Value,
		ValueType:   row.ValueType,
		Description: lo.FromPtr(row.Description),
		UpdatedAt:   row.UpdatedAt.Time,
	}, nil
}

func (r *Repository) Upsert(ctx context.Context, cfg *model.ServiceConfig) error {
	err := r.queries.UpsertServiceConfig(ctx, db.UpsertServiceConfigParams{
		Key:         cfg.Key,
		Value:       cfg.Value,
		ValueType:   cfg.ValueType,
		Description: &cfg.Description,
	})
	if err != nil {
		return fmt.Errorf("upsert service config %q: %w", cfg.Key, err)
	}
	return nil
}
