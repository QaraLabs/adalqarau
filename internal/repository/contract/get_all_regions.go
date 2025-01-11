package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/lib/pq"
)

func (r *Repository) GetAllRegions(ctx context.Context) ([]models.Region, error) {
	var regions []models.Region
	query := `SELECT region_id, values FROM regions`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var region models.Region
		if err := rows.Scan(&region.RegionID, pq.Array(&region.Values)); err != nil {
			return nil, err
		}
		regions = append(regions, region)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return regions, nil
}
