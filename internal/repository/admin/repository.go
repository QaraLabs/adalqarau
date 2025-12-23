package admin

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/tools/database"
)

type Repository struct {
	pool database.DBPool
}

func NewRepository(pool database.DBPool) *Repository {
	return &Repository{pool: pool}
}

// TableStats represents statistics for a database table.
type TableStats struct {
	Name     string
	RowCount int64
}

// GetTableStats returns row counts for all database tables.
func (r *Repository) GetTableStats(ctx context.Context) ([]TableStats, error) {
	query := `
		SELECT
			relname AS table_name,
			n_live_tup AS row_count
		FROM pg_stat_user_tables
		ORDER BY relname
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query table stats: %w", err)
	}
	defer rows.Close()

	var stats []TableStats
	for rows.Next() {
		var s TableStats
		if scanErr := rows.Scan(&s.Name, &s.RowCount); scanErr != nil {
			return nil, fmt.Errorf("scan table stats: %w", scanErr)
		}
		stats = append(stats, s)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("iterate table stats: %w", rowsErr)
	}

	return stats, nil
}
