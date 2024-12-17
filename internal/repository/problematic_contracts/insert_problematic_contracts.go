package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/lib/pq"
)

func (r *Repository) ProcessProblematicContracts(ctx context.Context, contract models.ProblematicContract) error {
	query := `
        INSERT INTO problematic_contracts (
            id,
            contract_number_sys,
            crdate,
            pay_date,
            act_types,
            pay_sum,
            customer_bin,
            supplier_bin
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        ON CONFLICT (contract_number_sys) DO UPDATE
        SET
            id = EXCLUDED.id,
            crdate = EXCLUDED.crdate,
            pay_date = EXCLUDED.pay_date,
            act_types = EXCLUDED.act_types,
            pay_sum = EXCLUDED.pay_sum,
            customer_bin = EXCLUDED.customer_bin,
            supplier_bin = EXCLUDED.supplier_bin;
    `

	_, err := r.db.ExecContext(ctx, query,
		contract.ID,
		contract.ContractNumberSys,
		contract.CrDate,
		contract.PayDate,
		pq.Array(contract.ActTypes),
		contract.PaySum,
		contract.CustomerBIN,
		contract.SupplierBIN,
	)
	return err
}
