package contract

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
)

func (r *Repository) GetAllRegions(ctx context.Context) ([]common.Region, error) {
	const op = "contract.Repository.GetAllRegions"

	rows, err := r.queries.ListRegions(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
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
