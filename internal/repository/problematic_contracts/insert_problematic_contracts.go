package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	sq "github.com/Masterminds/squirrel"
	"github.com/lib/pq"
)

func (r *Repository) ProcessProblematicContracts(ctx context.Context, contract models.ProblematicContract) error {
	queryBuilder := sq.Insert("problematic_contracts").
		Columns(
			"id",
			"contract_number_sys",
			"crdate",
			"pay_date",
			"act_types",
			"pay_sum",
			"customer_bin",
			"supplier_bin",
			"year",
			"region_id",
			"fakt_trade_name",
		).
		Values(
			contract.ID,
			contract.ContractNumberSys,
			contract.CrDate,
			contract.PayDate,
			pq.Array(contract.ActTypes),
			contract.PaySum,
			contract.CustomerBIN,
			contract.SupplierBIN,
			contract.Year,
			contract.RegionID,
			contract.FaktTradeName,
		).
		Suffix(`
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
			fakt_trade_name = EXCLUDED.fakt_trade_name
        `)

	query, args, err := queryBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, query, args...)
	return err
}
