package companyindicators

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
)

// SearchCompaniesResult contains the search results and total count.
type SearchCompaniesResult struct {
	Companies  []company_indicators.CompanyWithIndicatorCounts
	TotalCount int32
}

// SearchCompanies searches for companies by BIN prefix or name (fuzzy search)
// and returns them sorted by indicator count. If query is empty, returns top companies.
// Uses pre-computed cache table analytics_company_indicator_counts for fast lookups.
func (r *Repository) SearchCompanies(
	ctx context.Context,
	query string,
	excludedIndicators []pbshared.SortIndicator,
	sortBy int32,
	limit, offset uint64,
) (*SearchCompaniesResult, error) {
	const op = "company_indicators.Repository.SearchCompanies"

	// Determine if query is BIN (numeric) or name search (empty = no filter)
	isBinSearch := query != "" && isNumericQuery(query)

	// Build excluded indicators set for filtering in SQL
	excludedSet := make(map[pbshared.SortIndicator]bool)
	for _, ind := range excludedIndicators {
		excludedSet[ind] = true
	}

	// Build the SQL query based on search type
	sql, args := r.buildCachedSearchQuery(query, isBinSearch, excludedSet, sortBy, limit, offset)

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: query: %w", op, err)
	}
	defer rows.Close()

	var companies []company_indicators.CompanyWithIndicatorCounts
	var totalCount int32

	for rows.Next() {
		var c company_indicators.CompanyWithIndicatorCounts
		err = rows.Scan(
			&c.BIN,
			&c.NameRu,
			&c.FullNameRu,
			&c.NameKk,
			&c.FullNameKk,
			&c.PID,
			&c.RiskScore,
			&c.RiskLevel,
			&c.ContractSumIncrease,
			&c.PartnershipIntensity,
			&c.AcceleratedPayments,
			&c.SuperDumping,
			&c.MinimalDumping,
			&c.JointBidders,
			&c.AnomalousPrices,
			&c.ContractFragmentation,
			&c.TotalCount,
			&totalCount,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: scan: %w", op, err)
		}
		companies = append(companies, c)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: rows: %w", op, err)
	}

	return &SearchCompaniesResult{
		Companies:  companies,
		TotalCount: totalCount,
	}, nil
}

