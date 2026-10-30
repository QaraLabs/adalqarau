// Package home names the regions the home page and the visualizations show.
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
