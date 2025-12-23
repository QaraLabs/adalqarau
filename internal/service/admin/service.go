package admin

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/repository/admin"
)

type Service struct {
	repo *admin.Repository
}

func NewService(repo *admin.Repository) *Service {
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
