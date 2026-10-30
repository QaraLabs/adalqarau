// Package home names the regions and companies the home page and the
// visualizations show, from the procurement facts.
package home

import (
	"context"
	"fmt"

	homemodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/home"
)

type Repository struct {
	queries Queries
}

func NewRepository(queries Queries) *Repository {
	return &Repository{queries: queries}
}

func (r *Repository) ListRegions(ctx context.Context) ([]homemodel.RegionName, error) {
	rows, err := r.queries.ListHomeRegions(ctx)
	if err != nil {
		return nil, fmt.Errorf("home.Repository.ListRegions: %w", err)
	}
	regions := make([]homemodel.RegionName, 0, len(rows))
	for _, row := range rows {
		regions = append(regions, homemodel.RegionName{ID: row.RegionID, Name: row.RegionName})
	}
	return regions, nil
}

func (r *Repository) GetCompanyNames(
	ctx context.Context,
	bins []string,
) (map[string]string, error) {
	const op = "home.Repository.GetCompanyNames"
	if len(bins) == 0 {
		return map[string]string{}, nil
	}
	rows, err := r.queries.ListHomeCompanyNames(ctx, bins)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	names := make(map[string]string, len(rows))
	for _, row := range rows {
		names[row.Bin] = row.Name
	}
	return names, nil
}
