package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repository) GetAllRegions(ctx context.Context) ([]models.Region, error) {
	query := `SELECT region_id, values FROM regions`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var regions []models.Region
	for rows.Next() {
		var region models.Region
		var valuesArray pgtype.Array[string]

		if err := rows.Scan(&region.RegionID, &valuesArray); err != nil {
			return nil, err
		}

		if valuesArray.Valid {
			region.Values = valuesArray.Elements
		} else {
			region.Values = nil
		}

		regions = append(regions, region)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return regions, nil
}
