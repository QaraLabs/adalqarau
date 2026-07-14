package home

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

type CompanyGraphEdge struct {
	SourceBIN          string
	TargetBIN          string
	Count              int64
	CustomerPercentage float64
	SupplierPercentage float64
	MaxPercentage      float64
	RegionID           int32
	Status             int32
	IndicatorID        int64
}

type CompanyGraphFilter struct {
	Year          *int32
	Regions       region.Regions
	MinEdgeWeight int32
	MinPercentage float64
	MaxEdges      int32
	FocusBIN      string
}

const percentageDivisor = 100.0

func (r *Repository) GetPartnershipGraphEdges(
	ctx context.Context,
	filter CompanyGraphFilter,
) ([]CompanyGraphEdge, error) {
	const op = "home.Repository.GetPartnershipGraphEdges"
	if filter.Year == nil {
		return nil, fmt.Errorf("%s: year is required", op)
	}

	rows, err := r.queries.ListHomePartnershipGraphEdges(
		ctx,
		db.ListHomePartnershipGraphEdgesParams{
			Year: *filter.Year, MinEdgeWeight: filter.MinEdgeWeight,
			MinPercentageFraction: filter.MinPercentage / percentageDivisor,
			RegionIds:             filter.Regions.ToInt32s(), FocusBin: filter.FocusBIN,
			MaxEdges: filter.MaxEdges,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	edges := make([]CompanyGraphEdge, 0, len(rows))
	for _, row := range rows {
		edges = append(edges, CompanyGraphEdge{
			SourceBIN: row.SourceBin, TargetBIN: row.TargetBin, Count: row.EdgeCount,
			CustomerPercentage: row.CustomerPercentage * percentageDivisor,
			SupplierPercentage: row.SupplierPercentage * percentageDivisor,
			RegionID:           row.RegionID, Status: row.Status, IndicatorID: row.IndicatorID,
		})
	}
	return edges, nil
}

func (r *Repository) GetJointBiddersGraphEdges(
	ctx context.Context,
	filter CompanyGraphFilter,
) ([]CompanyGraphEdge, error) {
	const op = "home.Repository.GetJointBiddersGraphEdges"
	if filter.Year == nil {
		return nil, fmt.Errorf("%s: year is required", op)
	}

	rows, err := r.queries.ListHomeJointBiddersGraphEdges(
		ctx,
		db.ListHomeJointBiddersGraphEdgesParams{
			Year: *filter.Year, MinEdgeWeight: filter.MinEdgeWeight,
			MinPercentage: filter.MinPercentage, RegionIds: filter.Regions.ToInt32s(),
			FocusBin: filter.FocusBIN, MaxEdges: filter.MaxEdges,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	edges := make([]CompanyGraphEdge, 0, len(rows))
	for _, row := range rows {
		edges = append(edges, CompanyGraphEdge{
			SourceBIN: row.SourceBin, TargetBIN: row.TargetBin, Count: row.EdgeCount,
			CustomerPercentage: row.CustomerPercentage,
			SupplierPercentage: row.SupplierPercentage,
			RegionID:           row.RegionID, Status: row.Status, IndicatorID: row.IndicatorID,
		})
	}
	return edges, nil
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
