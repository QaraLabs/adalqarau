package company_indicators

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company_indicators"
	pbshared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
)

// SearchCompaniesResult contains the search results and total count.
type SearchCompaniesResult struct {
	Companies  []company_indicators.CompanyWithIndicatorCounts
	TotalCount int32
}

// SearchCompanies searches for companies by BIN prefix or name (fuzzy search)
// and returns them sorted by indicator count. If query is empty, returns top companies.
func (r *Repository) SearchCompanies(
	ctx context.Context,
	query string,
	excludedIndicators []pbshared.SortIndicator,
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
	sql, args := r.buildSearchQuery(query, isBinSearch, excludedSet, limit, offset)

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

// buildSearchQuery constructs the SQL query for company search.
//
//nolint:funlen // Complex query building
func (r *Repository) buildSearchQuery(
	query string,
	isBinSearch bool,
	excludedSet map[pbshared.SortIndicator]bool,
	limit, offset uint64,
) (string, []interface{}) {
	// Build indicator count expressions based on exclusions
	indicatorExprs := buildIndicatorExpressions(excludedSet)

	// Status filter value
	statusInReview := common.InReview

	var whereClause string
	var args []interface{}

	// Handle search filter (empty query = no filter, returns all companies)
	if query == "" {
		// No search filter - return all companies with indicators
		whereClause = "TRUE"
		args = append(args, statusInReview, limit, offset)
	} else {
		// Escape special characters for LIKE patterns
		escapedQuery := strings.ReplaceAll(query, "%", "\\%")
		escapedQuery = strings.ReplaceAll(escapedQuery, "_", "\\_")

		if isBinSearch {
			// BIN prefix search using text_pattern_ops index
			whereClause = "c.bin LIKE $1"
			args = append(args, escapedQuery+"%")
		} else {
			// Name fuzzy search using trigram similarity
			whereClause = "(c.name_ru ILIKE $1 OR c.full_name_ru ILIKE $1)"
			args = append(args, "%"+escapedQuery+"%")
		}
		args = append(args, statusInReview, limit, offset)
	}

	// Build SQL with dynamic parameter references
	statusParam := "$1"
	limitParam := "$2"
	offsetParam := "$3"
	if query != "" {
		statusParam = "$2"
		limitParam = "$3"
		offsetParam = "$4"
	}

	sql := fmt.Sprintf(`
WITH indicator_counts AS (
    SELECT
        bin,
        SUM(contract_sum_increase) AS contract_sum_increase,
        SUM(partnership_intensity) AS partnership_intensity,
        SUM(accelerated_payments) AS accelerated_payments,
        SUM(super_dumping) AS super_dumping,
        SUM(minimal_dumping) AS minimal_dumping,
        SUM(joint_bidders) AS joint_bidders,
        SUM(anomalous_prices) AS anomalous_prices,
        SUM(contract_fragmentation) AS contract_fragmentation
    FROM (
        -- Contract Sum Increase (contract_diffs)
        SELECT customer_bin AS bin, 1 AS contract_sum_increase, 0 AS partnership_intensity,
               0 AS accelerated_payments, 0 AS super_dumping, 0 AS minimal_dumping,
               0 AS joint_bidders, 0 AS anomalous_prices, 0 AS contract_fragmentation
        FROM indicators.contract_sum_increase WHERE status = %s AND hidden = false
        UNION ALL
        SELECT supplier_bin AS bin, 1, 0, 0, 0, 0, 0, 0, 0
        FROM indicators.contract_sum_increase WHERE status = %s AND hidden = false

        UNION ALL

        -- Partnership Intensity (all-time: year=0)
        SELECT customer_bin AS bin, 0, 1, 0, 0, 0, 0, 0, 0
        FROM partnerships.partnership_intensity_years WHERE status = %s AND hidden = false AND year = 0
        UNION ALL
        SELECT supplier_bin AS bin, 0, 1, 0, 0, 0, 0, 0, 0
        FROM partnerships.partnership_intensity_years WHERE status = %s AND hidden = false AND year = 0

        UNION ALL

        -- Accelerated Payments (problematic_contracts)
        SELECT customer_bin AS bin, 0, 0, 1, 0, 0, 0, 0, 0
        FROM indicators.accelerated_payments WHERE status = %s AND hidden = false
        UNION ALL
        SELECT supplier_bin AS bin, 0, 0, 1, 0, 0, 0, 0, 0
        FROM indicators.accelerated_payments WHERE status = %s AND hidden = false

        UNION ALL

        -- Super Dumping
        SELECT customer_bin AS bin, 0, 0, 0, 1, 0, 0, 0, 0
        FROM indicators.super_dumping WHERE status = %s AND hidden = false
        UNION ALL
        SELECT supplier_bin AS bin, 0, 0, 0, 1, 0, 0, 0, 0
        FROM indicators.super_dumping WHERE status = %s AND hidden = false

        UNION ALL

        -- Minimal Dumping
        SELECT customer_bin AS bin, 0, 0, 0, 0, 1, 0, 0, 0
        FROM indicators.minimal_dumping WHERE status = %s AND hidden = false
        UNION ALL
        SELECT supplier_bin AS bin, 0, 0, 0, 0, 1, 0, 0, 0
        FROM indicators.minimal_dumping WHERE status = %s AND hidden = false

        UNION ALL

        -- Joint Bidders (pairs, all-time: year=0)
        SELECT participant_bin_1 AS bin, 0, 0, 0, 0, 0, 1, 0, 0
        FROM partnerships.joint_bidders_2_years WHERE status = %s AND hidden = false AND year = 0
        UNION ALL
        SELECT participant_bin_2 AS bin, 0, 0, 0, 0, 0, 1, 0, 0
        FROM partnerships.joint_bidders_2_years WHERE status = %s AND hidden = false AND year = 0
        UNION ALL
        -- Joint Bidders (triples, all-time: year=0)
        SELECT participant_bin_1 AS bin, 0, 0, 0, 0, 0, 1, 0, 0
        FROM partnerships.joint_bidders_3_years WHERE status = %s AND hidden = false AND year = 0
        UNION ALL
        SELECT participant_bin_2 AS bin, 0, 0, 0, 0, 0, 1, 0, 0
        FROM partnerships.joint_bidders_3_years WHERE status = %s AND hidden = false AND year = 0
        UNION ALL
        SELECT participant_bin_3 AS bin, 0, 0, 0, 0, 0, 1, 0, 0
        FROM partnerships.joint_bidders_3_years WHERE status = %s AND hidden = false AND year = 0

        UNION ALL

        -- Anomalous Prices
        SELECT customer_bin AS bin, 0, 0, 0, 0, 0, 0, 1, 0
        FROM indicators.anomalous_prices WHERE status = %s AND hidden = false
        UNION ALL
        SELECT supplier_bin AS bin, 0, 0, 0, 0, 0, 0, 1, 0
        FROM indicators.anomalous_prices WHERE status = %s AND hidden = false

        UNION ALL

        -- Contract Fragmentation
        SELECT customer_bin AS bin, 0, 0, 0, 0, 0, 0, 0, 1
        FROM indicators.contract_fragmentation WHERE status = %s AND hidden = false
        UNION ALL
        SELECT supplier_bin AS bin, 0, 0, 0, 0, 0, 0, 0, 1
        FROM indicators.contract_fragmentation WHERE status = %s AND hidden = false
    ) AS all_indicators
    GROUP BY bin
    HAVING SUM(%s) > 0
),
matched_companies AS (
    SELECT
        c.bin,
        c.name_ru,
        COALESCE(c.full_name_ru, '') AS full_name_ru,
        c.pid,
        COALESCE(ic.contract_sum_increase, 0)::int AS contract_sum_increase,
        COALESCE(ic.partnership_intensity, 0)::int AS partnership_intensity,
        COALESCE(ic.accelerated_payments, 0)::int AS accelerated_payments,
        COALESCE(ic.super_dumping, 0)::int AS super_dumping,
        COALESCE(ic.minimal_dumping, 0)::int AS minimal_dumping,
        COALESCE(ic.joint_bidders, 0)::int AS joint_bidders,
        COALESCE(ic.anomalous_prices, 0)::int AS anomalous_prices,
        COALESCE(ic.contract_fragmentation, 0)::int AS contract_fragmentation,
        (%s)::int AS total_count
    FROM company c
    INNER JOIN indicator_counts ic ON c.bin = ic.bin
    WHERE %s
),
total AS (
    SELECT COUNT(*) AS cnt FROM matched_companies
)
SELECT
    mc.bin,
    mc.name_ru,
    mc.full_name_ru,
    mc.pid,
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
ORDER BY mc.total_count DESC, mc.name_ru ASC
LIMIT %s OFFSET %s
`,
		// Status parameters for all indicator tables (19 times)
		statusParam, statusParam, statusParam, statusParam, statusParam,
		statusParam, statusParam, statusParam, statusParam, statusParam,
		statusParam, statusParam, statusParam, statusParam, statusParam,
		statusParam, statusParam, statusParam, statusParam,
		// HAVING and total expressions
		indicatorExprs.havingExpr, indicatorExprs.totalExpr,
		// WHERE clause
		whereClause,
		// LIMIT and OFFSET
		limitParam, offsetParam)

	return sql, args
}

// indicatorExpressions holds SQL expressions for indicator calculations.
type indicatorExpressions struct {
	havingExpr string // Expression for HAVING clause
	totalExpr  string // Expression for total count calculation
}

// buildIndicatorExpressions creates SQL expressions based on excluded indicators.
func buildIndicatorExpressions(excludedSet map[pbshared.SortIndicator]bool) indicatorExpressions {
	var terms []string

	if !excludedSet[pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE] {
		terms = append(terms, "contract_sum_increase")
	}
	if !excludedSet[pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY] {
		terms = append(terms, "partnership_intensity")
	}
	if !excludedSet[pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS] {
		terms = append(terms, "accelerated_payments")
	}
	if !excludedSet[pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING] {
		terms = append(terms, "super_dumping")
	}
	if !excludedSet[pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING] {
		terms = append(terms, "minimal_dumping")
	}
	if !excludedSet[pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS] {
		terms = append(terms, "joint_bidders")
	}
	if !excludedSet[pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES] {
		terms = append(terms, "anomalous_prices")
	}
	if !excludedSet[pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION] {
		terms = append(terms, "contract_fragmentation")
	}

	if len(terms) == 0 {
		// If all indicators are excluded, return expressions that result in 0
		return indicatorExpressions{
			havingExpr: "0",
			totalExpr:  "0",
		}
	}

	// Build expressions for SQL
	expr := strings.Join(terms, " + ")
	return indicatorExpressions{
		havingExpr: expr,
		totalExpr:  "COALESCE(ic." + strings.Join(terms, ", 0) + COALESCE(ic.") + ", 0)",
	}
}
