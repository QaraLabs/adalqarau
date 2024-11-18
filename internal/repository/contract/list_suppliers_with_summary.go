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

func (r *ContractRepository) ListSuppliersWithSummary(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.SupplierSummary, int64, error) {
	baseQuery := `
        SELECT
            c.supplier_bin,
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
        LEFT JOIN customer_supplier_pairs csp ON csp.supplier_bin = c.supplier_bin
        LEFT JOIN problematic_contracts pc ON pc.id = c.id
        WHERE c.supplier_bin IS NOT NULL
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

	var suppliers []models.SupplierSummary
	for rows.Next() {
		var s models.SupplierSummary
		var contractDiffID, contractDiffLastID, contractDiffFirstID, customerSupplierPairID, problematicContractID sql.NullInt64
		var contractDiffSum, contractDiffWndsSum, faktDiffSum, faktWndsDiffSum sql.NullFloat64
		var calculatedAt, crDate, payDate sql.NullTime
		var customerBin, supplierBin, contractNumSys sql.NullString
		var count sql.NullInt64
		var supplierPercentage, customerPercentage sql.NullFloat64
		var actTypes pq.StringArray

		err := rows.Scan(
			&s.SupplierBIN,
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

		s.ContractDiff.ID = tools.GetInt64FromNull(contractDiffID)
		s.ContractDiff.LastID = tools.GetInt64FromNull(contractDiffLastID)
		s.ContractDiff.FirstID = tools.GetInt64FromNull(contractDiffFirstID)
		s.ContractDiff.ContractSumDiffPercent = tools.GetFloat64FromNull(contractDiffSum)
		s.ContractDiff.ContractSumWndsDiffPercent = tools.GetFloat64FromNull(contractDiffWndsSum)
		s.ContractDiff.FaktSumDiffPercent = tools.GetFloat64FromNull(faktDiffSum)
		s.ContractDiff.FaktSumWndsDiffPercent = tools.GetFloat64FromNull(faktWndsDiffSum)
		s.ContractDiff.CalculatedAt = tools.GetTimeFromNull(calculatedAt)

		s.CustomerSupplierPair.ID = tools.GetInt64FromNull(customerSupplierPairID)
		s.CustomerSupplierPair.CustomerBIN = tools.GetStringFromNull(customerBin)
		s.CustomerSupplierPair.SupplierBIN = tools.GetStringFromNull(supplierBin)
		s.CustomerSupplierPair.Count = tools.GetIntFromNull(count)
		s.CustomerSupplierPair.SupplierPercentage = tools.GetFloat64FromNullFloat(supplierPercentage)
		s.CustomerSupplierPair.CustomerPercentage = tools.GetFloat64FromNullFloat(customerPercentage)

		s.ProblematicContract.ID = tools.GetInt64FromNull(problematicContractID)
		s.ProblematicContract.ContractNumberSys = tools.GetStringFromNull(contractNumSys)
		s.ProblematicContract.CrDate = tools.GetTimeFromNull(crDate)
		s.ProblematicContract.PayDate = tools.GetTimeFromNull(payDate)
		s.ProblematicContract.ActTypes = actTypes

		suppliers = append(suppliers, s)
	}

	countQuery := `SELECT COUNT(DISTINCT supplier_bin) FROM contracts WHERE supplier_bin IS NOT NULL`
	var totalCount int64
	err = r.db.QueryRowContext(ctx, countQuery).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	return suppliers, totalCount, nil
}
