package companyindicators

import (
	"context"
	"errors"
	"fmt"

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

	err := r.pool.QueryRow(ctx, `
		SELECT
			risk_score,
			suspicious_contracts_count,
			high_risk_contracts_count,
			medium_risk_contracts_count,
			low_risk_contracts_count
		FROM mv_company_risk
		WHERE company_bin = $1
	`, bin).Scan(
		&summary.RiskScore,
		&summary.SuspiciousContracts,
		&summary.HighRiskContracts,
		&summary.MediumRiskContracts,
		&summary.LowRiskContracts,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: summary: %w", op, err)
	}

	summary.RiskLevel = riskLevelForCompanyScore(summary.RiskScore)

	rows, err := r.pool.Query(ctx, `
		SELECT period, risk_score, contracts_count
		FROM mv_company_risk_trend
		WHERE company_bin = $1
		ORDER BY period
	`, bin)
	if err != nil {
		return nil, fmt.Errorf("%s: trend: %w", op, err)
	}
	defer rows.Close()

	for rows.Next() {
		var point company_indicators.RiskTrendPoint
		if err = rows.Scan(&point.Period, &point.RiskScore, &point.ContractsCount); err != nil {
			return nil, fmt.Errorf("%s: trend scan: %w", op, err)
		}
		point.RiskLevel = riskLevelForCompanyScore(point.RiskScore)
		summary.Trend = append(summary.Trend, point)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: trend rows: %w", op, err)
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

	err := r.pool.QueryRow(ctx, `
		WITH relevant_contracts AS (
			SELECT DISTINCT scs.contract_id, scs.score
			FROM suspicious_contract_scores scs
			INNER JOIN contracts c ON c.id = scs.contract_id
			WHERE (c.customer_bin = $1 OR c.supplier_bin = $1)
				AND ($2 = 0 OR c.fin_year = $2)
		)
		SELECT
			COALESCE(
				LEAST(100, GREATEST(0, ROUND(AVG(score) * 0.6 + MAX(score) * 0.4))),
				0
			)::int AS risk_score,
			COUNT(*)::int AS suspicious_contracts_count,
			COUNT(*) FILTER (WHERE score >= 66)::int AS high_risk_contracts_count,
			COUNT(*) FILTER (WHERE score >= 31 AND score < 66)::int AS medium_risk_contracts_count,
			COUNT(*) FILTER (WHERE score < 31)::int AS low_risk_contracts_count
		FROM relevant_contracts
	`, bin, year).Scan(
		&summary.RiskScore,
		&summary.SuspiciousContracts,
		&summary.HighRiskContracts,
		&summary.MediumRiskContracts,
		&summary.LowRiskContracts,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: summary: %w", op, err)
	}

	summary.RiskLevel = riskLevelForCompanyScore(summary.RiskScore)

	rows, err := r.pool.Query(ctx, `
		SELECT
			TO_CHAR(DATE_TRUNC('month', sch.calculated_at), 'YYYY-MM') AS period,
			COALESCE(
				LEAST(100, GREATEST(0, ROUND(AVG(sch.score) * 0.6 + MAX(sch.score) * 0.4))),
				0
			)::int AS risk_score,
			COUNT(DISTINCT sch.contract_id)::int AS contracts_count
		FROM suspicious_contract_score_history sch
		INNER JOIN contracts c ON c.id = sch.contract_id
		WHERE (c.customer_bin = $1 OR c.supplier_bin = $1)
			AND ($2 = 0 OR c.fin_year = $2)
			AND sch.calculated_at >= DATE_TRUNC('month', NOW()) - INTERVAL '5 months'
		GROUP BY DATE_TRUNC('month', sch.calculated_at)
		ORDER BY DATE_TRUNC('month', sch.calculated_at)
	`, bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: trend: %w", op, err)
	}
	defer rows.Close()

	for rows.Next() {
		var point company_indicators.RiskTrendPoint
		if err = rows.Scan(&point.Period, &point.RiskScore, &point.ContractsCount); err != nil {
			return nil, fmt.Errorf("%s: trend scan: %w", op, err)
		}
		point.RiskLevel = riskLevelForCompanyScore(point.RiskScore)
		summary.Trend = append(summary.Trend, point)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: trend rows: %w", op, err)
	}

	return summary, nil
}

func riskLevelForCompanyScore(score int32) string {
	switch {
	case score >= 66:
		return "high"
	case score >= 31:
		return "medium"
	default:
		return "low"
	}
}
