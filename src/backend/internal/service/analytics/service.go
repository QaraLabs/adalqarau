package analytics

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
)

type Repository interface {
	HasData(context.Context) (bool, error)
	RefreshAll(context.Context, serviceconfig.BusinessConfig) error
}

// Service updates analytics materialized aggregates from base tables.
type Service struct {
	repository Repository
}

// NewService creates a new analytics service.
func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

// HasData reports whether any analytics aggregates contain rows.
func (s *Service) HasData(ctx context.Context) (bool, error) {
	if s == nil || s.repository == nil {
		return false, fmt.Errorf("analytics service is not initialized")
	}
	return s.repository.HasData(ctx)
}

// RefreshAll refreshes all analytics aggregate tables in full-refresh mode.
func (s *Service) RefreshAll(ctx context.Context, cfg serviceconfig.BusinessConfig) error {
	if s == nil || s.repository == nil {
		return fmt.Errorf("analytics service is not initialized")
	}
	return s.repository.RefreshAll(ctx, cfg)
}
