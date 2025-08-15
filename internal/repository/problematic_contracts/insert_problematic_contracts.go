package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/analysis"

	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repository) ProcessProblematicContracts(
	ctx context.Context,
	contract analysis.ProblematicContract,
) error {
	const query = `
		INSERT INTO problematic_contracts (
			id, contract_number_sys, crdate, pay_date, act_types, pay_sum,
			customer_bin, supplier_bin, year, region_id, fakt_trade_name
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (contract_number_sys) DO UPDATE SET
			id = EXCLUDED.id,
			crdate = EXCLUDED.crdate,
			pay_date = EXCLUDED.pay_date,
			act_types = EXCLUDED.act_types,
			pay_sum = EXCLUDED.pay_sum,
			customer_bin = EXCLUDED.customer_bin,
			supplier_bin = EXCLUDED.supplier_bin,
			year = EXCLUDED.year,
			region_id = EXCLUDED.region_id,
			fakt_trade_name = EXCLUDED.fakt_trade_name`

	_, err := r.pool.Exec(ctx, query,
		contract.ID,
		contract.ContractNumberSys,
		contract.CrDate,
		contract.PayDate,
		pgtype.Array[string]{Elements: contract.ActTypes, Valid: true},
		contract.PaySum,
		contract.CustomerBIN,
		contract.SupplierBIN,
		contract.Year,
		contract.RegionID,
		contract.FaktTradeName,
	)
	return err
}
