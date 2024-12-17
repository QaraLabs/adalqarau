package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/lib/pq"
)

func (r *Repository) FetchContracts(ctx context.Context) ([]models.ProblematicContract, error) {
	query := `
        SELECT
            c.id,
            c.contract_number_sys,
            c.crdate,
            cp.pay_date,
						cp.pay_sum,
            COALESCE(array_agg(a.type_act::text) FILTER (WHERE a.type_act IS NOT NULL), ARRAY[]::text[]) AS act_types,
						c.customer_bin,
						c.supplier_bin
        FROM
            contracts c
        LEFT JOIN
            contract_payments cp ON cp.contract_id = c.id
        LEFT JOIN
            acts a ON a.contract_id = c.id
        WHERE
            c.ref_contract_status_id = 390
            AND c.ref_subject_type_id IN (2, 3)
						AND c.ref_contract_year_type_id = 1
						AND c.ref_contract_type_id = 1
            AND c.organizer = FALSE
            AND EXISTS (
                SELECT 1
                FROM contract_payments cp
                WHERE cp.contract_id = c.id
                AND cp.pay_date - c.crdate < INTERVAL '5 days'
            )
        GROUP BY
            c.id, c.contract_number_sys, c.crdate, cp.pay_date, cp.pay_sum
        ORDER BY
            c.crdate DESC
    `

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contracts []models.ProblematicContract
	for rows.Next() {
		var contract models.ProblematicContract
		err := rows.Scan(
			&contract.ID,
			&contract.ContractNumberSys,
			&contract.CrDate,
			&contract.PayDate,
			&contract.PaySum,
			pq.Array(&contract.ActTypes),
			&contract.CustomerBIN,
			&contract.SupplierBIN,
		)
		if err != nil {
			return nil, err
		}

		for i, actType := range contract.ActTypes {
			switch actType {
			case "1":
				contract.ActTypes[i] = "электронный"
			case "2":
				contract.ActTypes[i] = "бумажный"
			}
		}

		contracts = append(contracts, contract)
	}

	return contracts, nil
}
