package serviceconfig

import (
	"context"
	"errors"
	"fmt"

	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
)

var ErrConfigNotFound = model.ErrConfigNotFound

type Repository interface {
	GetAll(ctx context.Context) (model.ConfigMap, error)
	GetByKey(ctx context.Context, key string) (*model.ServiceConfig, error)
	Upsert(ctx context.Context, cfg *model.ServiceConfig) error
}

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) GetAll(ctx context.Context) (model.ConfigMap, error) {
	configs, err := s.repository.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get all service config: %w", err)
	}
	return configs, nil
}

func (s *Service) GetByKey(ctx context.Context, key string) (*model.ServiceConfig, error) {
	config, err := s.repository.GetByKey(ctx, key)
	if err != nil {
		if errors.Is(err, ErrConfigNotFound) {
			return nil, ErrConfigNotFound
		}
		return nil, fmt.Errorf("get service config %q: %w", key, err)
	}
	return config, nil
}

func (s *Service) Upsert(ctx context.Context, cfg *model.ServiceConfig) error {
	if err := s.repository.Upsert(ctx, cfg); err != nil {
		return fmt.Errorf("upsert service config %q: %w", cfg.Key, err)
	}
	return nil
}

func (s *Service) GetBusinessConfig(ctx context.Context) (model.BusinessConfig, error) {
	configMap, err := s.GetAll(ctx)
	if err != nil {
		return model.DefaultBusinessConfig(), fmt.Errorf("get business config: %w", err)
	}
	config, err := model.NewBusinessConfigFromMap(configMap)
	if err != nil {
		return model.BusinessConfig{}, fmt.Errorf("get business config: %w", err)
	}
	return config, nil
}
