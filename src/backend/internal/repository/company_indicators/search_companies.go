package company_indicators

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/DACA-Project/daca/src/backend/internal/model/company_indicators"
	pbshared "github.com/DACA-Project/daca/src/backend/internal/pb/shared/v1"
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
	const op = "Repository.SearchCompanies"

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

	var whereClause string
	var args []interface{}
	argIdx := 1

	// Handle search filter (empty query = no filter, returns all companies)
	if query == "" {
		// No search filter - return all companies with indicators
		whereClause = "TRUE"
	} else {
		// Escape special characters for LIKE patterns
		escapedQuery := strings.ReplaceAll(query, "%", "\\%")
		escapedQuery = strings.ReplaceAll(escapedQuery, "_", "\\_")

		if isBinSearch {
			// BIN prefix search
			whereClause = fmt.Sprintf("c.bin LIKE $%d", argIdx)
			args = append(args, escapedQuery+"%")
			argIdx++
		} else {
			// Name fuzzy search using trigram index
			whereClause = fmt.Sprintf("(c.name_ru ILIKE $%d OR c.full_name_ru ILIKE $%d)", argIdx, argIdx)
			args = append(args, "%"+escapedQuery+"%")
			argIdx++
		}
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
WITH company_risk AS (
    SELECT
        company_bin,
        LEAST(
            100,
            GREATEST(
                0,
                ROUND(AVG(score) * 0.6 + MAX(score) * 0.4)
            )
        )::int AS risk_score
    FROM (
        SELECT c.customer_bin AS company_bin, scs.score
        FROM suspicious_contract_scores scs
        INNER JOIN contracts c ON c.id = scs.contract_id
        WHERE c.customer_bin <> ''

        UNION ALL

        SELECT c.supplier_bin AS company_bin, scs.score
        FROM suspicious_contract_scores scs
        INNER JOIN contracts c ON c.id = scs.contract_id
        WHERE c.supplier_bin <> ''
    ) risk_source
    GROUP BY company_bin
),
matched_companies AS (
    SELECT
        c.bin,
        c.name_ru,
        COALESCE(c.full_name_ru, '') AS full_name_ru,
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
    LEFT JOIN company_risk cr ON cr.company_bin = c.bin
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
