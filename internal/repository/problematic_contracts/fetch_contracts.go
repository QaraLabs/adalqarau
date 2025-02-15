package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	sq "github.com/Masterminds/squirrel"
	"github.com/lib/pq"
)

func (r *Repository) FetchContracts(ctx context.Context) ([]models.ProblematicContract, error) {
	queryBuilder := sq.Select(
		"c.id",
		"c.contract_number_sys",
		"c.crdate",
		"cp.pay_date",
		"cp.pay_sum",
		"COALESCE(array_agg(a.type_act::text) FILTER (WHERE a.type_act IS NOT NULL), ARRAY[]::text[]) AS act_types",
		"c.customer_bin",
		"c.supplier_bin",
		"c.region_id",
		"c.fin_year",
		"c.fakt_trade_name",
	).
		From("contracts c").
		LeftJoin(`
        LATERAL (
            SELECT cp.pay_date, cp.pay_sum
            FROM contract_payments cp
            WHERE cp.contract_id = c.id
            AND cp.pay_date - c.crdate < INTERVAL '5 days'
            ORDER BY cp.pay_date ASC
            LIMIT 1
        ) cp ON TRUE
    `).
		LeftJoin("acts a ON a.contract_id = c.id").
		Where(sq.And{
			sq.Eq{"c.ref_contract_status_id": 390},
			sq.Eq{"c.ref_contract_year_type_id": 1},
			sq.Eq{"c.ref_contract_type_id": 1},
			sq.Eq{"c.organizer": false},
			sq.Expr("c.ref_subject_type_id IN (?, ?)", 2, 3),
			sq.Expr(`
            EXISTS (
                SELECT 1
                FROM contract_payments cp
                WHERE cp.contract_id = c.id
                AND cp.pay_date - c.crdate < INTERVAL '5 days'
            )
        `),
		}).
		GroupBy("c.id, c.contract_number_sys, c.crdate, cp.pay_date, cp.pay_sum").
		OrderBy("c.crdate DESC")

	query, args, err := queryBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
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
			&contract.RegionID,
			&contract.Year,
			&contract.FaktTradeName,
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
