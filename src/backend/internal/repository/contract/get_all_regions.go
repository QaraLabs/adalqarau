package contract

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (r *Repository) GetAllRegions(ctx context.Context) ([]common.Region, error) {
	rows, err := r.queries.ListRegions(ctx)
	if err != nil {
		return nil, err
	}

	regions := make([]common.Region, 0, len(rows))
	for _, row := range rows {
		regions = append(regions, common.Region{
			RegionID: row.RegionID,
			Values:   row.Values,
		})
	}

	return regions, nil
}
