package admin

import (
	"context"

	adminrepo "github.com/DACA-Project/daca/src/backend/internal/repository/admin"
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"

// Repository defines the interface for admin data access.
type Repository interface {
	GetTableStats(ctx context.Context) ([]adminrepo.TableStats, error)
	GetRecentUserActions(
		ctx context.Context,
		filter adminrepo.UserActionsFilter,
	) ([]adminrepo.UserAction, int64, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// TableStats represents statistics for a database table.
type TableStats struct {
	Name     string
	RowCount int64
}

// GetTableStats returns row counts for all database tables.
func (s *Service) GetTableStats(ctx context.Context) ([]TableStats, error) {
	repoStats, err := s.repo.GetTableStats(ctx)
	if err != nil {
		return nil, err
	}

	stats := make([]TableStats, len(repoStats))
	for i, rs := range repoStats {
		stats[i] = TableStats{
			Name:     rs.Name,
			RowCount: rs.RowCount,
		}
	}

	return stats, nil
}
