package repository

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/analysis"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	contractStatusID   = 390
	contractYearTypeID = 1
	contractTypeID     = 1
)

const (
	subjectTypeCustomer = 2 // TODO check if this is correct name
	subjectTypeSupplier = 3 // Поменял из-за линтера и нужно в будущем проверить, что значят эти числа 2 и 3
)

func (r *Repository) FetchContracts(ctx context.Context) ([]analysis.ProblematicContract, error) {
	queryBuilder := squirrel.Select(
		"c.id",
		"c.contract_number_sys",
		"c.crdate::text",
		"cp.pay_date::text",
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
		Where(squirrel.And{
			squirrel.Eq{"c.ref_contract_status_id": contractStatusID},
			squirrel.Eq{"c.ref_contract_year_type_id": contractYearTypeID},
			squirrel.Eq{"c.ref_contract_type_id": contractTypeID},
			squirrel.Eq{"c.organizer": false},
			squirrel.Expr(
				"c.ref_subject_type_id IN (?, ?)",
				subjectTypeCustomer,
				subjectTypeSupplier,
			),
			squirrel.Expr(`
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

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contracts []analysis.ProblematicContract
	for rows.Next() {
		var contract analysis.ProblematicContract
		var actTypes pgtype.Array[string]

		err = rows.Scan(
			&contract.ID,
			&contract.ContractNumberSys,
			&contract.CrDate,
			&contract.PayDate,
			&contract.PaySum,
			&actTypes,
			&contract.CustomerBIN,
			&contract.SupplierBIN,
			&contract.RegionID,
			&contract.Year,
			&contract.FaktTradeName,
		)
		if err != nil {
			return nil, err
		}

		if actTypes.Valid {
			contract.ActTypes = actTypes.Elements
		} else {
			contract.ActTypes = nil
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
