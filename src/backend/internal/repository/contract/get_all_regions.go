package contract

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"

	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repository) GetAllRegions(ctx context.Context) ([]common.Region, error) {
	query := `SELECT region_id, values FROM regions`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var regions []common.Region
	for rows.Next() {
		var region common.Region
		var valuesArray pgtype.Array[string]

		if err = rows.Scan(&region.RegionID, &valuesArray); err != nil {
			return nil, err
		}

		if valuesArray.Valid {
			region.Values = valuesArray.Elements
		} else {
			region.Values = nil
		}

		regions = append(regions, region)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return regions, nil
}
