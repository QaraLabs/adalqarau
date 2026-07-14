package companyindicators

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetCompanyRiskSummary(
	ctx context.Context,
	bin string,
	year int32,
) (*company_indicators.RiskSummary, error) {
	const op = "company_indicators.Repository.GetCompanyRiskSummary"

	if year == 0 {
		if err := r.ensureCompanyRiskViewsPopulated(ctx); err != nil {
			return nil, fmt.Errorf("%s: risk views refresh: %w", op, err)
		}
	}

	if year == 0 {
		summary, err := r.getCachedCompanyRiskSummary(ctx, bin)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		return summary, nil
	}

	summary, err := r.getLiveCompanyRiskSummary(ctx, bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return summary, nil
}

func (r *Repository) getCachedCompanyRiskSummary(
	ctx context.Context,
	bin string,
) (*company_indicators.RiskSummary, error) {
	const op = "company_indicators.Repository.getCachedCompanyRiskSummary"

	summary := &company_indicators.RiskSummary{}

	row, err := r.queries.GetCachedCompanyRiskSummary(ctx, bin)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	} else if err == nil {
		applyCachedRiskSummaryRow(summary, row)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: summary: %w", op, err)
	}

	summary.RiskLevel = riskLevelForCompanyScore(summary.RiskScore)

	trendRows, err := r.queries.ListCachedCompanyRiskTrend(ctx, bin)
	if err != nil {
		return nil, fmt.Errorf("%s: trend: %w", op, err)
	}
	for _, row := range trendRows {
		point := company_indicators.RiskTrendPoint{
			Period:         row.Period,
			RiskScore:      row.RiskScore,
			ContractsCount: row.ContractsCount,
		}
		point.RiskLevel = riskLevelForCompanyScore(point.RiskScore)
		summary.Trend = append(summary.Trend, point)
	}

	return summary, nil
}

func (r *Repository) getLiveCompanyRiskSummary(
	ctx context.Context,
	bin string,
	year int32,
) (*company_indicators.RiskSummary, error) {
	const op = "company_indicators.Repository.getLiveCompanyRiskSummary"

	summary := &company_indicators.RiskSummary{}

	row, err := r.queries.GetLiveCompanyRiskSummary(ctx, db.GetLiveCompanyRiskSummaryParams{
		HighRiskThreshold:   companyRiskHighThreshold,
		MediumRiskThreshold: companyRiskMediumThreshold,
		Bin:                 bin,
		Year:                year,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: summary: %w", op, err)
	}
	applyLiveRiskSummaryRow(summary, row)

	summary.RiskLevel = riskLevelForCompanyScore(summary.RiskScore)

	rows, err := r.queries.ListLiveCompanyRiskTrend(ctx, db.ListLiveCompanyRiskTrendParams{
		Bin:             bin,
		Year:            year,
		RiskTrendWindow: companyRiskTrendWindow,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: trend: %w", op, err)
	}

	for _, row := range rows {
		point := company_indicators.RiskTrendPoint{
			Period:         row.Period,
			RiskScore:      row.RiskScore,
			ContractsCount: row.ContractsCount,
		}
		point.RiskLevel = riskLevelForCompanyScore(point.RiskScore)
		summary.Trend = append(summary.Trend, point)
	}

	return summary, nil
}

func applyCachedRiskSummaryRow(
	summary *company_indicators.RiskSummary,
	row db.GetCachedCompanyRiskSummaryRow,
) {
	summary.RiskScore = row.RiskScore
	summary.SuspiciousContracts = row.SuspiciousContractsCount
	summary.HighRiskContracts = row.HighRiskContractsCount
	summary.MediumRiskContracts = row.MediumRiskContractsCount
	summary.LowRiskContracts = row.LowRiskContractsCount
}

func applyLiveRiskSummaryRow(
	summary *company_indicators.RiskSummary,
	row db.GetLiveCompanyRiskSummaryRow,
) {
	summary.RiskScore = row.RiskScore
	summary.SuspiciousContracts = row.SuspiciousContractsCount
	summary.HighRiskContracts = row.HighRiskContractsCount
	summary.MediumRiskContracts = row.MediumRiskContractsCount
	summary.LowRiskContracts = row.LowRiskContractsCount
}

func riskLevelForCompanyScore(score int32) string {
	switch {
	case score >= companyRiskHighThreshold:
		return riskLevelHigh
	case score >= companyRiskMediumThreshold:
		return riskLevelMedium
	default:
		return riskLevelLow
	}
}
