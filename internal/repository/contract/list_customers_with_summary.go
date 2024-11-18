package contract

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/RomanVassilchenko/DACA/internal/models"
	"github.com/RomanVassilchenko/DACA/internal/tools"
	"github.com/lib/pq"
)

func (r *ContractRepository) ListCustomersWithSummary(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSummary, int64, error) {
	baseQuery := `
        SELECT
            c.customer_bin,
            COALESCE(cd.id, NULL) AS contract_diff_id,
            COALESCE(cd.last_id, NULL) AS contract_diff_last_id,
            COALESCE(cd.first_id, NULL) AS contract_diff_first_id,
            COALESCE(cd.contract_sum_diff_percent, NULL) AS contract_sum_diff_percent,
            COALESCE(cd.contract_sum_wnds_diff_percent, NULL) AS contract_sum_wnds_diff_percent,
            COALESCE(cd.fakt_sum_diff_percent, NULL) AS fakt_sum_diff_percent,
            COALESCE(cd.fakt_sum_wnds_diff_percent, NULL) AS fakt_sum_wnds_diff_percent,
            COALESCE(cd.calculated_at, NULL) AS calculated_at,
            COALESCE(csp.id, NULL) AS customer_supplier_pair_id,
            COALESCE(csp.customer_bin, NULL) AS customer_supplier_pair_customer_bin,
            COALESCE(csp.supplier_bin, NULL) AS customer_supplier_pair_supplier_bin,
            COALESCE(csp.count, NULL) AS customer_supplier_pair_count,
            COALESCE(csp.supplier_percentage, NULL) AS customer_supplier_pair_supplier_percentage,
            COALESCE(csp.customer_percentage, NULL) AS customer_supplier_pair_customer_percentage,
            COALESCE(pc.id, NULL) AS problematic_contract_id,
            COALESCE(pc.contract_number_sys, NULL) AS problematic_contract_contract_number_sys,
            COALESCE(pc.crdate, NULL) AS problematic_contract_crdate,
            COALESCE(pc.pay_date, NULL) AS problematic_contract_pay_date,
            COALESCE(pc.act_types, NULL) AS problematic_contract_act_types
        FROM contracts c
        LEFT JOIN contract_diffs cd ON cd.last_id = c.id
        LEFT JOIN customer_supplier_pairs csp ON csp.customer_bin = c.customer_bin
        LEFT JOIN problematic_contracts pc ON pc.id = c.id
        WHERE c.customer_bin IS NOT NULL
    `

	if len(sortCriteria) > 0 {
		baseQuery += " ORDER BY " + strings.Join(sortCriteria, ", ")
	}

	baseQuery += fmt.Sprintf(" LIMIT %d OFFSET %d", limit, offset)

	fmt.Println(baseQuery)

	rows, err := r.db.QueryContext(ctx, baseQuery)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var customers []models.CustomerSummary
	for rows.Next() {
		var c models.CustomerSummary
		var contractDiffID, contractDiffLastID, contractDiffFirstID, customerSupplierPairID, problematicContractID sql.NullInt64
		var contractDiffSum, contractDiffWndsSum, faktDiffSum, faktWndsDiffSum sql.NullFloat64
		var calculatedAt, crDate, payDate sql.NullTime
		var customerBin, supplierBin, contractNumSys sql.NullString
		var count sql.NullInt64
		var supplierPercentage, customerPercentage sql.NullFloat64
		var actTypes pq.StringArray

		err := rows.Scan(
			&c.CustomerBIN,
			&contractDiffID, &contractDiffLastID, &contractDiffFirstID,
			&contractDiffSum, &contractDiffWndsSum, &faktDiffSum, &faktWndsDiffSum,
			&calculatedAt,
			&customerSupplierPairID, &customerBin, &supplierBin, &count,
			&supplierPercentage, &customerPercentage,
			&problematicContractID, &contractNumSys, &crDate, &payDate, pq.Array(&actTypes),
		)
		if err != nil {
			return nil, 0, err
		}

		c.ContractDiff.ID = tools.GetInt64FromNull(contractDiffID)
		c.ContractDiff.LastID = tools.GetInt64FromNull(contractDiffLastID)
		c.ContractDiff.FirstID = tools.GetInt64FromNull(contractDiffFirstID)
		c.ContractDiff.ContractSumDiffPercent = tools.GetFloat64FromNull(contractDiffSum)
		c.ContractDiff.ContractSumWndsDiffPercent = tools.GetFloat64FromNull(contractDiffWndsSum)
		c.ContractDiff.FaktSumDiffPercent = tools.GetFloat64FromNull(faktDiffSum)
		c.ContractDiff.FaktSumWndsDiffPercent = tools.GetFloat64FromNull(faktWndsDiffSum)
		c.ContractDiff.CalculatedAt = tools.GetTimeFromNull(calculatedAt)

		c.CustomerSupplierPair.ID = tools.GetInt64FromNull(customerSupplierPairID)
		c.CustomerSupplierPair.CustomerBIN = tools.GetStringFromNull(customerBin)
		c.CustomerSupplierPair.SupplierBIN = tools.GetStringFromNull(supplierBin)
		c.CustomerSupplierPair.Count = tools.GetIntFromNull(count)
		c.CustomerSupplierPair.SupplierPercentage = tools.GetFloat64FromNullFloat(supplierPercentage)
		c.CustomerSupplierPair.CustomerPercentage = tools.GetFloat64FromNullFloat(customerPercentage)

		c.ProblematicContract.ID = tools.GetInt64FromNull(problematicContractID)
		c.ProblematicContract.ContractNumberSys = tools.GetStringFromNull(contractNumSys)
		c.ProblematicContract.CrDate = tools.GetTimeFromNull(crDate)
		c.ProblematicContract.PayDate = tools.GetTimeFromNull(payDate)
		c.ProblematicContract.ActTypes = actTypes

		customers = append(customers, c)
	}

	countQuery := `SELECT COUNT(DISTINCT customer_bin) FROM contracts WHERE customer_bin IS NOT NULL`
	var totalCount int64
	err = r.db.QueryRowContext(ctx, countQuery).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	return customers, totalCount, nil
}
