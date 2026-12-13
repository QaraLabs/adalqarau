package analytics

import (
	"context"
	"fmt"
	"slices"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	companyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// companyRiskTrendMonths is how many months before the current one the risk
// trend shows.
const companyRiskTrendMonths = 5

// CompanyRiskReads serves a company's review-priority risk and its monthly
// trend from the published analytics build. The risk orders companies for
// review; it is not a finding.
type CompanyRiskReads struct {
	client *Client
	now    func() time.Time
}

// CompanyRiskReads returns the company risk adapter.
func (c *Client) CompanyRiskReads() *CompanyRiskReads {
	return &CompanyRiskReads{client: c, now: time.Now}
}

// GetCompanyRiskSummary returns the risk of one company over every year
// (year 0) or in one financial year, with the trend of the current month in
// Kazakhstan and the five before it. A caller restricted to some regions sees
// the risk of the company's contracts in those regions.
func (r *CompanyRiskReads) GetCompanyRiskSummary(
	ctx context.Context,
	bin string,
	year int32,
) (*companyindicators.RiskSummary, error) {
	regions, ok := authctx.GetRegions(ctx)
	if !ok {
		return &companyindicators.RiskSummary{}, nil
	}
	scope := scopeOf(regions)
	national := scope.GetAllRegions()
	where := []*analyticsv1.Clause{
		anyOf(condition("bin", analyticsv1.Operator_OPERATOR_IN, textValues(bin)...)),
		anyOf(condition("year", analyticsv1.Operator_OPERATOR_IN, integerValues([]int32{year})...)),
	}

	table, trendTable := "company_regional_risk", "company_regional_risk_trend"
	if national {
		table, trendTable = "company_risk", "company_risk_trend"
	}
	var (
		rows  result
		trend result
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var err error
		// At most one row per region.
		rows, err = r.client.query(gctx, &analyticsv1.QueryRequest{
			Table: table, Scope: scope, Where: where, Page: &analyticsv1.Page{Limit: maxPageSize},
		})
		if err != nil {
			return fmt.Errorf("analytics: company %s risk: %w", bin, err)
		}
		return nil
	})
	g.Go(func() error {
		var err error
		// At most one row per region and month of the window.
		trend, err = r.client.query(gctx, &analyticsv1.QueryRequest{
			Table: trendTable,
			Scope: scope,
			Where: append(slices.Clone(where), anyOf(condition("period", analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL,
				timeValue(trendStart(r.now()))))),
			OrderBy: []*analyticsv1.Order{order("period", false)},
			Page:    &analyticsv1.Page{Limit: maxPageSize},
		})
		if err != nil {
			return fmt.Errorf("analytics: company %s risk trend: %w", bin, err)
		}
		return nil
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}
	summary := &companyindicators.RiskSummary{}
	if national {
		if len(rows.records) > 0 {
			row := rows.records[0]
			summary.RiskScore = int32(row.integer("risk_score"))
			summary.SuspiciousContracts = int32(row.integer("suspicious_contracts_count"))
			summary.HighRiskContracts = int32(row.integer("high_risk_contracts_count"))
			summary.MediumRiskContracts = int32(row.integer("medium_risk_contracts_count"))
			summary.LowRiskContracts = int32(row.integer("low_risk_contracts_count"))
		}
	} else {
		var combined riskParts
		for _, row := range rows.records {
			combined.add(row)
			summary.HighRiskContracts += int32(row.integer("high_count"))
			summary.MediumRiskContracts += int32(row.integer("medium_count"))
			summary.LowRiskContracts += int32(row.integer("low_count"))
		}
		summary.RiskScore = combined.score()
		summary.SuspiciousContracts = int32(combined.contracts)
	}
	if summary.SuspiciousContracts > 0 {
		summary.RiskLevel = companyindicators.CompanyRiskLevel(summary.RiskScore)
	}

	if national {
		for _, row := range trend.records {
			summary.Trend = append(summary.Trend, trendPoint(row.time("period"),
				int32(row.integer("risk_score")), int32(row.integer("contracts_count"))))
		}
		return summary, nil
	}
	byPeriod := make(map[time.Time]*riskParts)
	var periods []time.Time
	for _, row := range trend.records {
		period := *row.time("period")
		parts, seen := byPeriod[period]
		if !seen {
			parts = &riskParts{}
			byPeriod[period] = parts
			periods = append(periods, period)
		}
		parts.add(row)
	}
	slices.SortFunc(periods, func(a, b time.Time) int { return a.Compare(b) })
	for _, period := range periods {
		parts := byPeriod[period]
		summary.Trend = append(summary.Trend, trendPoint(&period, parts.score(), int32(parts.contracts)))
	}
	return summary, nil
}

// riskParts combines the risk of a company in several regions.
type riskParts struct {
	sum, max, contracts int64
}

func (p *riskParts) add(row record) {
	p.sum += row.integer("score_sum")
	p.max = max(p.max, row.integer("score_max"))
	p.contracts += row.integer("contracts_count")
}

// score is round(sum / contracts * 0.6 + max * 0.4) with halves up, in
// integers; 0 without contracts.
func (p *riskParts) score() int32 {
	if p.contracts == 0 {
		return 0
	}
	return int32((12*p.sum + 8*p.max*p.contracts + 10*p.contracts) / (20 * p.contracts))
}

func trendPoint(period *time.Time, score, contracts int32) companyindicators.RiskTrendPoint {
	point := companyindicators.RiskTrendPoint{RiskScore: score, ContractsCount: contracts,
		RiskLevel: companyindicators.CompanyRiskLevel(score)}
	if period != nil {
		point.Period = period.In(calendarZone).Format("2006-01")
	}
	return point
}

// trendStart is the first instant of the month five months before the
// current one in Kazakhstan.
func trendStart(now time.Time) time.Time {
	local := now.In(calendarZone)
	return time.Date(local.Year(), local.Month()-companyRiskTrendMonths, 1, 0, 0, 0, 0, calendarZone)
}