// isNumericQuery checks if the query consists only of digits (BIN search).
func isNumericQuery(query string) bool {
	for _, r := range query {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return len(query) > 0
}

// buildCachedSearchQuery constructs the SQL query using the pre-computed cache table.
func (r *Repository) buildCachedSearchQuery(
	query string,
	isBinSearch bool,
	excludedSet map[pbshared.SortIndicator]bool,
	sortBy int32,
	limit, offset uint64,
) (string, []interface{}) {
	// Build total count expression based on exclusions
	totalExpr := buildTotalExpression(excludedSet)
	if isBinSearch && len(query) == 12 {
		havingExpr := totalExpr
		if havingExpr == "0" {
			havingExpr = "1"
		}

		sql := fmt.Sprintf(`
SELECT
	    c.bin,
	    c.name_ru,
	    COALESCE(c.full_name_ru, '') AS full_name_ru,
	    COALESCE(c.name_kk, '') AS name_kk,
	    COALESCE(c.full_name_kk, '') AS full_name_kk,
	    c.pid,
    COALESCE(cr.risk_score, 0) AS risk_score,
    CASE
        WHEN COALESCE(cr.risk_score, 0) >= 66 THEN 'high'
        WHEN COALESCE(cr.risk_score, 0) >= 31 THEN 'medium'
        ELSE 'low'
    END AS risk_level,
    COALESCE(ic.contract_sum_increase, 0) AS contract_sum_increase,
    COALESCE(ic.partnership_intensity, 0) AS partnership_intensity,
    COALESCE(ic.accelerated_payments, 0) AS accelerated_payments,
    COALESCE(ic.super_dumping, 0) AS super_dumping,
    COALESCE(ic.minimal_dumping, 0) AS minimal_dumping,
    COALESCE(ic.joint_bidders, 0) AS joint_bidders,
    COALESCE(ic.anomalous_prices, 0) AS anomalous_prices,
    COALESCE(ic.contract_fragmentation, 0) AS contract_fragmentation,
    (%s) AS total_count,
    COUNT(*) OVER()::int AS result_count
FROM analytics_company_indicator_counts ic
INNER JOIN company c ON c.bin = ic.bin
LEFT JOIN mv_company_risk cr ON cr.company_bin = ic.bin
WHERE ic.bin = $1
  AND (%s) > 0
LIMIT $2 OFFSET $3
`, totalExpr, havingExpr)

		return sql, []interface{}{query, limit, offset}
	}

	if query == "" {
		return buildTopCompaniesQuery(totalExpr, sortBy), []interface{}{limit, offset}
	}

	var whereClause string
	var args []interface{}
	argIdx := 1

	// Handle search filter (empty query = no filter, returns all companies)
	switch {
	case query == "":
		whereClause = "TRUE"
	case isBinSearch:
		escapedQuery := strings.ReplaceAll(query, "%", "\\%")
		escapedQuery = strings.ReplaceAll(escapedQuery, "_", "\\_")
		whereClause = fmt.Sprintf("c.bin LIKE $%d", argIdx)
		args = append(args, escapedQuery+"%")
		argIdx++
	default:
		whereClause = fmt.Sprintf(
			"(to_tsvector('russian', c.name_ru || ' ' || COALESCE(c.full_name_ru, '')) @@ plainto_tsquery('russian', $%d) OR c.name_kk ILIKE '%%' || $%d || '%%' OR COALESCE(c.full_name_kk, '') ILIKE '%%' || $%d || '%%')",
			argIdx,
			argIdx,
			argIdx,
		)
		args = append(args, query)
		argIdx++
	}

	// Add HAVING filter to exclude companies with 0 total count after exclusions
	havingExpr := totalExpr
	if havingExpr == "0" {
		havingExpr = "1" // If all excluded, no results
	}

	args = append(args, limit, offset)
	limitParam := fmt.Sprintf("$%d", argIdx)
	offsetParam := fmt.Sprintf("$%d", argIdx+1)

	orderBy := "mc.total_count DESC, COALESCE(mc.risk_score, 0) DESC, mc.name_ru ASC"
	if sortBy == 2 {
		orderBy = "COALESCE(mc.risk_score, 0) DESC, mc.total_count DESC, mc.name_ru ASC"
	}

	sql := fmt.Sprintf(`
WITH matched_companies AS (
    SELECT
	        c.bin,
	        c.name_ru,
	        COALESCE(c.full_name_ru, '') AS full_name_ru,
	        COALESCE(c.name_kk, '') AS name_kk,
	        COALESCE(c.full_name_kk, '') AS full_name_kk,
	        c.pid,
        COALESCE(cr.risk_score, 0) AS risk_score,
        CASE
            WHEN COALESCE(cr.risk_score, 0) >= 66 THEN 'high'
            WHEN COALESCE(cr.risk_score, 0) >= 31 THEN 'medium'
            ELSE 'low'
        END AS risk_level,
        COALESCE(ic.contract_sum_increase, 0) AS contract_sum_increase,
        COALESCE(ic.partnership_intensity, 0) AS partnership_intensity,
        COALESCE(ic.accelerated_payments, 0) AS accelerated_payments,
        COALESCE(ic.super_dumping, 0) AS super_dumping,
        COALESCE(ic.minimal_dumping, 0) AS minimal_dumping,
        COALESCE(ic.joint_bidders, 0) AS joint_bidders,
        COALESCE(ic.anomalous_prices, 0) AS anomalous_prices,
        COALESCE(ic.contract_fragmentation, 0) AS contract_fragmentation,
        (%s) AS total_count
    FROM company c
    INNER JOIN analytics_company_indicator_counts ic ON c.bin = ic.bin
    LEFT JOIN mv_company_risk cr ON cr.company_bin = c.bin
    WHERE %s
      AND (%s) > 0
),
total AS (
    SELECT COUNT(*) AS cnt FROM matched_companies
)
SELECT
    mc.bin,
	    mc.name_ru,
	    mc.full_name_ru,
	    mc.name_kk,
	    mc.full_name_kk,
	    mc.pid,
    mc.risk_score,
    mc.risk_level,
    mc.contract_sum_increase,
    mc.partnership_intensity,
    mc.accelerated_payments,
    mc.super_dumping,
    mc.minimal_dumping,
    mc.joint_bidders,
    mc.anomalous_prices,
    mc.contract_fragmentation,
    mc.total_count,
    t.cnt::int AS total_count
FROM matched_companies mc, total t
ORDER BY %s
LIMIT %s OFFSET %s
`,
		totalExpr,
		whereClause,
		havingExpr,
		orderBy,
		limitParam, offsetParam)

	return sql, args
}

func buildTopCompaniesQuery(totalExpr string, sortBy int32) string {
	havingExpr := totalExpr
	if havingExpr == "0" {
		havingExpr = "1"
	}

	if sortBy == 2 {
		return fmt.Sprintf(`
WITH page AS (
    SELECT
        ic.bin,
        COALESCE(cr.risk_score, 0) AS risk_score,
        COALESCE(ic.contract_sum_increase, 0) AS contract_sum_increase,
        COALESCE(ic.partnership_intensity, 0) AS partnership_intensity,
        COALESCE(ic.accelerated_payments, 0) AS accelerated_payments,
        COALESCE(ic.super_dumping, 0) AS super_dumping,
        COALESCE(ic.minimal_dumping, 0) AS minimal_dumping,
        COALESCE(ic.joint_bidders, 0) AS joint_bidders,
        COALESCE(ic.anomalous_prices, 0) AS anomalous_prices,
        COALESCE(ic.contract_fragmentation, 0) AS contract_fragmentation,
        (%s) AS total_count
    FROM analytics_company_indicator_counts ic
    LEFT JOIN mv_company_risk cr ON cr.company_bin = ic.bin
    WHERE (%s) > 0
    ORDER BY COALESCE(cr.risk_score, 0) DESC, (%s) DESC, ic.bin ASC
    LIMIT $1 OFFSET $2
), total AS (
    SELECT COUNT(*)::int AS cnt
    FROM analytics_company_indicator_counts ic
    WHERE (%s) > 0
)
SELECT
	    c.bin,
	    c.name_ru,
	    COALESCE(c.full_name_ru, '') AS full_name_ru,
	    COALESCE(c.name_kk, '') AS name_kk,
	    COALESCE(c.full_name_kk, '') AS full_name_kk,
	    c.pid,
    p.risk_score,
    CASE
        WHEN p.risk_score >= 66 THEN 'high'
        WHEN p.risk_score >= 31 THEN 'medium'
        ELSE 'low'
    END AS risk_level,
    p.contract_sum_increase,
    p.partnership_intensity,
    p.accelerated_payments,
    p.super_dumping,
    p.minimal_dumping,
    p.joint_bidders,
    p.anomalous_prices,
    p.contract_fragmentation,
    p.total_count,
    t.cnt AS total_count
FROM page p
INNER JOIN company c ON c.bin = p.bin
CROSS JOIN total t
ORDER BY p.risk_score DESC, p.total_count DESC, c.name_ru ASC
`, totalExpr, havingExpr, totalExpr, havingExpr)
	}

	return fmt.Sprintf(`
WITH page AS (
    SELECT
        ic.bin,
        COALESCE(ic.contract_sum_increase, 0) AS contract_sum_increase,
        COALESCE(ic.partnership_intensity, 0) AS partnership_intensity,
        COALESCE(ic.accelerated_payments, 0) AS accelerated_payments,
        COALESCE(ic.super_dumping, 0) AS super_dumping,
        COALESCE(ic.minimal_dumping, 0) AS minimal_dumping,
        COALESCE(ic.joint_bidders, 0) AS joint_bidders,
        COALESCE(ic.anomalous_prices, 0) AS anomalous_prices,
        COALESCE(ic.contract_fragmentation, 0) AS contract_fragmentation,
        (%s) AS total_count
    FROM analytics_company_indicator_counts ic
    WHERE (%s) > 0
    ORDER BY (%s) DESC, ic.bin ASC
    LIMIT $1 OFFSET $2
), total AS (
    SELECT COUNT(*)::int AS cnt
    FROM analytics_company_indicator_counts ic
    WHERE (%s) > 0
)
SELECT
	    c.bin,
	    c.name_ru,
	    COALESCE(c.full_name_ru, '') AS full_name_ru,
	    COALESCE(c.name_kk, '') AS name_kk,
	    COALESCE(c.full_name_kk, '') AS full_name_kk,
	    c.pid,
    COALESCE(cr.risk_score, 0) AS risk_score,
    CASE
        WHEN COALESCE(cr.risk_score, 0) >= 66 THEN 'high'
        WHEN COALESCE(cr.risk_score, 0) >= 31 THEN 'medium'
        ELSE 'low'
    END AS risk_level,
    p.contract_sum_increase,
    p.partnership_intensity,
    p.accelerated_payments,
    p.super_dumping,
    p.minimal_dumping,
    p.joint_bidders,
    p.anomalous_prices,
    p.contract_fragmentation,
    p.total_count,
    t.cnt AS total_count
FROM page p
INNER JOIN company c ON c.bin = p.bin
LEFT JOIN mv_company_risk cr ON cr.company_bin = p.bin
CROSS JOIN total t
ORDER BY p.total_count DESC, COALESCE(cr.risk_score, 0) DESC, c.name_ru ASC
`, totalExpr, havingExpr, totalExpr, havingExpr)
}

// buildTotalExpression creates SQL expression for total count based on excluded indicators.
func buildTotalExpression(excludedSet map[pbshared.SortIndicator]bool) string {
	var terms []string

	if !excludedSet[pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE] {
		terms = append(terms, "COALESCE(ic.contract_sum_increase, 0)")
	}
	if !excludedSet[pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY] {
		terms = append(terms, "COALESCE(ic.partnership_intensity, 0)")
	}
	if !excludedSet[pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS] {
		terms = append(terms, "COALESCE(ic.accelerated_payments, 0)")
	}
	if !excludedSet[pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING] {
		terms = append(terms, "COALESCE(ic.super_dumping, 0)")
	}
	if !excludedSet[pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING] {
		terms = append(terms, "COALESCE(ic.minimal_dumping, 0)")
	}
	if !excludedSet[pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS] {
		terms = append(terms, "COALESCE(ic.joint_bidders, 0)")
	}
	if !excludedSet[pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES] {
		terms = append(terms, "COALESCE(ic.anomalous_prices, 0)")
	}
	if !excludedSet[pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION] {
		terms = append(terms, "COALESCE(ic.contract_fragmentation, 0)")
	}

	if len(terms) == 0 {
		return "0"
	}

	return strings.Join(terms, " + ")
}
