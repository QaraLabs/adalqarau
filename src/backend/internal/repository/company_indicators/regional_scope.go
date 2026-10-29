package companyindicators

import (
	"context"
	"fmt"
	"slices"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	contextinfo "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

// Missing scope is denied; an explicitly assigned empty scope retains the
// authenticated global-access policy used by individual indicator endpoints.
func companyHasAllRegions(ctx context.Context) bool {
	regions, ok := contextinfo.GetRegions(ctx)
	if !ok {
		return false
	}
	_, all := regions.AccessFilterInt32s()
	return all
}
func companyRegionIDs(ctx context.Context) []int32 {
	regions, ok := contextinfo.GetRegions(ctx)
	if !ok {
		return []int32{}
	}
	ids, _ := regions.AccessFilterInt32s()
	slices.Sort(ids)
	return slices.Compact(ids)
}

func (r *Repository) regionalCompanyIndicatorCounts(ctx context.Context, bin string) (companyIndicatorCountsRow, []companyIndicatorCountsRow, error) {
	rows, err := r.queries.ListRegionalCompanyIndicatorCounts(ctx, db.ListRegionalCompanyIndicatorCountsParams{Bin: bin, RegionIds: companyRegionIDs(ctx)})
	if err != nil {
		return companyIndicatorCountsRow{}, nil, err
	}
	byYear := make(map[int32]companyIndicatorCountsRow)
	for _, value := range rows {
		row := byYear[value.Year]
		row.Year = value.Year
		if !row.AddSignals(value.Indicator, value.Count) {
			continue
		}
		byYear[value.Year] = row
	}
	result := make([]companyIndicatorCountsRow, 0, len(byYear))
	for year, row := range byYear {
		if year >= 0 {
			result = append(result, row)
		}
	}
	slices.SortFunc(result, func(a, b companyIndicatorCountsRow) int { return int(b.Year - a.Year) })
	return byYear[-1], result, nil
}
func (r *Repository) regionalCompanyRisk(ctx context.Context, bin string, year int32) (*model.RiskSummary, error) {
	row, err := r.queries.GetRegionalCompanyRiskSummary(ctx, db.GetRegionalCompanyRiskSummaryParams{Bin: bin, Year: year, RegionIds: companyRegionIDs(ctx)})
	if err != nil {
		return nil, fmt.Errorf("regional company risk: %w", err)
	}
	result := &model.RiskSummary{RiskScore: row.RiskScore, SuspiciousContracts: row.SuspiciousContractsCount, HighRiskContracts: row.HighRiskContractsCount, MediumRiskContracts: row.MediumRiskContractsCount, LowRiskContracts: row.LowRiskContractsCount}
	if result.SuspiciousContracts > 0 {
		result.RiskLevel = model.CompanyRiskLevel(result.RiskScore)
	}
	trend, err := r.queries.ListRegionalCompanyRiskTrend(ctx, db.ListRegionalCompanyRiskTrendParams{Bin: bin, Year: year, RegionIds: companyRegionIDs(ctx), RiskTrendWindow: companyRiskTrendWindow})
	if err != nil {
		return nil, fmt.Errorf("regional company risk trend: %w", err)
	}
	for _, point := range trend {
		result.Trend = append(result.Trend, model.RiskTrendPoint{Period: point.Period, RiskScore: point.RiskScore, RiskLevel: model.CompanyRiskLevel(point.RiskScore), ContractsCount: point.ContractsCount})
	}
	return result, nil
}
